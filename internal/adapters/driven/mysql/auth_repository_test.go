package mysql

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	mysqlDriver "github.com/go-sql-driver/mysql"

	"tech-notes/internal/core/domain"
)

func TestUserRepositoryCreateMapsMySQLUniqueViolation(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(`INSERT INTO users (username, email, password_hash, role) VALUES (?, ?, ?, ?)`).
		WithArgs("author", "author@example.com", "hash", domain.RoleAuthor).
		WillReturnError(&mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry"})

	repo := NewUserRepository(db)
	err = repo.Create(context.Background(), &domain.User{
		Username:     "author",
		Email:        "author@example.com",
		PasswordHash: "hash",
		Role:         domain.RoleAuthor,
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestUserRepositoryUpdateMapsMySQLUniqueViolation(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(`UPDATE users SET username=?, email=?, password_hash=?, role=?, updated_at=NOW() WHERE id=?`).
		WithArgs("author", "author@example.com", "hash", domain.RoleAuthor, uint(8)).
		WillReturnError(&mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry"})

	repo := NewUserRepository(db)
	err = repo.Update(context.Background(), &domain.User{
		ID:           8,
		Username:     "author",
		Email:        "author@example.com",
		PasswordHash: "hash",
		Role:         domain.RoleAuthor,
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}
