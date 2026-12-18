# Backend (Go)

The Engineering Quest API server.

## Layout

- `cmd/api/` — program entry point (`main.go`)
- `internal/platform/` — shared plumbing: `config`, `logging`, `database`, `httpserver`
- `internal/<module>/` — feature modules (auth, catalog, content, …), filled from Day 9
- `db/migrations/` — goose SQL migrations (from Day 8)
- `db/queries/` — SQL queries compiled by sqlc (from Day 8)

## Run it

From the repository root, make sure the database is running:

```
docker compose up -d db
```

Then from this `backend` folder:

```
go run ./cmd/api
```

The server reads `../.env`. Check it:

| URL | What it tells you |
|---|---|
| http://localhost:8080/healthz | The API process is alive (does not touch the database) |
| http://localhost:8080/readyz | The API can reach PostgreSQL (503 if not) |
| http://localhost:8080/api/v1/health | Same as `/healthz`, under the versioned API |

Stop with Ctrl+C; the server finishes in-flight requests before exiting.

## Test

```
go vet ./...
go test ./...
```

GitHub Actions runs formatting, vet, tests (with the race detector) and a
build on every push that touches `backend/`.
