# Торга API

Go/Gin REST API backed by PostgreSQL. The server applies versioned SQL migrations on startup.

## Local run

Requires Go version declared in `go.mod` and PostgreSQL 17+.

1. Create a database and application role.
2. Copy `.env.example` to `.env`; set database credentials and a random `JWT_SECRET` (at least 32 characters). For a local PostgreSQL without TLS, set `DB_SSLMODE=disable`.
3. From `backend/`, run `go run ./cmd/api`.
4. Check `GET http://localhost:8080/api/v1/health`.

Migrations are in `migrations/`; the `schema_migrations` table records applied versions. Do not edit an already-applied migration: add a new numbered migration instead.

## Docker Compose

From `backend/`, copy `.env.example` to `.env`, set `DB_PASSWORD` and `JWT_SECRET`, then run:

```sh
docker compose up --build -d
docker compose logs -f api
```

PostgreSQL is bound to localhost port 5433 for local administration; it is not publicly exposed. The API listens on port 8080. Put a reverse proxy with HTTPS in front of it before production use. Configure `DB_SSLMODE=verify-full` and a trusted CA when PostgreSQL is remote. The Compose network uses `disable` only for its private container-to-container connection.

## Routes

| Method | Route | Auth |
|---|---|---|
| GET | `/api/v1/health` | no |
| POST | `/api/v1/auth/register` | no |
| POST | `/api/v1/auth/login` | no |
| POST | `/api/v1/auth/refresh` | refresh token in body |
| POST | `/api/v1/auth/logout` | refresh token in body |
| GET / PUT | `/api/v1/profile` | bearer |
| GET | `/api/v1/categories` | no |
| GET | `/api/v1/opportunities` | no |
| GET | `/api/v1/opportunities/:id` | no |
| GET | `/api/v1/recommendations` | bearer |
| GET | `/api/v1/favorites` | bearer |
| POST / DELETE | `/api/v1/favorites/:id` | bearer |

Access JWT lifetime is 15 minutes. Opaque refresh tokens are random, stored only as SHA-256 hashes, rotated on refresh and revoked on logout. Login and registration have a per-process IP rate limit; use a shared gateway/rate limiter if the service is scaled horizontally.

## Synthetic development data

The repository includes clearly marked synthetic records in `testdata/seed.sql`.
They are not real offers and use `example.test` links. Apply them only to a development
database after migrations:

```sh
psql "$DATABASE_URL" -f testdata/seed.sql
```

For the Compose database, from `backend/`:

```sh
docker compose exec -T db psql -U "${DB_USER:-torga_app}" -d "${DB_NAME:-torga}" < testdata/seed.sql
```

## Tests

```sh
go test ./...
go vet ./...
go test -tags=integration ./tests
```

The integration suite requires `TEST_DATABASE_URL` pointing to a disposable PostgreSQL database. It applies migrations and creates/deletes a temporary user. Do not point it at production.

## Current limitations

- This repository snapshot contains the API/backend only; no Flutter client is included.
- Recommendation matching is deterministic and explainable. Unknown recipient, industry, stage, price period or property-use information remains `unknown` and can require manual review; the score is not a probability or a legal eligibility decision.
- The current import adapters are not wired into an automated production schedule. Do not run mass collection until the source terms, permitted reuse, TLS and request limits have been checked as required by `docs/SOURCES.md`.
- Docker Compose provides a deployable container stack, not a provisioned VPS or production HTTPS certificate. Configure the host, firewall, reverse proxy, backups and monitoring separately.
