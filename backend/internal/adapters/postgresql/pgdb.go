package pgdb

import (
	"context"
	"embed"
	"errors"
	"fmt"

	repo "github.com/fury175/maestro/backend/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

type PgxDB struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *PgxDB {
	return &PgxDB{pool: pool}
}

func (db *PgxDB) Queries() *repo.Queries {
	return repo.New(db.pool)
}

func (db *PgxDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return db.pool.Query(ctx, sql, args...)
}

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func (pgdb *PgxDB) Migrate(ctx context.Context) error {
	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	db := stdlib.OpenDBFromPool(pgdb.pool)
	defer db.Close()

	if err := goose.UpContext(ctx, db, "migrations"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

func (db *PgxDB) WithTransaction(ctx context.Context, fn func(q repo.Querier) error) error {
	tx, err := db.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(repo.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

const (
	sqlstateUniqueViolation     = "23505"
	sqlstateForeignKeyViolation = "23503"
	sqlstateRestrictViolation   = "23001"
)

// IsUniqueViolation reports whether err is a Postgres unique violation.
func IsUniqueViolation(err error) bool {
	return hasSQLState(err, sqlstateUniqueViolation)
}

// IsForeignKeyViolation reports whether a referential-integrity constraint
// blocked the operation. Postgres raises 23503 for NO ACTION/CASCADE FKs but
// 23001 for RESTRICT ones — both mean "in use / bad reference".
func IsForeignKeyViolation(err error) bool {
	return hasSQLState(err, sqlstateForeignKeyViolation) || hasSQLState(err, sqlstateRestrictViolation)
}

func hasSQLState(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
