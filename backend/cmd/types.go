package main

import (
	pgdb "github.com/fury175/maestro/backend/internal/adapters/postgresql"
	"github.com/fury175/maestro/backend/internal/crypto"
)

type application struct {
	config config
	db     *pgdb.PgxDB
	cipher *crypto.Cipher
}

type config struct {
	addr string
	env  string
}
