package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	pgdb "github.com/fury175/maestro/backend/internal/adapters/postgresql"
	"github.com/fury175/maestro/backend/internal/crypto"
	"github.com/fury175/maestro/backend/internal/env"
	"github.com/fury175/maestro/backend/internal/logger"

	"github.com/booscaaa/go-paginate/v4/paginate"
	_ "github.com/joho/godotenv/autoload"
)

const version = "0.0.1"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// connect to database
	pool, err := pgdb.Connect(ctx, env.GetString("GOOSE_DBSTRING"))
	if err != nil {
		logger.Log.Errorf("failed to connect to database", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()
	logger.Log.Info("connected to database")

	// one handle for migrations, queries and transactions
	db := pgdb.New(pool)

	// run migrations
	if err := db.Migrate(ctx); err != nil {
		logger.Log.Error("migrations", "error", err)
		os.Exit(1)
	}

	// initialize crypto
	cipher, err := crypto.New(env.GetString("CREDENTIALS_ENC_KEY"))
	if err != nil {
		logger.Log.Error("crypto init", "error", err)
		os.Exit(1)
	}

	// list queries request limit+1 rows to detect has_next; the library's
	// default clamp of 100 would swallow the probe row at limit=100
	paginate.SetMaxLimit(1000)

	app := &application{
		config: config{
			addr: env.GetString("ADDR", ":3001"),
			env:  env.GetString("ENV", "development"),
		},
		db:     db,
		cipher: cipher,
	}

	if err := app.run(ctx, app.mount()); err != nil {
		logger.Log.Errorw("server error", "error", err)
		os.Exit(1)
	}
}
