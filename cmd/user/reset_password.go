package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"tech-notes/config"
	mysqlrepo "tech-notes/internal/adapters/driven/mysql"
	postgresrepo "tech-notes/internal/adapters/driven/postgres"
	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
	"tech-notes/internal/core/service"
)

const minPasswordLength = 8

type cliEnv struct {
	resetPassword func(context.Context, string, string) error
	readPassword  func(string) (string, error)
}

func defaultCLIEnv() cliEnv {
	return cliEnv{
		resetPassword: realResetPassword,
		readPassword:  readTerminalPassword,
	}
}

func run(args []string, stdout, stderr io.Writer, env cliEnv) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "reset-password":
		return runResetPassword(args[1:], stdout, stderr, env)
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runResetPassword(args []string, stdout, stderr io.Writer, env cliEnv) int {
	flags := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	email := flags.String("email", "", "user email")
	password := flags.String("password", "", "new password")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printResetPasswordUsage(stdout)
			return 0
		}
		fmt.Fprintf(stderr, "%v\n\n", err)
		printResetPasswordUsage(stderr)
		return 2
	}

	normalizedEmail := strings.TrimSpace(*email)
	if normalizedEmail == "" {
		fmt.Fprintln(stderr, "email is required")
		printResetPasswordUsage(stderr)
		return 2
	}

	newPassword := *password
	if newPassword == "" {
		first, err := env.readPassword("New password: ")
		if err != nil {
			fmt.Fprintf(stderr, "read password: %v\n", err)
			return 1
		}
		second, err := env.readPassword("Confirm password: ")
		if err != nil {
			fmt.Fprintf(stderr, "read password confirmation: %v\n", err)
			return 1
		}
		if first != second {
			fmt.Fprintln(stderr, "password confirmation does not match")
			return 1
		}
		newPassword = first
	}

	if len(newPassword) < minPasswordLength {
		fmt.Fprintf(stderr, "password must be at least %d characters\n", minPasswordLength)
		return 2
	}

	if err := env.resetPassword(context.Background(), normalizedEmail, newPassword); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			fmt.Fprintf(stderr, "user not found: email=%s\n", normalizedEmail)
			return 1
		}
		fmt.Fprintf(stderr, "reset password: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "password reset: email=%s\n", normalizedEmail)
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  user reset-password -email <email> [-password <new-password>]")
}

func printResetPasswordUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  user reset-password -email <email> [-password <new-password>]")
}

func readTerminalPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(password), nil
}

func realResetPassword(ctx context.Context, email, password string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	db, err := config.NewDB(cfg.DBDriver, cfg.DatabaseDSN)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer db.Close()

	userRepo, sessionRepo, err := authRepositories(cfg.DBDriver, db)
	if err != nil {
		return err
	}

	return resetPassword(ctx, email, password, userRepo, sessionRepo)
}

func authRepositories(driver string, db *sql.DB) (port.UserRepository, port.SessionRepository, error) {
	switch driver {
	case "mysql":
		return mysqlrepo.NewUserRepository(db), mysqlrepo.NewSessionRepository(db), nil
	case "postgres":
		return postgresrepo.NewUserRepository(db), postgresrepo.NewSessionRepository(db), nil
	default:
		return nil, nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
}

func resetPassword(ctx context.Context, email, password string, userRepo port.UserRepository, sessionRepo port.SessionRepository) error {
	user, err := userRepo.FindByEmail(ctx, email)
	if err != nil {
		return err
	}

	authSvc := service.NewAuthService(userRepo, sessionRepo)
	_, err = authSvc.UpdateUser(ctx, user.ID, domain.UpdateUserInput{Password: &password})
	return err
}
