# fiber-first-app

[![CI](https://github.com/SaurabhT91/fiber-first-app/actions/workflows/ci.yml/badge.svg)](https://github.com/SaurabhT91/fiber-first-app/actions/workflows/ci.yml)

My first Go project: a **CRUD REST API for users** built with the **Fiber** web framework and **PostgreSQL**, written to learn how Go structures a web service compared with Laravel.

> **Status: learning project.** Part of my move from PHP into Go for backend and platform work.

## What it does

- Create, read, update and delete users over a JSON API
- Hashes passwords with **bcrypt** before storing them
- Uses a **pgx connection pool** for PostgreSQL
- Structured logging with **logrus** to stdout and a log file
- Swagger UI served at `/swagger/` (generated with swaggo)

## Endpoints

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/api/users` | List users |
| GET | `/api/users/:id` | Get one user |
| POST | `/api/users` | Create a user |
| PUT | `/api/users/:id` | Update a user |
| DELETE | `/api/users/:id` | Delete a user |

## Health checks

| Endpoint | Meaning |
| --- | --- |
| `GET /healthz` | Liveness: the process is up (never touches the DB) |
| `GET /readyz` | Readiness: PostgreSQL answers a ping within 2 s, otherwise `503` |

The server also shuts down gracefully on `SIGTERM` (what `docker stop` and Kubernetes send), letting in-flight requests finish.

## Configuration

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `DATABASE_URL` | yes | none | PostgreSQL connection string |
| `PORT` | no | `3000` | Port to listen on |
| `LOG_FILE` | no | none | Also write logs to this file (logs always go to stdout) |

## Project structure

```
main.go           # app setup: logging, DB, health checks, routes, graceful shutdown
routes/           # route groups
handlers/         # CRUD handlers, validation, health checks + tests
models/user.go    # User struct
db/connection.go  # pgx pool, reads DATABASE_URL
db/init/          # SQL schema, run by the Postgres container on first start
Dockerfile        # multi-stage build: golang → alpine, non-root
docs/             # generated Swagger spec
```

## Run with Docker (recommended)

```bash
docker compose up -d --build
curl localhost:3000/readyz   # {"database":"ok","status":"ok"}
```

This starts PostgreSQL (the `users` table is created from `db/init/`) and the API on
http://localhost:3000. The API image is a multi-stage build: Go compiles a static
binary, and the final Alpine image (~47 MB) runs it as a non-root user with a
healthcheck. Stop with `docker compose down` (add `-v` to wipe the database).

## Run it locally (without Docker)

```bash
# PostgreSQL with a users table:
# CREATE TABLE users (id SERIAL PRIMARY KEY, name TEXT, email TEXT UNIQUE,
#                     password TEXT, created_at TIMESTAMPTZ, updated_at TIMESTAMPTZ);

export DATABASE_URL="postgres://USER:PASSWORD@localhost:5432/golangcrud?sslmode=disable"
go run .
# API on http://localhost:3000, Swagger UI on http://localhost:3000/swagger/
```

## Tests

```bash
go test ./...
```

The handler tests send requests through Fiber's `app.Test` and cover the
paths that are rejected before any database call, so they run without Postgres.

## What I learned / next steps

- [x] Require `DATABASE_URL` instead of falling back to a default connection string
- [x] Never return password hashes; responses use a separate `UserResponse` struct
- [x] Validate input (name, email format, password length) and return 400/404/409 instead of 500
- [x] Unit tests for validation and bad-input handling (`go test ./...`, no database needed)
- [ ] Integration tests against a real Postgres (testcontainers or Docker Compose)
- [x] CI on every push: gofmt, go vet, tests with the race detector, build
- [x] Multi-stage Dockerfile (non-root, healthcheck) + Docker Compose with Postgres
- [ ] Authentication (JWT or AWS Cognito, which the Swagger description mentions but isn't built yet)

## Author

Saurabh Tidgam · [GitHub](https://github.com/SaurabhT91) · [LinkedIn](https://www.linkedin.com/in/saurabh-tidgam-916120291/)
