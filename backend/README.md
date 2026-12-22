# Maestro Backend

Go REST API for managing **workflows**, **jobs**, and **credentials**. It exposes a typed, OpenAPI-documented HTTP server backed by PostgreSQL, with encrypted-at-rest credential secrets, cursor pagination, soft deletes with restore, and a job status state machine.

## Tech stack

| Concern            | Choice                                                          |
| ------------------ | --------------------------------------------------------------- |
| Language           | Go (`go 1.27.4`)                                                 |
| HTTP router        | [chi v5](https://github.com/go-chi/chi) (RequestID, Logger, Recoverer, 120s Timeout) |
| API / OpenAPI      | [huma v2](https://huma.rocks) — typed handlers, problem+json errors, **Scalar** docs UI |
| Database           | PostgreSQL via [pgx v5](https://github.com/jackc/pgx) pool        |
| Query layer        | [sqlc](https://sqlc.dev) — type-safe generated code from SQL      |
| Migrations         | [goose](https://pressly.github.io/goose) — embedded via `go:embed`, run automatically at boot |
| Logging            | [zap](https://github.com/uber-go/zap) structured logging          |
| Pagination         | [go-paginate v4](https://github.com/booscaaa/go-paginate) — cursor-based, keyset |
| Secrets at rest    | AES-256-GCM (`internal/crypto`), base64-encoded 32-byte key       |
| Env loading        | [godotenv](https://github.com/joho/godotenv) autoload             |
| Dev hot reload     | [air](https://github.com/air-verse/air) (`.air.toml`)             |

## Project structure

```
backend/
├── cmd/                          # entrypoint & HTTP wiring
│   ├── main.go                   # bootstrap: env → db → migrate → cipher → server
│   ├── api.go                    # chi + huma router, route table, graceful shutdown
│   ├── health.go                 # GET /api/v1/health
│   └── types.go                  # application + config structs
├── internal/
│   ├── adapters/postgresql/
│   │   ├── pgdb.go               # pool, embedded goose migrations, transactions, SQLState error helpers
│   │   ├── pagination.go         # generic cursor-paginated list query helper
│   │   ├── migrations/           # goose SQL (00001–00004)
│   │   ├── queries/              # sqlc source queries (credentials, workflows, jobs)
│   │   └── sqlc/                 # generated repository code (package repo) — do not edit
│   ├── apperrors/                # huma error helpers (404/409/422/401/500) + request logging
│   ├── crypto/                   # AES-256-GCM encrypt/decrypt for credential secrets
│   ├── env/                      # GetString with fallback; fatals when a required var is missing
│   ├── logger/                   # global zap sugared logger
│   ├── credentials/              # types (huma request/response), handler, service
│   ├── workflows/                # types, handler, service
│   └── jobs/                     # types, handler, service
├── .env.example                  # required environment variables template
├── sqlc.yaml                     # sqlc config (pgx/v5, jsonb → map[string]any)
└── .air.toml                     # hot-reload config for development
```

Each domain package (`credentials`, `workflows`, `jobs`) follows the same layering:

- **types.go** — huma request/response structs; struct tags double as OpenAPI schema (`minLength`, `enum`, `default`, docs)
- **handler.go** — thin HTTP layer; maps domain errors → HTTP errors via `apperrors`
- **service.go** — business logic: validation, transactions, domain sentinel errors

## Data model

Four tables, all scoped per user (`user_id`) and all supporting soft delete (`is_deleted`):

- **credentials** — `name`, `provider`, `secret` (AES-256-GCM encrypted `bytea`), `key_version`. Partial unique index on `(user_id, name) WHERE is_deleted = false`, so a name can be reused after deletion but not twice while active.
- **workflows** — `title`, nullable `description`/`note`, `meta` jsonb. Reads include a live `job_count` via joined aggregate.
- **jobs** — belongs to a workflow (`workflow_id` FK, **ON DELETE RESTRICT** — a workflow with jobs cannot be hard-deleted). `status` enum with a state machine, `payload`/`result` jsonb, `retries`. Includes a partial index `jobs (id) WHERE status = 'queued' AND is_deleted = false` designed for worker pickup (`FOR UPDATE SKIP LOCKED`).
- **job_credentials** — many-to-many join between jobs and credentials (composite PK + index on `credential_id` for reverse lookup). Credentials referenced by jobs cannot be hard-deleted (FK).

### Job status state machine

Enforced in SQL (`UpdateJobStatus`); an illegal transition returns **409 Conflict** describing `current -> requested`:

```
  pending ──► queued ◄──────────────┐
                │                   │
                ▼                   │
              failed ───────────────┤
                ▲                   │
                │                   │
  queued ──► running ──► success ───┘
                │
                ▼
              failed
```

(Edges: `queued → running → success → queued`, `queued/running → failed`, `failed → queued`, `pending → queued`.)

- `queued` ← `pending`, `failed`, `success` (re-queue)
- `running` ← `queued`
- `success` ← `running`
- `failed` ← `queued`, `running`
- `pending` is the creation default; everything else re-enters through `queued`

### Soft delete & restore

Every entity supports:

- `DELETE /{resource}/{id}` — soft delete (`is_deleted = true`); rows disappear from normal reads
- `DELETE /{resource}/{id}?hard=true` — permanent delete; **409** if still referenced (credential in use by jobs, workflow has jobs)
- `POST /{resource}/{id}/restore` — un-delete; **409** if it would collide with an existing active row

## Getting started

### Prerequisites

- Go (version per `go.mod`)
- Docker (for PostgreSQL)
- Optional: `air` (hot reload), `sqlc` (query codegen), `goose` CLI (manual migrations)

### 1. Start PostgreSQL

From the repo root (maestro/):

```bash
docker compose up -d
```

This starts `postgres:19-alpine` on `localhost:5432` with user `admin`, password `pass`, database `backend`.

### 2. Configure environment

```bash
cp .env.example .env
```

| Variable              | Required | Description |
| --------------------- | -------- | ----------- |
| `GOOSE_DBSTRING`      | ✅        | Postgres connection string, e.g. `user=admin password=pass host=localhost port=5432 dbname=backend sslmode=disable`. Read by both the app (at boot) and the goose CLI. |
| `CREDENTIALS_ENC_KEY` | ✅        | AES-256 key: base64 of exactly 32 bytes — `openssl rand -base64 32` |
| `ADDR`                | no       | Listen address, default `:3001` |
| `ENV`                 | no       | Environment label (reported by `/health`), default `development` |

Missing required variables cause the process to exit with a log line at boot.

### 3. Run

```bash
# migrations run automatically at startup (embedded goose FS)
go run ./cmd
```

or with hot reload:

```bash
air
```

Server listens on `:3001` by default.

- **Scalar API docs:** `http://localhost:3001/docs`
- **OpenAPI 3.1 spec:** `http://localhost:3001/openapi.json`
- **Health check:** `GET http://localhost:3001/api/v1/health` → `{"status":"ok","success":true,"env":"development"}`

## API reference

All routes are under `/api/v1`. Request/response bodies are defined by the huma types in each domain package, so the live docs at `/docs` are always authoritative.

### Health

| Method | Path             | Notes |
| ------ | ---------------- | ----- |
| GET    | `/health`        | Liveness + env label |

### Credentials

| Method | Path                      | Success | Errors |
| ------ | ------------------------- | ------- | ------ |
| POST   | `/credentials`            | 201     | 409 duplicate name · 422 validation |
| GET    | `/credentials`            | 200     | — |
| GET    | `/credentials/{id}`       | 200     | 404 |
| PUT    | `/credentials/{id}`       | 200     | 404 · 409 duplicate name |
| DELETE | `/credentials/{id}`       | 204     | 404 · 409 in use by jobs (hard delete only) |
| POST   | `/credentials/{id}/restore` | 204   | 404 · 409 name collision |

Secrets are encrypted on write (`secret` never appears in responses — reads return `id, name, provider, key_version, created_at, updated_at`).

### Workflows

| Method | Path                       | Success | Errors |
| ------ | -------------------------- | ------- | ------ |
| POST   | `/workflows`               | 201     | 422 validation |
| GET    | `/workflows`               | 200     | — |
| GET    | `/workflows/{id}`          | 200     | 404 |
| PUT    | `/workflows/{id}`          | 200     | 404 |
| DELETE | `/workflows/{id}`          | 204     | 404 · 409 has jobs (hard delete only) |
| POST   | `/workflows/{id}/restore`  | 204     | 404 |

### Jobs

| Method | Path                          | Success | Errors |
| ------ | ----------------------------- | ------- | ------ |
| POST   | `/jobs`                       | 201     | 422 unknown workflow/credential · 422 validation |
| GET    | `/workflows/{id}/jobs`        | 200     | — |
| GET    | `/jobs/{id}`                  | 200     | 404 |
| PATCH  | `/jobs/{id}`                  | 200     | 404 · 422 unknown credential · 422 no updatable fields |
| PATCH  | `/jobs/{id}/status`           | 200     | 404 · 409 invalid transition |
| DELETE | `/jobs/{id}`                  | 204     | 404 |
| POST   | `/jobs/{id}/restore`          | 204     | 404 |

Job creation validates the workflow and all `credential_ids` up front, then creates the job and attaches credentials in a single transaction. `PATCH /jobs/{id}` only updates fields present in the body (title, payload, credential_ids — the latter replaces the full attachment set).

### List pagination

All list endpoints are cursor-paginated (keyset, `limit+1` probe row for `has_next` detection) and return a `CursorPage` envelope with `items`, `has_next`, and `links` built from the current request URL.

Query parameters (per resource, `sort`/`search_fields` whitelists differ):

| Param           | Default          | Description |
| --------------- | ---------------- | ----------- |
| `cursor`        | —                | Opaque cursor from `links.next` of the previous page |
| `limit`         | `10` (1–100)     | Page size |
| `search`        | —                | Case-insensitive substring match |
| `sort`          | `-created_at,-id`| Comma-separated columns; `-` prefix = descending. Whitelisted enum per endpoint |
| `search_fields` | resource default | Columns `search` applies to (whitelisted) |
| `deleted`       | `false`          | List soft-deleted rows instead of active ones |

Sort/search values pass through huma enums before reaching SQL — no raw user input hits `ORDER BY`/`WHERE` fragments.

### Error model

Errors are RFC 9457 problem+json (huma). Mapping is explicit in each handler:

| Status | When |
| ------ | ---- |
| 400    | Path/query parameter validation failure (huma built-in, e.g. bad `limit`/`sort`) |
| 404    | Resource not found (also: missing/soft-deleted rows) |
| 409    | Conflict: duplicate name, in-use resource, invalid status transition |
| 422    | Unprocessable: body validation failure (huma built-in) or domain rule — unknown credential/workflow reference, empty update |
| 500    | Anything else — logged with method/path; client sees a generic message |

## Development

### Migrations

Migrations live in `internal/adapters/postgresql/migrations/` and are **embedded into the binary** and applied automatically (`goose.UpContext`) on every boot. To manage them manually:

```bash
# from repo root, with .env loaded
goose up
goose down
```

### sqlc codegen

Query SQL lives in `internal/adapters/postgresql/queries/`; the schema is read from the migrations directory (`sqlc.yaml`). After changing SQL or migrations:

```bash
sqlc generate
```

This regenerates `internal/adapters/postgresql/sqlc/` (package `repo`). The generated `Querier` interface doubles as the transaction-aware query type (`WithTransaction` hands the same interface to service callbacks), and jsonb columns are mapped natively to `map[string]any`.

### Build & test

```bash
go build ./...
go vet ./...
```

## Design notes

- **Layering** — handlers never touch the DB; services own logic and speak in sentinel errors (`ErrCredentialNotFound`, `ErrWorkflowInUse`, `ErrInvalidTransition`, …); handlers translate those to HTTP codes. Repos are sqlc-generated and pure SQL.
- **Postgres error mapping** — `pgdb.IsUniqueViolation` / `IsForeignKeyViolation` (SQLSTATE 23505 / 23503+23001) translate constraint failures into domain errors instead of 500s.
- **Transactions** — multi-step writes (job create, job update + credential re-attach) run inside `WithTransaction` with a tx-scoped `Querier`.
- **Encryption** — credential secrets are sealed with AES-256-GCM using a random nonce prefixed to the ciphertext, base64-encoded into `bytea`. `key_version` exists for future key rotation (`RotateCredentialKey` query already compares the old secret before swapping).
- **Deferred cleanup** — `PurgeDeletedCredentials` (soft-deleted rows older than 30 days, skipping anything still attached to a job) is defined in SQL, awaiting a scheduled worker.

## Current limitations / TODOs

- **Auth** — all `/api/v1` routes sit behind `auth.AuthMiddleware` (JWT verified against the Hono auth service's JWKS endpoint); handlers read `auth.UserID(ctx)` and pass it into services, so every query is scoped per user. No more hardcoded `test-1`.
- **No key rotation** — `key_version` is fixed at `1`; rotation is stubbed in schema/queries but not implemented.
- **No tests yet** — no `_test.go` files exist so far.
- **No worker** — job status transitions are API-driven; the queued-index hints at a future `FOR UPDATE SKIP LOCKED` worker, but nothing consumes the queue yet.
