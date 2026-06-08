package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"

	"tech-notes/internal/core/domain"
)

func TestUserRepositoryCreateMapsPostgresUniqueViolation(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO users (username, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id`).
		WithArgs("author", "author@example.com", "hash", domain.RoleAuthor).
		WillReturnError(&pgconn.PgError{Code: "23505"})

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

func TestUserRepositoryUpdateMapsPostgresUniqueViolation(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(`UPDATE users SET username=$1, email=$2, password_hash=$3, role=$4, updated_at=NOW() WHERE id=$5`).
		WithArgs("author", "author@example.com", "hash", domain.RoleAuthor, uint(8)).
		WillReturnError(&pgconn.PgError{Code: "23505"})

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
