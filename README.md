# fiber-first-app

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

## Project structure

```
main.go           # app setup: logging, DB, routes, server on :3000
routes/           # route groups
handlers/user.go  # CRUD handlers
models/user.go    # User struct
db/connection.go  # pgx pool, reads DATABASE_URL
docs/             # generated Swagger spec
```

## Run it locally

```bash
# PostgreSQL with a users table:
# CREATE TABLE users (id SERIAL PRIMARY KEY, name TEXT, email TEXT UNIQUE,
#                     password TEXT, created_at TIMESTAMPTZ, updated_at TIMESTAMPTZ);

export DATABASE_URL="postgres://USER:PASSWORD@localhost:5432/golangcrud?sslmode=disable"
go run .
# API on http://localhost:3000, Swagger UI on http://localhost:3000/swagger/
```

## What I learned / next steps

- [x] Require `DATABASE_URL` instead of falling back to a default connection string
- [ ] Never return password hashes from read endpoints; use a separate response struct
- [ ] Validate input (email format, required fields)
- [ ] Handler tests with `httptest` and a test database
- [ ] Dockerfile + Docker Compose (API + Postgres)
- [ ] Authentication (JWT or AWS Cognito, which the Swagger description mentions but isn't built yet)

## Author

Saurabh Tidgam · [GitHub](https://github.com/SaurabhT91) · [LinkedIn](https://www.linkedin.com/in/saurabh-tidgam-916120291/)
