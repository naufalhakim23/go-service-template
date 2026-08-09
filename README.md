# go-service-template

Starting point for a Go HTTP service: Echo v5, Postgres (pgx + sqlx), golang-migrate on boot, layered `handler -> service -> repository`, graceful shutdown, structured logging.

Ships with one example resource (`items`) wired end to end so the pattern is visible instead of documented. Rename it or delete it.

## Create a new service

```bash
go run golang.org/x/tools/cmd/gonew@latest \
  github.com/naufalhakim23/go-service-template \
  github.com/acme/billing-svc

cd billing-svc && cp .env.example .env && make db-up && make start
```

`gonew` copies the template and rewrites the module path and every import. If the template is not published to a proxy yet, use the bundled script from a local checkout, which falls back to a copy plus rewrite:

```bash
./scripts/new.sh github.com/acme/billing-svc ~/code/billing-svc
```

The script also copies `.env`, removes itself from the new repo, runs `go mod tidy` and `go build`, and `git init`s.

## Run

```bash
cp .env.example .env
make db-up      # postgres on :5432
make start      # service on :8080
make test
```

Migrations run automatically at boot, so a fresh database needs no setup step.

## Layout

```
main.go                       thin entry, calls cmd.Execute
cmd/cmd.go                    composition root: config -> db -> migrations -> repo -> service -> server
config/                       env into a typed Config
migrations/                   embedded .sql + golang-migrate runner
pkg/driver/                   database drivers (import-safe from anywhere)
internal/pkg/                 AppError, error codes, messages, shared OptionsApplication
internal/app/server/          Echo instance, middleware, routes, graceful shutdown
internal/app/handler/         HTTP in/out only: bind, validate, map errors to status
internal/app/service/         business rules, orchestration, logging of decisions
internal/app/repository/      SQL and transactions
internal/app/repository/model domain structs with db tags
internal/app/payload/         request/response DTOs, validation, model <-> DTO mapping
```

## Adding a resource

Five files, mirroring `item`:

1. `migrations/00000N_<name>.up.sql` + `.down.sql`
2. `internal/app/repository/model/<name>.go` — the struct with `db` tags
3. `internal/app/repository/<name>.go` — `I<Name>Repository` + `Initiate<Name>Repository`
4. `internal/app/service/<name>.go` — `I<Name>Service` + `Initiate<Name>Service`
5. `internal/app/payload/<name>.request.go` + `.response.go`, then `internal/app/handler/<name>.go`

Then register it in `cmd.repositoryConnector`, `cmd.serviceConnector`, and `server.Router`. Those three are the only places wiring lives.

## Conventions

- Every layer boundary returns `*pkg.AppError`. Handlers never build a status code from scratch; they call `respondError`.
- Repositories translate driver errors (`sql.ErrNoRows`, unique violation `23505`) into domain errors. Everything else becomes a 500 and gets logged with the driver detail.
- Responses use `payload.BaseResponse` so every endpoint has the same envelope.
- Multi-statement writes go through `repository.TransactionWrapper`.
- Tests are table-driven with named subtests. Handler tests stub the service interface, so the HTTP surface is testable without a database.

## API

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/items` | Create |
| `GET` | `/api/v1/items?limit=&offset=` | List, newest first |
| `GET` | `/api/v1/items/:id` | Fetch one |
| `GET` | `/healthz` | Liveness |
