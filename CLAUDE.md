# fiber-first-app

User CRUD REST API in Go (Fiber v2 + pgx + PostgreSQL). Portfolio project for backend roles. Public repo, branch `master`.

## Run and test
- Go is at `~/.local/go/bin` (add it to PATH if `go` isn't found).
- Unit tests, no database needed: `go test -race ./...`
- Full stack: `docker compose up --build` (API on :3000, Postgres schema from `db/init/`). Needs `DATABASE_URL` when run without Compose.
- Swagger docs are generated into `docs/`.
- CI (`.github/workflows/ci.yml`): gofmt, go vet, tests with -race, build.

## Conventions
- Responses use `UserResponse`; never return password hashes.
- Validation errors → 400, missing → 404, duplicate email → 409; health at `/healthz` and `/readyz`.
- Fiber v2.32 has no `ShutdownWithTimeout`; use `Shutdown()`.
- Commits: no Claude co-author lines.

## Status (2026-12-12)
Done: no hashes in responses, validation and status codes, unit tests, health checks, graceful shutdown, CI, Dockerfile (~47 MB, non-root) and Compose.

## Next
- [ ] Integration tests against real Postgres (testcontainers or Compose)
- [ ] Authentication (JWT; `aws/cognito.go` exists but isn't wired up)
