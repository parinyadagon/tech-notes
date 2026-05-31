package config

import "testing"

func TestMigrationDatabaseURL(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		dsn    string
		want   string
	}{
		{name: "postgres keeps url", driver: "postgres", dsn: "postgres://user:pass@localhost/db?sslmode=disable", want: "postgres://user:pass@localhost/db?sslmode=disable"},
		{name: "mysql prefixes driver dsn", driver: "mysql", dsn: "user:pass@tcp(localhost:3306)/db", want: "mysql://user:pass@tcp(localhost:3306)/db"},
		{name: "mysql keeps url dsn", driver: "mysql", dsn: "mysql://user:pass@tcp(localhost:3306)/db", want: "mysql://user:pass@tcp(localhost:3306)/db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := migrationDatabaseURL(tt.driver, tt.dsn)
			if err != nil {
				t.Fatalf("migrationDatabaseURL returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestDatabaseSQLDSN(t *testing.T) {
	got := databaseSQLDSN("mysql", "mysql://user:pass@tcp(localhost:3306)/db")
	if got != "user:pass@tcp(localhost:3306)/db" {
		t.Fatalf("expected mysql driver dsn without scheme, got %q", got)
	}
}
