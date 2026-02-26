# Development PostgreSQL (Docker)

This repository provides a Docker-based PostgreSQL setup for local backend development. The database runs inside a container and persists data using a named Docker volume, allowing data to survive container restarts.

---

## Overview

- PostgreSQL runs in a Docker container
- Data is stored in a named Docker volume
- Suitable for local development environments
- Supports both Docker Compose and direct docker run usage

---

## Run with Docker Compose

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

Because of this, data persists even if the container is restarted.

---

## Inspect Logs

To view database logs:
```
docker logs -f onboarding-db
```
---

## Reset Database (Delete All Data)

Docker Compose:
```
docker compose down -v
```
docker run setup:
```
docker rm -f onboarding-db
docker volume rm onboarding_db_data
```