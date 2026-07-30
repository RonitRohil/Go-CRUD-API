# go-crud-api

A small Task CRUD REST API built on the Go standard library only (`net/http` + `database/sql`), backed by PostgreSQL. Built as the hands-on companion to `Study/Coding/Go-Notes/` — every pattern used here (structs/interfaces, error wrapping, goroutine-safe middleware, `context`, table-driven tests) is explained in those notes first.

Deliberately built without a framework (no Gin/Echo/Chi) so the underlying mechanics are visible — request routing, JSON encode/decode, connection pooling, middleware chaining — rather than hidden behind framework magic. Once this feels natural, trying the same app in Gin is a good next step and a quick comparison exercise.

## Project layout

```
cmd/api/main.go                       — entrypoint: wires config, DB, repo, handlers, starts the server
internal/config/config.go             — env var loading
internal/db/postgres.go               — connection pool setup + health ping
internal/models/task.go               — Task struct + Create/Update input shapes
internal/repository/task_repository.go — TaskRepository interface + Postgres implementation
internal/handlers/task_handler.go     — HTTP handlers (parse request -> call repo -> write JSON)
internal/handlers/task_handler_test.go — handler tests using a fake in-memory repository
migrations/schema.sql                 — the one table this app needs
.env.example                          — copy to .env and adjust for your machine
```

## Prerequisites

- Go 1.22+ (`go version` to check — Windows and Mac installers at https://go.dev/dl/)
- PostgreSQL running locally (or any reachable instance), with a database created for this app

## Setup

```bash
# 1. Create the database (adjust user/password to your local Postgres setup)
createdb go_crud_api

# 2. Apply the schema
psql "postgres://postgres:postgres@localhost:5432/go_crud_api" -f migrations/schema.sql

# 3. Install dependencies
go mod tidy

# 4. Copy the env template and adjust — this IS read automatically now
cp .env.example .env
# internal/config/config.go calls godotenv.Load() on startup, which reads .env
# from the current working directory. Just edit the file and re-run `go run ./cmd/api` —
# no manual `export` needed. If .env is missing, real environment variables are used
# instead (that's the production path — no code change needed to deploy without a .env file).

# 5. Run
go run ./cmd/api
```

You should see:

```
starting go-crud-api (port=8080 db=<configured>)
listening on :8080
```

## Run the tests

```bash
go test ./... -v
```

The handler tests use an in-memory `fakeTaskRepository` — no database needed to run them. This is the payoff of depending on the `TaskRepository` interface instead of the concrete Postgres struct (see `Go-Notes/02-Structs-Interfaces-Errors`).

## API

| Method | Path | Body | Description |
|---|---|---|---|
| GET | `/healthz` | — | liveness check |
| GET | `/tasks` | — | list all tasks |
| POST | `/tasks` | `{"title": "...", "description": "..."}` | create a task |
| GET | `/tasks/{id}` | — | get one task |
| PUT | `/tasks/{id}` | `{"title": "...", "description": "...", "done": true}` (any subset) | partial update |
| DELETE | `/tasks/{id}` | — | delete a task |

### Example requests (curl)

```bash
# create
curl -X POST localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","description":"finish the CRUD app"}'

# list
curl localhost:8080/tasks

# get one
curl localhost:8080/tasks/1

# partial update — only flips "done", leaves title/description untouched
curl -X PUT localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"done": true}'

# delete
curl -X DELETE localhost:8080/tasks/1
```

## What to study next, once this feels comfortable

1. **Add a `PATCH` vs `PUT` distinction** — right now `PUT` behaves like a partial update via `COALESCE`, which is technically more PATCH semantics. Try adding a true `PUT` (full replace, validates all fields present) alongside a `PATCH` (partial) to internalize the difference.
2. **Add input validation** beyond "title is required" — e.g., max length, trimming whitespace. This is where a validation library (`go-playground/validator`) usually enters a real codebase.
3. **Add pagination to `GET /tasks`** using `LIMIT`/`OFFSET` or cursor-based pagination — directly relevant given your DBMS notes on cursor pagination (`Study/Coding/DBMS-Notes/02-Schema-Pagination-Multitenancy`).
4. **Swap `lib/pq` for `pgx`** — the more actively maintained, higher-performance Postgres driver; a good exercise in reading Go library docs and adjusting the `db` package with minimal blast radius, thanks to the repository interface boundary.
5. **Containerize it** — write a `Dockerfile` (multi-stage build: `golang:1.22` to compile a static binary, then copy into a minimal `scratch`/`alpine` image) and a `docker-compose.yml` with Postgres alongside it. This is likely close to how WeCredit actually ships Go services.
6. **Add a worker/background job** using the goroutine + channel worker-pool pattern from `Go-Notes/04-Concurrency-Basics` — e.g., a cleanup job that runs every N minutes and deletes tasks marked done for over 30 days.
