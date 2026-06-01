# Go Backend API

A production-minded REST API built with Go and Gin, featuring JWT authentication, Redis-backed session and token controls, role-based authorization, PostgreSQL persistence, and asynchronous event processing through an outbox + worker pattern.

## Project Description

`go_backend_api` is a backend service for user authentication and project management. It provides secure auth flows (register, login, token refresh, logout), protected CRUD endpoints for user-owned projects, admin-only user management endpoints, and background processing via Redis queues and an outbox relay for eventual event delivery.

## Features

- JWT-based authentication with access and refresh tokens
- Refresh token session storage and validation in Redis
- Access token revocation through Redis token blacklist
- Role-based authorization (`user`, `moderator`, `admin`)
- Protected project CRUD with per-user ownership checks
- Admin-only user listing and lookup endpoints
- Outbox pattern for reliable event publishing
- In-memory event bus with async handlers
- Redis job queue with retries and dead-letter queue support
- Graceful HTTP server shutdown with timeout controls

## Tech Stack

- **Language:** Go `1.26.1`
- **HTTP Framework:** Gin
- **Database:** PostgreSQL (via `pgx` stdlib + `database/sql`)
- **Cache/Session/Queue:** Redis
- **Auth:** `golang-jwt/jwt/v5`, `bcrypt`
- **Logging:** Logrus + standard logger

## Project Structure

```text
.
├── cmd/api/main.go                # app bootstrap and dependency wiring
├── internals/auth                 # JWT claims and role constants
├── internals/config               # env-based config loader
├── internals/database             # PostgreSQL and Redis connection setup
├── internals/events               # event bus + event handlers
├── internals/handlers             # HTTP handlers
├── internals/middleware           # auth, RBAC, logging, request-id middleware
├── internals/models               # request/response/domain models
├── internals/outbox               # outbox relay worker
├── internals/queues               # Redis queue + worker + retry logic
├── internals/repositories         # PostgreSQL/Redis repository implementations
├── internals/routes               # route registration
└── internals/services             # business logic
```

## Prerequisites

- Go `1.26+`
- PostgreSQL (running and reachable)
- Redis (running and reachable)

## Environment Variables

Copy `.env.sample` to `.env` and fill in the values.

```bash
cp .env.sample .env
```

| Variable | Required | Description | Example |
|---|---|---|---|
| `APP_ENV` | yes | Runtime environment (`development` or `production`) | `development` |
| `PORT` | yes | HTTP server port | `8000` |
| `DATABASE_URL` | yes | PostgreSQL DSN used by `sql.Open("pgx", ...)` | `postgres://user:pass@localhost:5432/appdb?sslmode=disable` |
| `DB_HOST` | optional | Reserved for explicit DB config (currently not used directly) | `localhost` |
| `DB_PORT` | optional | Reserved for explicit DB config (currently not used directly) | `5432` |
| `DB_USER` | optional | Reserved for explicit DB config (currently not used directly) | `postgres` |
| `DB_PASSWORD` | optional | Reserved for explicit DB config (currently not used directly) | `postgres` |
| `DB_NAME` | optional | Reserved for explicit DB config (currently not used directly) | `appdb` |
| `JWT_SECRET` | yes | Secret used to sign and validate JWT tokens | `super-secret-value` |
| `REDIS_ADDR` | yes | Redis address | `localhost:6379` |
| `REDIS_USER` | optional | Redis ACL username | `` |
| `REDIS_PASSWORD` | optional | Redis password | `` |
| `REDIS_DB` | yes | Redis logical DB index | `9` |
| `REDIS_URL` | optional | Reserved for URL-based Redis setup (currently not used directly) | `redis://localhost:6379` |

## Database Notes

The code expects at least the following tables:

- `users`
- `projects`
- `outbox_events`

No SQL migration files are currently included in the repository, so ensure schema creation is handled externally (manual SQL or your migration tool of choice).

### Expected Table Behavior

- `users`: stores credentials and role (`email`, hashed `password`, `role`, timestamps).
- `projects`: user-owned records with soft-delete support (`deleted_at`).
- `outbox_events`: stores pending integration/domain events with `processed_at` tracking.

## Run Locally

1. Install dependencies:

```bash
go mod tidy
```

2. Configure environment:

```bash
cp .env.sample .env
# edit .env
```

3. Start the API:

```bash
go run cmd/api/main.go
```

The server starts on `http://localhost:${PORT}`.

## API Overview

Base prefix: `/api/v1`

### Health

- `GET /health` - returns `{ "status": "ok" }`

### Authentication

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout` (protected)

### Projects (Protected)

- `GET /api/v1/projects`
- `GET /api/v1/projects/:id`
- `POST /api/v1/projects`
- `PATCH /api/v1/projects/:id`
- `DELETE /api/v1/projects/:id`

### Admin (Protected + Role = `admin`)

- `GET /api/v1/admin/users`
- `GET /api/v1/admin/users/:id`

## Request and Auth Behavior

- Protected routes accept access tokens from:
  - `Authorization: Bearer <token>` header, or
  - `access_token` cookie
- Login and refresh responses also set:
  - `access_token` cookie (HTTP only)
  - `refresh_token` cookie (HTTP only)
- Logout:
  - blacklists the access token JTI in Redis
  - deletes stored refresh-token session in Redis
  - clears auth cookies

## Example Requests

### Register

```bash
curl -X POST http://localhost:8000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "alice@example.com",
    "password": "secret123",
    "role": "user"
  }'
```

### Login

```bash
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "alice@example.com",
    "password": "secret123"
  }'
```

### Create Project (Bearer token)

```bash
curl -X POST http://localhost:8000/api/v1/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{
    "name": "Portfolio API",
    "description": "Backend service for personal portfolio",
    "tech_stack": ["Go", "Gin", "PostgreSQL", "Redis"]
  }'
```

## Async Processing Architecture

This service uses two background patterns:

1. **Outbox Relay**
   - User creation writes to both `users` and `outbox_events` in one DB transaction.
   - A periodic relay worker reads unprocessed outbox events and publishes them to the in-memory event bus.
   - Processed events are marked with `processed_at`.

2. **Redis Job Queue**
   - Worker consumes jobs from Redis list `jobs`.
   - Failed jobs are retried up to `MaxRetries` (`3`).
   - Exhausted jobs are moved to `dead_letter_queue`.

## Security Considerations

- Use strong, unpredictable `JWT_SECRET` in production.
- Set `APP_ENV=production` to enforce secure cookies.
- Restrict CORS and trusted origins at deployment edge or middleware layer.
- Ensure HTTPS termination in production.
- Rotate secrets regularly and monitor Redis/PostgreSQL access.

## Known Gaps / TODO

- No built-in database migration scripts in this repository.
- No automated tests included yet (`go test ./...` currently has no test coverage targets).
- Event handlers currently log behavior; integrate real email/audit/analytics systems as needed.

## Useful Commands

```bash
# Run the service
go run cmd/api/main.go

# Format all Go files
go fmt ./...

# Run tests (if/when tests are added)
go test ./...
```

## License

No license file is currently present in this repository. Add a `LICENSE` file if you intend to open-source or distribute the project.
