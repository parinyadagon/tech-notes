package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"personal-bloggx/config"
	"personal-bloggx/utils/hasher"
)

func main() {
	username := flag.String("username", "admin", "admin username")
	email := flag.String("email", "", "admin email (required)")
	password := flag.String("password", "", "admin password (required)")
	role := flag.String("role", "admin", "user role: admin | author")
	flag.Parse()

	if *email == "" || *password == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/seed -email=<email> -password=<password> [-username=<name>] [-role=admin|author]")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := config.NewDB(cfg.DBDriver, cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	hash, err := hasher.Hash(*password)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}

	var id uint
	switch cfg.DBDriver {
	case "mysql":
		result, err := db.Exec(
			`INSERT INTO users (username, email, password_hash, role) VALUES (?, ?, ?, ?)`,
			*username, *email, hash, *role,
		)
		if err != nil {
			log.Fatalf("insert user: %v", err)
		}
		insertID, err := result.LastInsertId()
		if err != nil {
			log.Fatalf("read inserted user id: %v", err)
		}
		id = uint(insertID)
	case "postgres":
		if err := db.QueryRow(
			`INSERT INTO users (username, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id`,
			*username, *email, hash, *role,
		).Scan(&id); err != nil {
			log.Fatalf("insert user: %v", err)
		}
	default:
		log.Fatalf("unsupported database driver: %s", cfg.DBDriver)
	}

	fmt.Printf("created user: id=%d username=%s email=%s role=%s\n", id, *username, *email, *role)
}
