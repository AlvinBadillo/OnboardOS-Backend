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

Start containers using:

```
docker compose up
```

If you want to run all tests:

```
docker compose exec api go test ./... -count=1 -v
```

If you want a more visual test output (emoji + summary) without changing test logic:

```
docker compose exec api ./scripts/test-pretty.sh ./... -count=1
```

If you want one organized entrypoint for unit, integration, and performance runs:

```
docker compose exec api ./scripts/test-suite.sh unit
docker compose exec api ./scripts/test-suite.sh perf
```

Host-side commands for Docker-backed integration checks:

```
./scripts/test-suite.sh integration
./scripts/test-suite.sh perf-integration
```

Integration tests should be run from your host shell because Testcontainers needs access to the host Docker daemon:

```
./scripts/test-suite.sh integration
./scripts/test-integration.sh
```

./... runs all tests in every package
-v shows verbose output and
-count=1 disables caching

If you want to run tests for a specific package:

```
docker compose exec api go test <package path> -v
```

If you want to run a single test:

```
docker compose exec api go test -run <Test Function Name> <Path to package where test is located> -v
```
To run tests with race condition detection:

```
docker compose exec api go test -race ./...
```
Used for detecting concurrency issues

Integration tests (real Postgres container via Testcontainers):

```
docker compose exec api go test -tags=integration ./internal/data_access -count=1 -v
```

Visual output for integration tests:

```
./scripts/test-integration.sh
```

Performance benchmarks for API response paths:

```
docker compose exec api ./scripts/perf-test.sh
```

This runs focused Go benchmarks for core HTTP handlers and prints response-time, memory, and allocation summaries in a compact terminal format.
It also writes an HTML report to `tmp/test-reports/perf-latest.html` by default.
The shared dashboard is refreshed at `tmp/test-reports/index.html`.

Tune benchmark duration and repetitions when you need a steadier sample:

```
docker compose exec -e PERF_COUNT=5 -e PERF_BENCHTIME=2s api ./scripts/perf-test.sh
```

Custom HTML output path:

```
docker compose exec api ./scripts/perf-test.sh --report-html tmp/test-reports/perf-custom.html
```

Performance benchmarks for DB-backed integration workflows:

```
./scripts/perf-integration.sh
```

This runs real Postgres-backed store benchmarks through Testcontainers and writes its report to `tmp/test-reports/perf-integration-latest.html`.
It measures heavier workflows like onboarding instance creation, step completion, phase completion, blocker creation and resolution, and owner assignment.

Tune the number of samples when you want a denser cluster chart:

```
PERF_INTEGRATION_COUNT=3 PERF_INTEGRATION_BENCHTIME=2x ./scripts/perf-integration.sh
```

This runs DB-backed tests that create an isolated Postgres container and apply `dev/db/initial_schema.sql`.

To generate an HTML report from a test run:

```
./scripts/test-pretty.sh --report-html tmp/test-reports/unit-latest.html ./... -count=1
./scripts/test-integration.sh
```

The integration runner writes its report to `tmp/test-reports/integration-latest.html` by default.
Open the HTML file in your browser and use Print to save it as a PDF if you want a PDF artifact.
The shared dashboard lives at `tmp/test-reports/index.html`.

Keep test DB alive for inspection (DataGrip):

```
docker compose exec -e KEEP_TEST_DB=1 api go test -tags=integration ./internal/data_access -count=1 -v
```

When `KEEP_TEST_DB=1` is set, the test logs print host/port/db/user/password and do not terminate the test Postgres container.
The integration test runner also disables the Testcontainers reaper in this mode so the container remains available after test exit.

---

### Running Integration Tests from the Host Machine

If the integration tests fail when running inside the `api` container (for example with Docker or Testcontainers errors), run them directly from your local machine instead.

This allows Testcontainers to communicate with the Docker daemon running on your host.

```
./scripts/test-integration.sh
```


Keep test DB alive for inspection (DataGrip):

```
KEEP_TEST_DB=1 go test -tags=integration ./internal/data_access -count=1 -v
```


Note: Running tests from the host requires **Go to be installed locally** and **Docker to be running**.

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
