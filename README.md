# Goa Design REST API Boilerplate

Reusable Go REST API boilerplate built with [Goa Design](https://goa.design): JWT auth, clean architecture, and a swappable database adapter (PostgreSQL by default).

## Features

- **Goa design-first API** with OpenAPI docs
- **Auth**
  - `POST /api/v1/register` — create account + JWT
  - `POST /api/v1/login` — email/password → JWT
  - `GET /api/v1/me` — JWT-protected current user
- **Clean architecture** — domain → ports → services → adapters → transport
- **Configurable DB adapter** — `DB_DRIVER=postgres` today; swap for MySQL/Supabase later
- **bcrypt** password hashing + **HS256 JWT** access tokens

## Project layout

```
design/                 # Goa DSL (source of truth for the API)
gen/                    # Generated code (do not edit)
cmd/server/             # Application entrypoint
internal/
  domain/               # Centralized models, commands & domain errors
  port/                 # Store / repository interfaces
  service/              # Business logic (no model definitions)
  auth/                 # JWT + password helpers
  adapter/              # DB driver factory + postgres impl
  transport/            # Goa Service + JWTAuth adapter
  logging/              # Structured slog setup + request middleware
  config/               # Env-based configuration
migrations/             # SQL schema (also used by docker-compose)
```

## Quick start

### 1. Prerequisites

- Go 1.23+
- Docker (for PostgreSQL)
- Goa CLI (`make deps`)

### 2. Start PostgreSQL

```bash
cp .env.example .env
make docker-up
```

### 3. Run the API

```bash
make run
```

Server listens on `:8080` by default.

### 4. Try the endpoints

```bash
# Register
curl -s -X POST http://localhost:8080/api/v1/register \
  -H 'Content-Type: application/json' \
  -d '{
    "firstName": "Jane",
    "lastName": "Doe",
    "email": "jane.doe@example.com",
    "password": "Str0ngP@ssw0rd"
  }' | jq

# Login
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "jane.doe@example.com",
    "password": "Str0ngP@ssw0rd"
  }' | jq -r .accessToken)

# Me (JWT protected)
curl -s http://localhost:8080/api/v1/me \
  -H "Authorization: Bearer $TOKEN" | jq
```

## Regenerating Goa code

After changing files under `design/`:

```bash
make gen
```

OpenAPI specs are written to `gen/http/openapi3.yaml` (and JSON variants).

## Configuration

| Variable        | Default                                                                 | Description                          |
|-----------------|-------------------------------------------------------------------------|--------------------------------------|
| `HTTP_PORT`     | `8080`                                                                  | HTTP listen port                     |
| `LOG_LEVEL`     | `info`                                                                  | `debug` \| `info` \| `warn` \| `error` |
| `LOG_FORMAT`    | `text`                                                                  | `text` (local) or `json` (prod)      |
| `DB_DRIVER`     | `postgres`                                                              | Store adapter (`postgres`)           |
| `DATABASE_URL`  | `postgres://postgres:postgres@localhost:5432/boilerplate?sslmode=disable` | DB connection string               |
| `DB_MAX_CONNS`  | `10`                                                                    | Max open DB connections              |
| `JWT_SECRET`    | `change-me-in-production`                                               | HS256 signing secret                 |
| `JWT_ISSUER`    | `goa-boilerplate`                                                       | JWT `iss` claim                      |
| `JWT_AUDIENCE`  | `goa-boilerplate`                                                       | JWT `aud` claim                      |
| `JWT_TTL_HOURS` | `24`                                                                    | Access token lifetime                |

## Swapping the database adapter

1. Implement `port.Store` / `port.UserRepository` (see `internal/adapter/postgres`).
2. Register the driver in `internal/adapter/factory.go`.
3. Set `DB_DRIVER` (and a matching `DATABASE_URL`).

Business logic in `internal/service` does not change.

## Goa JWT auth notes

- Security scheme is declared with `JWTSecurity` in `design/design.go`.
- Public endpoints use `NoSecurity()`.
- Protected endpoints use `Security(JWTAuth)` + `Token("token", ...)`.
- Goa generates an `Auther` interface; `JWTAuth` is implemented in `internal/transport/user.go` and runs before `/me`.

## License

MIT
