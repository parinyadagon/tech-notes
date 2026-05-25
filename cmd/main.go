package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"personal-bloggx/config"
	mysqlrepo "personal-bloggx/internal/adapters/driven/mysql"
	handler "personal-bloggx/internal/adapters/driving/http"
	"personal-bloggx/internal/core/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := config.RunMigrations(cfg.DBDSN, "migrations"); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	db, err := config.NewDB(cfg.DBDSN)
	if err != nil {
		log.Fatalf("database: %v", err)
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
	articleSvc := service.NewArticleService(articleRepo, categoryRepo)
	projectSvc := service.NewProjectService(projectRepo)
	seriesSvc := service.NewSeriesService(seriesRepo, articleRepo)

	// Background: remove expired sessions every hour
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := sessionRepo.DeleteExpired(context.Background()); err != nil {
				log.Printf("session cleanup: %v", err)
			}
		}
	}()

	// HTTP server (driving adapter)
	e := handler.NewRouter(authSvc, articleSvc, projectSvc, seriesSvc, cfg.CORSOrigin, cfg.Env)

	// Start server in a goroutine so the main goroutine can listen for signals
	addr := fmt.Sprintf(":%s", cfg.Port)
	go func() {
		log.Printf("starting server on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	// Wait for SIGINT or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
