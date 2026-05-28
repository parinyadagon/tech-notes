package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBDSN           string
	Port            string
	CORSOrigin      string
	Env             string // "development" | "production"
	ArticleViewSalt string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		return nil, fmt.Errorf("DB_DSN is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	corsOrigin := os.Getenv("CORS_ORIGIN")
	if corsOrigin == "" {
		corsOrigin = "http://localhost:3000"
	}

	env := os.Getenv("NODE_ENV")
	if env == "" {
		env = "development"
	}

	articleViewSalt := os.Getenv("ARTICLE_VIEW_SALT")
	if articleViewSalt == "" {
		if env == "production" {
			return nil, fmt.Errorf("ARTICLE_VIEW_SALT is required in production")
		}
		articleViewSalt = "development-article-view-salt"
	}

	return &Config{
		DBDSN:           dsn,
		Port:            port,
		CORSOrigin:      corsOrigin,
		Env:             env,
		ArticleViewSalt: articleViewSalt,
	}, nil
}
