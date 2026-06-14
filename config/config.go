package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBDriver                      string
	DatabaseDSN                   string
	DBUser                        string
	DBPassword                    string
	DBHost                        string
	DBPort                        string
	DBName                        string
	Port                          string
	CORSOrigin                    string
	Env                           string // "development" | "production"
	ArticleViewSalt               string
	ArticleGeneratorEnabled       bool
	ArticleJobStaleAfter          time.Duration
	ArticleJobSweepInterval       time.Duration
	ArticleBriefSuggestionTimeout time.Duration
	NATSURL                       string
	NATSUser                      string
	NATSPassword                  string
	NATSStream                    string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	dbCfg, err := loadDatabaseConfig()
	if err != nil {
		return nil, err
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
	articleGeneratorEnabled := parseBoolEnv("ARTICLE_GENERATOR_ENABLED", false)
	articleJobStaleAfter := parseDurationEnv("ARTICLE_JOB_STALE_AFTER", 30*time.Minute)
	articleJobSweepInterval := parseDurationEnv("ARTICLE_JOB_SWEEP_INTERVAL", time.Minute)
	articleBriefSuggestionTimeout := parseDurationEnv("ARTICLE_BRIEF_SUGGESTION_TIMEOUT", 45*time.Second)
	natsURL := strings.TrimSpace(os.Getenv("NATS_URL"))
	if natsURL == "" {
		natsURL = "nats://127.0.0.1:4222"
	}
	natsStream := strings.TrimSpace(os.Getenv("NATS_STREAM"))
	if natsStream == "" {
		natsStream = "ARTICLE"
	}

	return &Config{
		DBDriver:                      dbCfg.Driver,
		DatabaseDSN:                   dbCfg.ConnectionDSN,
		DBUser:                        dbCfg.User,
		DBPassword:                    dbCfg.Password,
		DBHost:                        dbCfg.Host,
		DBPort:                        dbCfg.Port,
		DBName:                        dbCfg.Name,
		Port:                          port,
		CORSOrigin:                    corsOrigin,
		Env:                           env,
		ArticleViewSalt:               articleViewSalt,
		ArticleGeneratorEnabled:       articleGeneratorEnabled,
		ArticleJobStaleAfter:          articleJobStaleAfter,
		ArticleJobSweepInterval:       articleJobSweepInterval,
		ArticleBriefSuggestionTimeout: articleBriefSuggestionTimeout,
		NATSURL:                       natsURL,
		NATSUser:                      strings.TrimSpace(os.Getenv("NATS_USER")),
		NATSPassword:                  os.Getenv("NATS_PASSWORD"),
		NATSStream:                    natsStream,
	}, nil
}

func parseDurationEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func parseBoolEnv(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

type databaseConfig struct {
	Driver        string
	ConnectionDSN string
	User          string
	Password      string
	Host          string
	Port          string
	Name          string
}

func loadDatabaseConfig() (*databaseConfig, error) {
	driver, err := resolveDBDriver(os.Getenv("DB_DRIVER"))
	if err != nil {
		return nil, err
	}
	dbCfg := &databaseConfig{
		Driver:   driver,
		User:     strings.TrimSpace(os.Getenv("DB_USER")),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
		Port:     strings.TrimSpace(os.Getenv("DB_PORT")),
		Name:     strings.TrimSpace(os.Getenv("DB_NAME")),
	}
	if dbCfg.Host == "" {
		dbCfg.Host = "127.0.0.1"
	}
	if dbCfg.Port == "" {
		dbCfg.Port = defaultDBPort(driver)
	}
	if dbCfg.User == "" {
		return nil, fmt.Errorf("DB_USER is required")
	}
	if dbCfg.Password == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}
	if dbCfg.Name == "" {
		return nil, fmt.Errorf("DB_NAME is required")
	}
	dbCfg.ConnectionDSN, err = buildDatabaseDSN(dbCfg)
	if err != nil {
		return nil, err
	}
	return dbCfg, nil
}

func resolveDBDriver(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "postgres", "mysql":
		return value, nil
	case "":
		return "postgres", nil
	default:
		return "", fmt.Errorf("DB_DRIVER must be postgres or mysql")
	}
}

func defaultDBPort(driver string) string {
	if driver == "mysql" {
		return "3306"
	}
	return "5432"
}

func buildDatabaseDSN(cfg *databaseConfig) (string, error) {
	switch cfg.Driver {
	case "postgres":
		u := url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(cfg.User, cfg.Password),
			Host:   cfg.Host + ":" + cfg.Port,
			Path:   cfg.Name,
		}
		q := u.Query()
		sslMode := strings.TrimSpace(os.Getenv("DB_SSLMODE"))
		if sslMode == "" {
			if os.Getenv("NODE_ENV") == "production" {
				return "", fmt.Errorf("DB_SSLMODE is required in production")
			}
			sslMode = "disable"
		}
		q.Set("sslmode", sslMode)
		u.RawQuery = q.Encode()
		return u.String(), nil
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name), nil
	default:
		return "", fmt.Errorf("unsupported DB_DRIVER %q", cfg.Driver)
	}
}
