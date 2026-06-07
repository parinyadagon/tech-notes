package config

import "testing"

func TestResolveDBDriverUsesExplicitDriver(t *testing.T) {
	got, err := resolveDBDriver("postgres")
	if err != nil {
		t.Fatalf("resolveDBDriver returned error: %v", err)
	}
	if got != "postgres" {
		t.Fatalf("expected postgres, got %q", got)
	}
}

func TestParseDurationEnvUsesFallbackForInvalidValues(t *testing.T) {
	t.Setenv("ARTICLE_JOB_STALE_AFTER", "not-a-duration")
	if got := parseDurationEnv("ARTICLE_JOB_STALE_AFTER", 30); got != 30 {
		t.Fatalf("expected fallback duration, got %v", got)
	}
}

func TestParseDurationEnvUsesPositiveDuration(t *testing.T) {
	t.Setenv("ARTICLE_JOB_STALE_AFTER", "45m")
	if got := parseDurationEnv("ARTICLE_JOB_STALE_AFTER", 0); got.String() != "45m0s" {
		t.Fatalf("expected parsed duration, got %v", got)
	}
}

func TestResolveDBDriverRejectsInvalidOrAmbiguousDriver(t *testing.T) {
	if _, err := resolveDBDriver("sqlite"); err == nil {
		t.Fatal("expected invalid explicit driver to fail")
	}
}

func TestResolveDBDriverDefaultsToPostgres(t *testing.T) {
	got, err := resolveDBDriver("")
	if err != nil {
		t.Fatalf("resolveDBDriver returned error: %v", err)
	}
	if got != "postgres" {
		t.Fatalf("expected postgres, got %q", got)
	}
}

func TestBuildDatabaseDSNFromSplitPostgresEnv(t *testing.T) {
	t.Setenv("DB_SSLMODE", "require")

	got, err := buildDatabaseDSN(&databaseConfig{
		Driver:   "postgres",
		User:     "blog_user",
		Password: "blog_password",
		Host:     "127.0.0.1",
		Port:     "5432",
		Name:     "personal_blogx",
	})
	if err != nil {
		t.Fatalf("buildDatabaseDSN returned error: %v", err)
	}
	want := "postgres://blog_user:blog_password@127.0.0.1:5432/personal_blogx?sslmode=require"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildDatabaseDSNFromSplitMySQLEnv(t *testing.T) {
	got, err := buildDatabaseDSN(&databaseConfig{
		Driver:   "mysql",
		User:     "blog_user",
		Password: "blog_password",
		Host:     "127.0.0.1",
		Port:     "3306",
		Name:     "personal_blogx",
	})
	if err != nil {
		t.Fatalf("buildDatabaseDSN returned error: %v", err)
	}
	want := "blog_user:blog_password@tcp(127.0.0.1:3306)/personal_blogx?parseTime=true&multiStatements=true"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestLoadDatabaseConfigBuildsPostgresFromSplitEnv(t *testing.T) {
	t.Setenv("DB_DRIVER", "postgres")
	t.Setenv("DB_USER", "blog_user")
	t.Setenv("DB_PASSWORD", "blog_password")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "personal_blogx")
	t.Setenv("DB_SSLMODE", "disable")

	cfg, err := loadDatabaseConfig()
	if err != nil {
		t.Fatalf("loadDatabaseConfig returned error: %v", err)
	}
	want := "postgres://blog_user:blog_password@127.0.0.1:5432/personal_blogx?sslmode=disable"
	if cfg.ConnectionDSN != want {
		t.Fatalf("expected %q, got %q", want, cfg.ConnectionDSN)
	}
}

func TestBuildDatabaseDSNRequiresPostgresSSLModeInProduction(t *testing.T) {
	t.Setenv("NODE_ENV", "production")

	_, err := buildDatabaseDSN(&databaseConfig{
		Driver:   "postgres",
		User:     "blog_user",
		Password: "blog_password",
		Host:     "127.0.0.1",
		Port:     "5432",
		Name:     "personal_blogx",
	})
	if err == nil {
		t.Fatal("expected production postgres config without DB_SSLMODE to fail")
	}
}

func TestLoadDatabaseConfigBuildsFromSplitEnv(t *testing.T) {
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_USER", "blog_user")
	t.Setenv("DB_PASSWORD", "blog_password")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_NAME", "personal_blogx")

	cfg, err := loadDatabaseConfig()
	if err != nil {
		t.Fatalf("loadDatabaseConfig returned error: %v", err)
	}
	if cfg.Port != "3306" {
		t.Fatalf("expected default mysql port 3306, got %q", cfg.Port)
	}
	want := "blog_user:blog_password@tcp(127.0.0.1:3306)/personal_blogx?parseTime=true&multiStatements=true"
	if cfg.ConnectionDSN != want {
		t.Fatalf("expected %q, got %q", want, cfg.ConnectionDSN)
	}
}
