package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type dbRunner interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func insertAndAssignID(ctx context.Context, runner dbRunner, id *uint, query string, args ...any) error {
	var insertedID uint
	if err := runner.QueryRowContext(ctx, query+" RETURNING id", args...).Scan(&insertedID); err != nil {
		return err
	}
	*id = insertedID
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
