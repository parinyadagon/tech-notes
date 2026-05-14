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

	db, err := config.NewDB(cfg.DBDSN)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	hash, err := hasher.Hash(*password)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}

	result, err := db.Exec(
		`INSERT INTO users (username, email, password_hash, role) VALUES (?, ?, ?, ?)`,
		*username, *email, hash, *role,
	)
	if err != nil {
		log.Fatalf("insert user: %v", err)
	}

	id, _ := result.LastInsertId()
	fmt.Printf("created user: id=%d username=%s email=%s role=%s\n", id, *username, *email, *role)
}
