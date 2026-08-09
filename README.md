# go-service-template

Starting point for a Go HTTP service: Echo v5, Postgres (pgx + sqlx), golang-migrate on boot, spec-first OpenAPI via oapi-codegen, layered `handler -> service -> repository`, graceful shutdown, structured logging.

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
make generate   # regenerate internal/app/api from api/openapi.yaml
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
internal/app/api/             generated wire types + ServerInterface, plus validation and model mapping
api/openapi.yaml              the API contract; everything in internal/app/api is generated from it
```

## The spec is the contract

`api/openapi.yaml` is the source of truth for paths, parameters, and wire types. `make generate` turns it into `internal/app/api/openapi.gen.go`: the request/response structs, `ServerInterface`, and the route table.

Nothing declares a route by hand. `server.Router` only calls `api.RegisterHandlers`, and `handler.Handlers` is asserted against `api.ServerInterface`, so a spec change with no matching handler is a build failure rather than a 404 found in staging. `make generate-check` fails when the committed generated file has drifted from the spec.

Never edit `openapi.gen.go`. Hand-written behaviour on generated types (validation, paging, model mapping) lives beside it in `internal/app/api/api.go`.

## Adding a resource

Mirroring `item`:

1. `api/openapi.yaml` — the paths and schemas, then `make generate`
2. `migrations/00000N_<name>.up.sql` + `.down.sql`
3. `internal/app/repository/model/<name>.go` — the struct with `db` tags
4. `internal/app/repository/<name>.go` — `I<Name>Repository` + `Initiate<Name>Repository`
5. `internal/app/service/<name>.go` — `I<Name>Service` + `Initiate<Name>Service`
6. `internal/app/handler/<name>.go` — the generated method signatures, then embed the new handler in `handler.Handlers`

Then register it in `cmd.repositoryConnector` and `cmd.serviceConnector`. Routing needs no edit: it comes from the spec.

## Conventions

- Every layer boundary returns `*pkg.AppError`. Handlers never build a status code from scratch; they call `respondError`.
- Repositories translate driver errors (`sql.ErrNoRows`, unique violation `23505`) into domain errors. Everything else becomes a 500 and gets logged with the driver detail.
- Every response carries the same envelope (`status`, `message`, then `data` or `error`), declared once per schema in the spec.
- Multi-statement writes go through `repository.TransactionWrapper`.
- Tests are table-driven with named subtests. Handler tests stub the service interface, so the HTTP surface is testable without a database.

## API

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/items` | Create |
| `GET` | `/api/v1/items?limit=&offset=` | List, newest first |
| `GET` | `/api/v1/items/{id}` | Fetch one |
| `GET` | `/healthz` | Liveness |

Generated from `api/openapi.yaml`; that file is the authoritative version.
