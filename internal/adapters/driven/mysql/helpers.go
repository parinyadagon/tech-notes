package mysql

import (
	"context"
	"database/sql"
	"errors"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

type dbRunner interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func insertAndAssignID(ctx context.Context, runner dbRunner, id *uint, query string, args ...any) error {
	res, err := runner.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	insertedID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	*id = uint(insertedID)
	return nil
}

func isUniqueViolation(err error) bool {
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
