# Recipe API

A simple cooking recipe API where users can search and filter recipes by
keyword, cuisine and ingredients, and view full recipe details (photo,
ingredients list, step-by-step instructions). Admins manage recipes through
JWT-protected CRUD endpoints.

**Stack:** Go · MySQL 8 · Clean Architecture

## Architecture

Dependencies point inward; the domain layer has no dependencies.

```
cmd/api                 entry point: config → db → migrate → wire → serve
internal/
  domain/               entities + repository interfaces + domain errors
  usecase/              business logic (search, validation, login)
  repository/mysql/     MySQL implementations (sqlx, transactions)
  delivery/http/        chi router, handlers, DTOs, JWT middleware
  auth/                 JWT token manager (HS256)
  config/               env-based configuration
migrations/             embedded SQL migrations (auto-run on startup)
```

## Getting started (local)

Requirements: Go 1.23+, Docker with Compose.

```bash
cp .env.example .env        # adjust JWT_SECRET / ADMIN_PASSWORD as needed
make up                     # start MySQL 8 in Docker and wait until healthy
make run                    # run the API on :8080 (migrates automatically)
make seed                   # load sample recipes (run once, idempotent)
```

Run tests:

```bash
make test
```

## API

Base URL: `http://localhost:8080`

### Public

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/recipes` | Search & filter recipes |
| GET | `/api/v1/recipes/{id}` | Recipe detail (ingredients + steps + photo) |
| GET | `/api/v1/cuisines` | Distinct cuisines (for filter UI) |
| GET | `/api/v1/ingredients` | Ingredient names, optional `?q=` substring filter |

Search parameters for `GET /api/v1/recipes` (all optional, combined with AND):

| Param | Meaning |
|-------|---------|
| `q` | Substring match on title/description |
| `cuisine` | Exact cuisine match (case-insensitive) |
| `ingredient` | Comma-separated names; matches recipes containing **any** of them |
| `page` | Page number, default 1 |
| `limit` | Page size, default 20, max 100 |

```bash
curl 'localhost:8080/api/v1/recipes?q=chicken&cuisine=Thai'
curl 'localhost:8080/api/v1/recipes?ingredient=tomato,basil&page=1&limit=10'
```

List responses include pagination metadata:

```json
{ "data": [ ... ], "meta": { "page": 1, "limit": 20, "total": 4 } }
```

### Auth

`POST /api/v1/admin/login` with `{"username": "...", "password": "..."}`
returns a JWT:

```json
{ "access_token": "...", "token_type": "Bearer", "expires_in": 3600 }
```

The initial admin account is bootstrapped on first startup from
`ADMIN_USERNAME` / `ADMIN_PASSWORD` in the environment.

### Admin (requires `Authorization: Bearer <token>`)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/admin/recipes` | Create recipe (with ingredients + steps, atomic) |
| PUT | `/api/v1/admin/recipes/{id}` | Replace recipe, ingredients and steps |
| DELETE | `/api/v1/admin/recipes/{id}` | Delete recipe (cascades) |

Create/update body:

```json
{
  "title": "Pad Thai",
  "description": "Stir-fried rice noodles",
  "cuisine": "Thai",
  "photo_url": "https://example.com/pad-thai.jpg",
  "ingredients": [
    { "name": "rice noodles", "quantity": "250g" },
    { "name": "shrimp", "quantity": "200g" }
  ],
  "steps": [
    "Soak the noodles.",
    "Stir-fry everything and serve."
  ]
}
```

Example session:

```bash
TOKEN=$(curl -s -X POST localhost:8080/api/v1/admin/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin_secret"}' | jq -r .access_token)

curl -X POST localhost:8080/api/v1/admin/recipes \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d @recipe.json
```

Errors use a consistent shape and status mapping
(`400 validation_error`, `401 unauthorized`, `404 not_found`):

```json
{ "error": { "code": "not_found", "message": "not found" } }
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP listen port |
| `DB_HOST` / `DB_PORT` | `127.0.0.1` / `3306` | MySQL address |
| `DB_USER` / `DB_PASSWORD` | `recipe` / `recipe_secret` | MySQL credentials |
| `DB_NAME` | `recipe_db` | Database name |
| `DB_TLS` | `false` | Driver TLS mode: `false` / `true` / `skip-verify` / `custom` |
| `DB_TLS_CA_PEM` | — | Managed-DB CA cert (PEM); when set, TLS mode becomes `custom` |
| `JWT_SECRET` | — (required) | HS256 signing secret |
| `JWT_TTL_MINUTES` | `60` | Token lifetime |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `admin` / — | Bootstrap admin account |

## Deployment (free tier)

The app is a single static binary with embedded migrations and env-based
config, packaged by the multi-stage [`Dockerfile`](Dockerfile). Recommended
free setup: **Render** (Docker web service) + **Aiven** (managed MySQL).
The React frontend is deployed separately on Cloudflare Pages — see
[`../frontend/README.md`](../frontend/README.md).

1. **Aiven** — create a free MySQL service; note host/port/user/password/database
   and download the CA certificate.
2. **Render** — New Web Service from this repo, **Root Directory** `backend`,
   runtime **Docker**, health check path `/health`. Set env vars:
   - `DB_HOST` `DB_PORT` `DB_USER` `DB_PASSWORD` `DB_NAME` (from Aiven)
   - `DB_TLS=custom` and `DB_TLS_CA_PEM=<Aiven CA PEM>` (or `DB_TLS=skip-verify`)
   - `JWT_SECRET` (long random), `JWT_TTL_MINUTES`, `ADMIN_USERNAME`, `ADMIN_PASSWORD`
   - `PORT` is injected by Render automatically.

   Migrations run automatically on startup, creating tables and bootstrapping
   the admin account.
3. **Seed** (once) — load `scripts/seed.sql` against Aiven, e.g.:
   ```bash
   mysql --host <aiven-host> --port <port> --user <user> -p \
     --ssl-ca aiven-ca.pem <database> < scripts/seed.sql
   ```

Verify: `curl https://<app>.onrender.com/health` and
`curl 'https://<app>.onrender.com/api/v1/recipes?q=chicken'`.

> Note: Render's free web services sleep after ~15 min idle; the first request
> then takes ~1 min to wake. Cloudflare Workers/Pages cannot host this Go+MySQL
> service directly (no TCP/MySQL on Workers); Cloudflare Containers would work
> but needs the paid Workers plan.
