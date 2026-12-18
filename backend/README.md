# Backend (Go)

Go API server, built from Day 5. Layout:

- `cmd/api/` — program entry point
- `internal/<module>/` — one folder per module (handler, service, store, tests)
- `db/migrations/` — goose SQL migrations
- `db/queries/` — SQL queries compiled by sqlc
