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
	mysqlrepo "personal-bloggx/internal/adapters/driven/mysql"
	handler "personal-bloggx/internal/adapters/driving/http"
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

	if err := config.RunMigrations(cfg.DBDSN, "migrations"); err != nil {
		log.Fatal("migrations failed", zap.Error(err))
	}

	db, err := config.NewDB(cfg.DBDSN)
	if err != nil {
		log.Fatal("database connection failed", zap.Error(err))
	}
	defer db.Close()

	// Repositories (driven adapters)
	userRepo := mysqlrepo.NewUserRepository(db)
	sessionRepo := mysqlrepo.NewSessionRepository(db)
	categoryRepo := mysqlrepo.NewCategoryRepository(db)
	articleRepo := mysqlrepo.NewArticleRepository(db, categoryRepo)
	projectRepo := mysqlrepo.NewProjectRepository(db)
	seriesRepo := mysqlrepo.NewSeriesRepository(db)

	// Services (core use cases)
	authSvc := service.NewAuthService(userRepo, sessionRepo)
	articleSvc := service.NewArticleService(articleRepo, categoryRepo, seriesRepo)
	projectSvc := service.NewProjectService(projectRepo)
	seriesSvc := service.NewSeriesService(seriesRepo, articleRepo)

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
	e := handler.NewRouter(authSvc, articleSvc, projectSvc, seriesSvc, cfg.CORSOrigin, cfg.Env, cfg.ArticleViewSalt, log)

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
