package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"personal-bloggx/config"
	"personal-bloggx/internal/adapters/driven/articlequeue"
	mysqlrepo "personal-bloggx/internal/adapters/driven/mysql"
	postgresrepo "personal-bloggx/internal/adapters/driven/postgres"
	handler "personal-bloggx/internal/adapters/driving/http"
	"personal-bloggx/internal/core/port"
	"personal-bloggx/internal/core/service"
	"personal-bloggx/internal/logging"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// Logger not ready yet — stdlib is acceptable here.
		panic(fmt.Sprintf("config: %v", err))
	}

	log, err := logging.NewLogger(cfg.Env)
	if err != nil {
		panic(fmt.Sprintf("logger: %v", err))
	}
	defer log.Sync() //nolint:errcheck
	logging.SetGlobal(log)

	if err := config.RunMigrations(cfg.DBDriver, cfg.DatabaseDSN, "migrations"); err != nil {
		log.Fatal("migrations failed", zap.Error(err))
	}

	db, err := config.NewDB(cfg.DBDriver, cfg.DatabaseDSN)
	if err != nil {
		log.Fatal("database connection failed", zap.Error(err))
	}
	defer db.Close()

	// Repositories (driven adapters)
	var (
		userRepo       port.UserRepository
		sessionRepo    port.SessionRepository
		categoryRepo   port.CategoryRepository
		articleRepo    port.ArticleRepository
		projectRepo    port.ProjectRepository
		seriesRepo     port.SeriesRepository
		articleJobRepo port.ArticleJobRepository
	)
	switch cfg.DBDriver {
	case "mysql":
		userRepo = mysqlrepo.NewUserRepository(db)
		sessionRepo = mysqlrepo.NewSessionRepository(db)
		categoryRepo = mysqlrepo.NewCategoryRepository(db)
		articleRepo = mysqlrepo.NewArticleRepository(db, categoryRepo)
		projectRepo = mysqlrepo.NewProjectRepository(db)
		seriesRepo = mysqlrepo.NewSeriesRepository(db)
	case "postgres":
		userRepo = postgresrepo.NewUserRepository(db)
		sessionRepo = postgresrepo.NewSessionRepository(db)
		categoryRepo = postgresrepo.NewCategoryRepository(db)
		articleRepo = postgresrepo.NewArticleRepository(db, categoryRepo)
		projectRepo = postgresrepo.NewProjectRepository(db)
		seriesRepo = postgresrepo.NewSeriesRepository(db)
		articleJobRepo = postgresrepo.NewArticleJobRepository(db)
	default:
		log.Fatal("unsupported database driver", zap.String("driver", cfg.DBDriver))
	}

	// Services (core use cases)
	authSvc := service.NewAuthService(userRepo, sessionRepo)
	articleSvc := service.NewArticleService(articleRepo, categoryRepo, seriesRepo)
	projectSvc := service.NewProjectService(projectRepo)
	seriesSvc := service.NewSeriesService(seriesRepo, articleRepo)
	var (
		articleJobSvc port.ArticleJobService
		natsQueue     *articlequeue.NATSQueue
	)
	if cfg.DBDriver != "postgres" {
		if cfg.ArticleGeneratorEnabled {
			log.Fatal("article generator requires postgres")
		}
		articleJobSvc = service.NewDisabledArticleJobService()
	} else {
		queue := port.ArticleGenerationQueue(articlequeue.NewDisabledQueue())
		if cfg.ArticleGeneratorEnabled {
			natsQueue, err = articlequeue.NewNATSQueue(articlequeue.NATSConfig{
				URL:      cfg.NATSURL,
				User:     cfg.NATSUser,
				Password: cfg.NATSPassword,
				Stream:   cfg.NATSStream,
			}, log)
			if err != nil {
				log.Fatal("article generator nats setup failed", zap.Error(err))
			}
			queue = natsQueue
		}
		articleJobSvc = service.NewArticleJobService(articleJobRepo, articleRepo, categoryRepo, queue)
		if natsQueue != nil {
			if err := natsQueue.StartConsumers(articleJobSvc); err != nil {
				log.Fatal("article generator nats consumers failed", zap.Error(err))
			}
			defer natsQueue.Close()
		}
	}

	// Background: remove expired sessions every hour
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := sessionRepo.DeleteExpired(context.Background()); err != nil {
				log.Warn("session cleanup failed", zap.Error(err))
			}
		}
	}()

	// HTTP server (driving adapter)
	e := handler.NewRouter(authSvc, articleSvc, articleJobSvc, projectSvc, seriesSvc, cfg.CORSOrigin, cfg.Env, cfg.ArticleViewSalt, log)

	// Start server in a goroutine so the main goroutine can listen for signals
	addr := fmt.Sprintf(":%s", cfg.Port)
	go func() {
		log.Info("starting server", zap.String("addr", addr))
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	// Wait for SIGINT or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("graceful shutdown failed", zap.Error(err))
	}
	log.Info("server stopped")
}
