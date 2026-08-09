package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

// Database tables.
type Table string

const TableItems Table = "items"

// pgUniqueViolation is SQLSTATE 23505, the only driver error code the repository
// layer translates into a domain error rather than a 500.
const pgUniqueViolation = "23505"

type RepositoryOption struct {
	pkg.OptionsApplication
}

type Repository struct {
	Item IItemRepository
}

// TransactionWrapper runs fn inside a transaction, rolling back on error or panic.
// Multi-statement writes go through it so a request never half-commits.
func TransactionWrapper(ctx context.Context, db *sqlx.DB, fn func(tx *sqlx.Tx) error) (err error) {
	if db == nil {
		return pkg.NewDatabaseError(fmt.Errorf("database connection not found"))
	}

	tx, err := db.BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return pkg.NewDatabaseError(err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			err = pkg.NewDatabaseError(fmt.Errorf("panic: %v", p))
		}
	}()

	if err = fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err = tx.Commit(); err != nil {
		return pkg.NewDatabaseError(err)
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}
