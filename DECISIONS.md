# Decisions

Why the template is shaped this way, and what it trades away.

## Layered, not hexagonal

`handler -> service -> repository` with interfaces at the service and repository boundary. Enough seams to stub a service in a handler test and swap a repository, without the port/adapter ceremony that costs a package per direction.

**Tradeoff**: `service` imports `repository` directly, so the domain is not independent of persistence. For a service of this size, the indirection needed to fix that buys nothing.

## Wiring is manual, in one file

`cmd/cmd.go` constructs everything. No DI container, no `init()` registration, no reflection.

**Tradeoff**: adding a resource means editing three known places. In exchange, the entire dependency graph is readable top to bottom, and a missing wire is a compile error rather than a nil at runtime.

## sqlx, not an ORM

Queries are SQL. `sqlx` supplies struct scanning and named parameters and nothing else.

**Tradeoff**: no free migrations from struct tags and no lazy relations. Worth it because the query the database runs is the query in the file, which is what matters when a page is slow at 3 AM.

## Migrations run on boot

`golang-migrate` with the `.sql` files embedded in the binary. A deploy cannot drift from its schema, and a fresh clone needs no setup step.

**Tradeoff**: two instances starting at once contend, though golang-migrate's lock makes that safe rather than corrupting. If the service ever scales to many replicas with heavy migrations, move this to a release job.

## The OpenAPI spec is the source of truth

`api/openapi.yaml` is written first. `oapi-codegen` (`echo5-server` + `models`) turns it into `internal/app/api/openapi.gen.go`: wire types, `ServerInterface`, and the route table. `handler.Handlers` is asserted against that interface, so adding an operation to the spec without implementing it fails the build, and a handler whose parameters drift from the spec fails the build too. Routes exist in exactly one place.

The plain server is generated rather than the strict one. Strict mode would also enforce response types, but it takes ownership of serialization, which fights the shared `status`/`message`/`data` envelope and the single `respondError` path. Route and parameter enforcement is where most of the drift actually happens.

**Tradeoff**: request bodies are only validated by hand in `internal/app/api/api.go`. `maxLength` and `minimum` in the spec are documentation; nothing rejects a violating request until `Validate()` runs. Add `oapi-codegen/echo-middleware` for spec-driven request validation when a service needs it, at the cost of a second parse of every body.

`go tool` pins the generator in `go.mod`, so `make generate` produces the same output on every machine with no separately installed binary. `make generate-check` fails when the committed file has drifted.

## One AppError shape

Every layer returns `*pkg.AppError` carrying a machine-readable code, a caller-facing message, and the HTTP status. The handler maps it once. Anything that is not an `AppError` is by definition a bug: it is logged with the driver detail and collapses to a generic 500, so internal errors never leak.

## The example resource stays

`items` exists so the pattern is executable rather than described. It is five small files plus a migration, and deleting it is a two-minute job. A skeleton with no slice makes the first resource a guessing game.

## Not included

Deliberately absent until a project actually needs them: auth, rate limiting, i18n, request-ID middleware, spec-driven request validation middleware, an embedded spec served at runtime, generated clients, metrics. Each one is a real decision that depends on the deployment, and a template that guesses wrong costs more than one that stays quiet.
