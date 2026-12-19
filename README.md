# Book Worm Backend

HTTP API for **Book Worm**, a reading and listening product where people publish articles, follow writers, track reading progress, and listen to generated audio.

This repository is the Go backend. It currently covers account creation, login, JWT issuance, and PostgreSQL persistence. Article, profile, follow, topic, and progress endpoints are designed in the schema and are not implemented yet.

The database design lives in [`architecture.md`](architecture.md). The SQL that creates it lives in [`migrations/schema.sql`](migrations/schema.sql).

## Current status

| Area | Status |
|---|---|
| PostgreSQL schema | Ready. Apply `migrations/schema.sql` by hand |
| Create account | Implemented |
| Login | Implemented |
| Access and refresh JWTs | Issued on signup and login |
| Auth session storage | Implemented. Refresh tokens are stored as SHA-256 hashes |
| Bearer-token middleware | Implemented for routes outside `/auth/*` |
| Refresh token, logout, forgot password | Routes registered; handlers return `404` |
| Profile, articles, follows, topics, reading progress | Schema only |
| Background worker | Empty `worker/` directory reserved for later work |

## Features

### Implemented

- Create an account with email, password, username, first name, and last name
- Log in with email and password
- Hash passwords with bcrypt
- Issue a short-lived access token and a longer-lived refresh token
- Persist one `auth_sessions` row per successful signup or login
- Reject login for soft-deleted users
- Require a valid access token on non-auth routes
- Recover from panics and return `500`

### Planned from the schema

- Articles with drafts, publishing, cover images, and generated audio
- Per-word audio timings for synchronized highlighting
- Reading and listening progress, including a continue-reading card
- Topic tags for articles and user interests
- Follows between users
- Premium accounts
- Soft-deleted users, with their articles hidden from readers

## Tech stack

| Piece | Choice |
|---|---|
| Language | Go 1.27.4 |
| HTTP router | [gorilla/mux](https://github.com/gorilla/mux) |
| Database | PostgreSQL 18+ (`uuidv7()`) |
| Driver | [jackc/pgx](https://github.com/jackc/pgx) via `database/sql` |
| Auth | [golang-jwt/jwt](https://github.com/golang-jwt/jwt) HS256 |
| Passwords | bcrypt (`golang.org/x/crypto`) |
| Request validation | [go-playground/validator](https://github.com/go-playground/validator) |

## Architecture

Requests move through four layers:

```text
HTTP request
    -> middleware (panic recovery, JWT auth)
    -> routes
    -> controllers (decode, validate, status codes)
    -> services (tokens, hashing, transactions)
    -> stores (SQL)
    -> PostgreSQL
```

| Path | Role |
|---|---|
| `main.go` | Opens the database, pings it, and starts the HTTP server |
| `api/routes/` | URL registration and handler wiring |
| `api/controller/` | Request decoding, validation, and HTTP responses |
| `api/middleware/` | Auth, current-user lookup, and panic recovery |
| `services/` | Login, signup, JWT create/verify, refresh-token hashing |
| `stores/` | SQL for users and auth sessions |
| `domains/` | Request, response, and persistence types |
| `migrations/schema.sql` | Full database schema |
| `architecture.md` | Tables, relationships, and design decisions |

`main.go` reads configuration from process environment variables. It does not load `.env` itself. `make run` loads `.env` through the Makefile.

## Prerequisites

- Go 1.27.4 or newer
- PostgreSQL 18 or newer
- `psql` or another client that can run `migrations/schema.sql`
- `make` (optional; you can export env vars and run `go run .` instead)

## Getting started

### 1. Clone and install

```bash
git clone git@github.com:thedevsaxist/book-worm-backend.git
cd book-worm-backend
go mod download
```

### 2. Create the database

```bash
createdb book_worm
psql -d book_worm -f migrations/schema.sql
```

The schema uses `uuidv7()`, which requires PostgreSQL 18+.

### 3. Configure environment

Copy the example file and fill in real values:

```bash
cp .env.example .env
```

| Variable | Required | Example | Notes |
|---|---|---|---|
| `DATABASE_URL` | Yes | `postgres://USER@localhost:5432/book_worm?sslmode=disable` | Passed to `pgx` through `database/sql` |
| `PORT` | Yes | `:8080` | Must include the leading colon. `main.go` passes this string to `http.ListenAndServe` |
| `JWT_SECRET` | Yes | a long random string | Used to sign and verify HS256 tokens. Signup and login fail if this is empty |

`.env` is gitignored. Do not commit secrets.

### 4. Run the server

```bash
make run
```

That target includes `.env`, exports every variable, and runs `go run .`.

If you prefer not to use Make:

```bash
set -a
source .env
set +a
go run .
```

On success the process logs:

```text
Database connection successful
Server running at http://localhost:8080/
```

The server exits immediately if the database ping fails, `PORT` is empty, or the process cannot bind the port.

## Project layout

```text
.
├── api/
│   ├── controller/          # Login and create-account HTTP handlers
│   ├── middleware/          # JWT auth, current user, panic recovery
│   └── routes/              # Router setup and auth route table
├── domains/                 # User, login, signup, and session types
├── migrations/
│   └── schema.sql           # PostgreSQL schema
├── services/                # Auth, JWT, and profile helpers
├── stores/                  # Auth and profile SQL
├── worker/                  # Reserved for background jobs
├── architecture.md          # Schema and data-model notes
├── Makefile                 # make run
├── .env.example             # Required environment variables
└── main.go                  # Process entry point
```

## Authentication

Signup and login both return the same session payload and log the user in.

1. The password is checked or stored with bcrypt.
2. A refresh JWT is created with a 24-hour lifetime (`1440` minutes).
3. The refresh token is hashed with SHA-256. Only the hash is written to `auth_sessions.hash_refresh_token`.
4. An access JWT is created with a 15-minute lifetime.
5. The raw access token, raw refresh token, session id, user, and session expiry are returned to the client.

Both tokens are HS256 JWTs with these claims:

| Claim | Meaning |
|---|---|
| `id` | User UUID |
| `username` | Username at issue time |
| `token_type` | `access` or `refresh` |
| `exp` | Expiry |
| `iat` | Issued-at |

Protected routes expect:

```http
Authorization: Bearer <access_token>
```

The middleware rejects a missing header, a non-Bearer scheme, an invalid signature, an expired token, or a token whose `token_type` is not `access`. On success it stores the claims on the request context. Handlers can read them with `middleware.CurrentUser`.

These paths skip JWT checks:

- `POST /auth/login`
- `POST /auth/create-account`
- `POST /auth/refresh-token`
- `POST /auth/log-out`
- `POST /auth/forgot-password`

Every other path currently requires a valid access token, including unknown URLs.

Each successful login or signup inserts a new `auth_sessions` row. That is the intended per-device session model. Refresh, logout, and session revocation are not implemented yet.

## API

Base URL for local development: `http://localhost:8080`

Send JSON request bodies with `Content-Type: application/json`. The router uses strict slash matching.

Successful auth responses are JSON. Most error responses are plain text from `http.Error`. The unimplemented auth routes return JSON.

### `POST /auth/create-account`

Creates a user, opens a session, and returns tokens.

Request body:

```json
{
  "email": "ada@example.com",
  "password": "correcthorse",
  "username": "ada123",
  "first_name": "Ada",
  "last_name": "Lovelace"
}
```

Validation:

| Field | Rules |
|---|---|
| `email` | Required, email format, max 254 characters |
| `password` | Required, 8 to 72 characters |
| `username` | Required, 4 to 20 alphanumeric characters |
| `first_name` | Required, max 100 characters |
| `last_name` | Required, max 100 characters |

Success: `201 Created`

```json
{
  "session_id": "0193f0c2-7c3a-7b2e-9d11-6f0a1c2d3e4f",
  "user": {
    "id": "0193f0c2-7c3a-7b2e-9d11-6f0a1c2d3e40",
    "first_name": "Ada",
    "last_name": "Lovelace",
    "username": "ada123",
    "email": "ada@example.com",
    "is_premium": false,
    "profile_picture_url": "",
    "created_at": "2026-12-19T03:00:00Z",
    "updated_at": "2026-12-19T03:00:00Z"
  },
  "access_token": "<jwt>",
  "refresh_token": "<jwt>",
  "expires_at": "2026-12-20T03:00:00Z"
}
```

`expires_at` is the refresh session expiry, not the access-token expiry.

| Status | Body | When |
|---|---|---|
| `400` | `Invalid Signup request` | Body is not valid JSON |
| `400` | `Invaid create account request` | Body is empty or fails validation |
| `409` | `An account with that email already exists` | Email unique constraint |
| `409` | `An account with that username already exists` | Username unique constraint |
| `500` | `Internal Server Error` | Unexpected failure |

Example:

```bash
curl -sS -X POST http://localhost:8080/auth/create-account \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "ada@example.com",
    "password": "correcthorse",
    "username": "ada123",
    "first_name": "Ada",
    "last_name": "Lovelace"
  }'
```

### `POST /auth/login`

Authenticates an active user by email and password, opens a new session, and returns tokens.

Request body:

```json
{
  "email": "ada@example.com",
  "password": "correcthorse"
}
```

Validation:

| Field | Rules |
|---|---|
| `email` | Required, email format, max 254 characters |
| `password` | Required, 8 to 72 characters |

Success: `200 OK` with the same JSON shape as create-account.

Login looks up `users.email` where `deleted_at IS NULL`. Soft-deleted accounts cannot sign in.

| Status | Body | When |
|---|---|---|
| `400` | `Invalid login credentials` | Body is not valid JSON or fails validation |
| `401` | `Invalid credentials` | Unknown email, deleted user, or wrong password |
| `500` | `Internal Server Error` | Unexpected failure |

Example:

```bash
curl -sS -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "ada@example.com",
    "password": "correcthorse"
  }'
```

### Unimplemented auth routes

These routes are registered and currently return `404`:

- `POST /auth/refresh-token`
- `POST /auth/log-out`
- `POST /auth/forgot-password`

```json
{
  "error": "Sorry! We couldn't find what you were looking for"
}
```

### Protected requests

Any path outside the auth exemption list needs a valid access token:

```bash
curl -sS http://localhost:8080/profile \
  -H "Authorization: Bearer <access_token>"
```

| Status | Body | When |
|---|---|---|
| `401` | `Invalid auth token` | Missing, malformed, expired, or non-access token |
| `404` | mux default | Token is valid, but no handler is registered for the path |

There are no profile or article handlers yet. A valid token on an unknown path still reaches the router and returns `404`.

## Data model

PostgreSQL is the source of truth. Full column notes are in [`architecture.md`](architecture.md).

| Table | Purpose |
|---|---|
| `users` | Accounts. Soft-deleted with `deleted_at` |
| `auth_sessions` | One row per login or signup. Stores a hashed refresh token |
| `articles` | Drafts and published writing, including audio fields |
| `reading_progress` | Per-reader, per-article progress from `0` to `1` |
| `topics` | Tag names, unique ignoring case |
| `user_topics` | Reader interests |
| `article_topics` | Article tags |
| `follows` | Directed follow edges. A user cannot follow themselves |

Design choices that affect API work:

- Users are soft-deleted. Related session rows are meant to be revoked in the same transaction as the delete.
- A writer is any user with at least one article. There is no role column.
- Mutual follows are two rows in `follows`.
- `articles.published_at IS NULL` means the article is a draft.
- Refresh tokens are stored hashed so a leaked table cannot be replayed as a login.

User IDs and session IDs are UUID v7 values, serialized as strings in JSON.

## Middleware

`middleware.LoadMiddlewares` wraps the router in this order:

1. `AuthMiddleware` — JWT check, with the auth-route exemptions above
2. `RecoveryMiddleware` — catches panics, logs the stack, returns `500 Internal Server Error`

Recovery is the outer wrapper, so a panic in auth or a handler still becomes a controlled `500`.

## Development notes

- There is no automatic migration runner. Re-apply or evolve `migrations/schema.sql` yourself when the schema changes.
- There is no CORS middleware. Browser clients on another origin will need that added, or a same-origin proxy.
- Controllers currently write mixed error formats: JSON for unimplemented auth routes, plain text for most other failures.
- `services/profile-service.go` is a commented example of reading the current user from context.
- `stores.ProfileRepository.GetUserById` is declared and unused.
- The Makefile `run` target is the supported local start command because the binary does not load `.env` on its own.

## License

No license file is present in this repository.
