# Development PostgreSQL (Docker)

This repository provides a Docker-based PostgreSQL setup for local backend development. The database runs inside a container and persists data using a named Docker volume, allowing data to survive container restarts.

---

## Swagger / OpenAPI

Install the Swagger CLI if it is not already available:

```
go install github.com/swaggo/swag/cmd/swag@latest
```

Regenerate the generated Swagger files:

```
make swagger
```

Run the backend locally from the host machine:

```
PORT=8080 DATABASE_URL=postgres://onboarding:onboarding@localhost:5432/onboarding?sslmode=disable AUTH_SECRET=replace-with-a-long-random-secret make run
```

Open the interactive Swagger UI locally:

```
http://localhost:8080/swagger/index.html
```

Protected routes require a JWT from `POST /auth/login`. Browser clients can rely on the HttpOnly session cookie set by login; API clients can send `Authorization: Bearer <token>`.

For local-only debugging, `DEV_AUTH_ENABLED=true` allows `X-User-Id: <uuid>` after the backend verifies that the referenced user exists and is active. Keep this disabled in production.

### Role Identifiers

- Medido-side roles: `medido_admin`, `medido_onboarding_manager`
- Client-side roles: `client_admin`, `client_member`
- Client-side users should be scoped to a client/company with `app_user.client_id` or the existing client relationship model.

---

## Overview

- PostgreSQL runs in a Docker container
- Data is stored in a named Docker volume
- Suitable for local development environments
- Supports both Docker Compose and direct docker run usage
- Designed to support a Go + Gin backend API workflow
- Database persistence is handled automatically through Docker volumes

---

## Build Command

Build backend and supporting containers:
```
docker compose up --build
```
This command builds the backend image and starts required services.

---

## Run Command

Start all services:
```
docker compose up
```
Run in detached mode:
```
docker compose up -d
```
Start with a blank-canvas database that contains only one seeded Medido admin:
```
docker compose -f docker-compose.yml -f docker-compose.blank.yml up
```
This uses a separate `db_blank_data` volume and sets `STARTUP_SEED_MODE=blank` for the API. The login is `seed.admin@local.dev` / `SeedUser123!`.

Stop services:
```
docker compose down
```
Check running containers:
```
docker compose ps
```
---

## Run with Docker Compose (Database Only)

Start only the database service:
```
docker compose up -d db
```
Check container status:
```
docker compose ps
```
---

## Run with docker run (Alternative)

If not using Docker Compose, start the database manually:
```
docker run -d \
  --name onboarding-db \
  -e POSTGRES_DB=onboarding \
  -e POSTGRES_USER=onboarding \
  -e POSTGRES_PASSWORD=onboarding \
  -p 5432:5432 \
  -v onboarding_db_data:/var/lib/postgresql/data \
  postgres:16
```
---

## Required Environment Variables

The backend expects the following environment variables:

PORT  
Defines the API server port. Example: 8080

DATABASE_URL  
PostgreSQL connection string used by the backend to connect to the database.

AUTH_SECRET  
Secret used to sign JWT sessions. Required when `APP_ENV=production`; use a long random value.

APP_ENV  
Runtime environment name. Defaults to `development`. Set `APP_ENV=production` for production deployments.

STARTUP_SEED_MODE  
Controls startup seed data. Defaults to `full`, which keeps the existing local demo seed behavior. Set to `blank` to apply schema/migrations plus only `seed.admin@local.dev` as a `medido_admin`. Set to `demo` for the capstone recording setup: schema/migrations, the fallback admin, `Demo Northstar Clinic`, and the `demo.*@demo.onboardos.example` recording accounts.

For a deployed capstone demo backend, set:

```
STARTUP_SEED_MODE=demo
```

Then redeploy/restart the backend. The demo mode is re-runnable and uses the shared demo password `DemoUser123!` for:

- `demo.admin@demo.onboardos.example`
- `demo.manager@demo.onboardos.example`
- `demo.client.admin@demo.onboardos.example`
- `demo.client.member@demo.onboardos.example`

Optional auth variables:

AUTH_TOKEN_TTL  
JWT lifetime as a Go duration. Defaults to `12h`.

AUTH_COOKIE_NAME  
HttpOnly session cookie name. Defaults to `onboardos_session`.

AUTH_COOKIE_SECURE  
Whether the session cookie requires HTTPS. Defaults to `true` when `APP_ENV=production`, otherwise `false`.

DEV_AUTH_ENABLED  
Set to `true` only for local development/test workflows that intentionally need `X-User-Id` auth bypass support.

## Authentication

This backend uses local email/password login with bcrypt password hashes stored in `app_user.password_hash`. Users without a password hash cannot log in with `/auth/login`.

```
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'
```

Successful login returns a JWT, sets an HttpOnly `SameSite=Lax` session cookie, and exposes the authenticated identity through:

```
curl http://localhost:8080/auth/me \
  -H "Authorization: Bearer <token>"
```

Production security assumptions:
- TLS terminates before the API when cookies are used.
- `AUTH_SECRET` is private, random, and rotated through deployment configuration.
- `DEV_AUTH_ENABLED` is never enabled in production.
- Inactive users (`app_user.is_active=false`) are blocked from login and authenticated requests.

---

## Connection Strings

Backend running on the host machine:
```
postgres://onboarding:onboarding@localhost:5432/onboarding?sslmode=disable
```
Backend running inside Docker Compose:
```
postgres://onboarding:onboarding@db:5432/onboarding?sslmode=disable
```
Note: When running inside Docker, the hostname must be db (the service name), not localhost.

---

## Persistence

Database data is stored in a named Docker volume:

db_data

Because of this, data persists even if the container is restarted or recreated.

---

## Inspect Logs

To view database logs:
```
docker logs -f onboarding-db
```
To view backend logs:
```
docker compose logs -f api
```
---

## Troubleshooting

### Connection reset by peer

This usually means the backend container crashed during startup.

Check backend logs:
```
docker compose logs -f api
```
---

### Database connection fails

Verify the following:
- PostgreSQL container is running
- DATABASE_URL is correctly set
- When inside Docker, the host must be db
- Port 5432 is not already used by another local PostgreSQL instance

---

## Project Structure (Backend)

cmd/api  
Application entrypoint

internal  
Application logic including config, models, and services

Dockerfile.dev  
Development container configuration

docker-compose.yml  
Local development infrastructure orchestration

---

## Running Tests

Start local infra first:

```
docker compose up -d
```

Execution model:
- Unit tests and API-only benchmarks: run in `api` container or host.
- Integration tests and DB-backed integration benchmarks (Testcontainers): run from host shell.
- Why: `scripts/test-integration.sh` and `scripts/perf-integration.sh` explicitly exit when run inside a container.

### Unit tests

Container:

```
docker compose exec api go test ./... -count=1 -v
docker compose exec api ./scripts/test-pretty.sh ./... -count=1
docker compose exec api ./scripts/test-suite.sh unit
```

Host:

```
go test ./... -count=1 -v
./scripts/test-pretty.sh ./... -count=1
./scripts/test-suite.sh unit
```

Useful variants:

```
go test <package-path> -v
go test -run <TestName> <package-path> -v
go test -race ./...
```

### Integration tests (Testcontainers, host only)

```
./scripts/test-integration.sh
./scripts/test-suite.sh integration
go test -tags=integration ./internal/data_access -count=1 -v
```

Keep the test DB alive for inspection:

```bash
KEEP_TEST_DB=1 go test -tags=integration ./internal/data_access -count=1 -v
```

### Performance / benchmark tests

API response benchmarks (no Testcontainers):

Container:

```
docker compose exec api ./scripts/perf-test.sh
docker compose exec -e PERF_COUNT=5 -e PERF_BENCHTIME=2s api ./scripts/perf-test.sh
docker compose exec api ./scripts/perf-test.sh --report-html tmp/test-reports/perf-custom.html
docker compose exec api ./scripts/test-suite.sh perf
```

Host:

```
./scripts/perf-test.sh
PERF_COUNT=5 PERF_BENCHTIME=2s ./scripts/perf-test.sh
./scripts/perf-test.sh --report-html tmp/test-reports/perf-custom.html
./scripts/test-suite.sh perf
```

DB-backed integration performance benchmarks (Testcontainers, host only):

```
./scripts/perf-integration.sh
PERF_INTEGRATION_COUNT=3 PERF_INTEGRATION_BENCHTIME=2x ./scripts/perf-integration.sh
./scripts/test-suite.sh perf-integration
```

### Reports

Generate HTML test report:

```
./scripts/test-pretty.sh --report-html tmp/test-reports/unit-latest.html ./... -count=1
./scripts/test-integration.sh
```

Default outputs:
- Unit report (when set): `tmp/test-reports/unit-latest.html`
- Integration report: `tmp/test-reports/integration-latest.html`
- Perf report: `tmp/test-reports/perf-latest.html`
- Integration perf report: `tmp/test-reports/perf-integration-latest.html`
- Dashboard index: `tmp/test-reports/index.html`

Note: Host-side integration/perf-integration runs require local Go + Docker daemon access.

### Deployed smoke tests

The local unit and integration suites do not run directly against deployed services. For deployed validation, use the read-only remote smoke suite:

```
REMOTE_API_BASE_URL=https://your-deployed-backend.example.com ./scripts/test-deployed-smoke.sh
```

The suite checks:
- `/health` and `/db-check`
- Demo role login and `/auth/me` for `medido_admin`, `medido_onboarding_manager`, `client_admin`, and `client_member`
- Admin read contracts for clients, users, templates, phase templates, step templates, and onboarding instances
- The demo seed client, including scoped access for the assigned manager and client-linked users
- `/api/backend/*` route-prefix parity for deployed frontend proxy compatibility
- Validation and not-found contracts for query parsing and missing resources
- Business-rule checks for duplicate client confirmation, invalid user payloads, and manager role assignment limits
- Negative RBAC checks for missing/invalid tokens and forbidden client/template access

By default, the deployed smoke suite is read-only except for requests that are expected to be rejected before persistence. To add a disposable mutation lifecycle check, opt in explicitly:

```
REMOTE_API_BASE_URL=https://your-deployed-backend.example.com REMOTE_SMOKE_MUTATIONS=1 ./scripts/test-deployed-smoke.sh
```

The opt-in mutation test creates a `remote-smoke-*` `client_member`, verifies list/search and login behavior, then soft-deletes that user during cleanup.

Default demo credentials come from `STARTUP_SEED_MODE=demo`. Override them only when the deployed environment uses different accounts:

```
REMOTE_ADMIN_EMAIL=...
REMOTE_ADMIN_PASSWORD=...
REMOTE_MANAGER_EMAIL=...
REMOTE_MANAGER_PASSWORD=...
REMOTE_CLIENT_ADMIN_EMAIL=...
REMOTE_CLIENT_ADMIN_PASSWORD=...
REMOTE_CLIENT_MEMBER_EMAIL=...
REMOTE_CLIENT_MEMBER_PASSWORD=...
```

Default report output:

```
tmp/test-reports/deployed-smoke-latest.html
```

---

## Quick Start

1. Copy environment file:
```
cp .env.example .env
```
2. Build and start services:
```
docker compose up --build
```
3. Verify API health:
```
curl http://localhost:8080/health
```
4. Generate and open Swagger docs:
```
make swagger
```
Then open `http://localhost:8080/swagger/index.html`
