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

	"tech-notes/config"
	"tech-notes/internal/adapters/driven/articlequeue"
	mysqlrepo "tech-notes/internal/adapters/driven/mysql"
	postgresrepo "tech-notes/internal/adapters/driven/postgres"
	handler "tech-notes/internal/adapters/driving/http"
	"tech-notes/internal/core/port"
	"tech-notes/internal/core/service"
	"tech-notes/internal/logging"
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
		aiConfigRepo   port.AIConfigRepository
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
		aiConfigRepo = postgresrepo.NewAIConfigRepository(db)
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
		aiConfigSvc   port.AIConfigService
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
		articleJobSvc = service.NewArticleJobServiceWithSuggestionTimeout(articleJobRepo, articleRepo, categoryRepo, queue, cfg.ArticleBriefSuggestionTimeout)
		if natsQueue != nil {
			if err := natsQueue.StartConsumers(articleJobSvc); err != nil {
				log.Fatal("article generator nats consumers failed", zap.Error(err))
			}
			defer natsQueue.Close()
		}
	}
	if aiConfigRepo != nil {
		cipher, cipherErr := service.NewAIConfigCipher(cfg.AIConfigEncryptionKey)
		if cipherErr != nil {
			log.Fatal("AI configuration encryption setup failed", zap.Error(cipherErr))
		}
		var tester port.AIConfigTester
		if natsQueue != nil {
			tester = natsQueue
		}
		aiConfigSvc = service.NewAIConfigService(aiConfigRepo, cipher, tester, cfg.ArticleConfigTestTimeout)
	}

	if cfg.ArticleGeneratorEnabled {
		go func() {
			ticker := time.NewTicker(cfg.ArticleJobSweepInterval)
			defer ticker.Stop()
			for range ticker.C {
				count, err := articleJobSvc.SweepStaleJobs(context.Background(), time.Now().UTC(), cfg.ArticleJobStaleAfter)
				if err != nil {
					log.Warn("article job stale sweep failed", zap.Error(err))
					continue
				}
				if count > 0 {
					log.Warn("marked stale article jobs failed", zap.Int("count", count), zap.Duration("stale_after", cfg.ArticleJobStaleAfter))
				}
			}
		}()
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
	healthChecks := handler.HealthChecks{
		DB: func(ctx context.Context) error {
			return db.PingContext(ctx)
		},
		ArticleGeneratorEnabled: cfg.ArticleGeneratorEnabled,
	}
	if natsQueue != nil {
		healthChecks.NATS = natsQueue.Health
	}
	e := handler.NewRouter(authSvc, articleSvc, articleJobSvc, projectSvc, seriesSvc, aiConfigSvc, cfg.CORSOrigin, cfg.Env, cfg.ArticleViewSalt, log, healthChecks, cfg.ArticleConfigServiceToken)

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
