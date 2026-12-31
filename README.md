# MasterCap

**Equity & Governance Platform for Tanzania**

MasterCap is a "Carta for Tanzania" — a hybrid SaaS + Internal Admin platform for equity management, corporate governance visualization, and statutory compliance. It serves Tanzanian companies of all sizes via a "Software-with-a-Service" (SwaS) model.

## Quick Start (Docker on your machine)

Run the full stack on your laptop or desktop with **Docker Desktop** (or Docker Engine + Compose plugin). Open the project folder in a terminal — these commands run on **your machine**, not inside a remote cloud VM.

### 1. Prerequisites

| Requirement | Notes |
|-------------|--------|
| [Docker Desktop](https://docs.docker.com/get-docker/) | Windows, macOS, or Linux; start Docker so the engine is running |
| Git | Clone this repository |
| Ports free | **3000**, **8080** (dev) or **80** (prod), **5432**, **6379**, **9000–9001**, **8108** |

Check Docker:

```bash
docker compose version
docker info
```

### 2. Configure environment

```bash
cp .env.example .env
```

The example file includes **safe local defaults**. Before any shared or production deployment, change at least:

- `DB_PASSWORD`
- `JWT_SECRET`
- `ENCRYPTION_KEY` (64 hex characters)
- `MINIO_ROOT_PASSWORD`
- `TYPESENSE_API_KEY`

### 3. Development (recommended): hot reload

API and Next.js reload when you edit code. **Use only** `docker-compose.dev.yml` (do not merge with `docker-compose.yml`).

```bash
# Option A — helper script
./scripts/docker-dev-up.sh

# Option B — direct compose
docker compose -f docker-compose.dev.yml up --build
```

Stop with `Ctrl+C`, or run detached with `-d`:

```bash
docker compose -f docker-compose.dev.yml up --build -d
```

| Service | URL |
|---------|-----|
| Web app | http://localhost:3000 |
| API health | http://localhost:8080/api/v1/health |
| MinIO console | http://localhost:9001 (login: `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` from `.env`) |
| Typesense | http://localhost:8108 |

Ensure `.env` has:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

The browser calls the API on port **8080**; inside the compose network, services use hostnames `db`, `cache`, `api`, `storage`, and `search`.

### 4. Production-style stack (nginx)

Built images behind nginx on port 80:

```bash
./scripts/docker-prod-up.sh
# or: docker compose up --build
```

Set in `.env` before building the frontend:

```env
NEXT_PUBLIC_API_URL=http://localhost
```

The Next.js image bakes this URL at build time. The app and API are served through nginx:

| Service | URL |
|---------|-----|
| Web + API (proxied) | http://localhost |
| API (direct) | http://localhost:8080/api/v1/health |

### 5. First login

1. Open http://localhost:3000/signup and register a company, or  
2. Use the API: `POST http://localhost:8080/api/v1/auth/register` with JSON `email`, `password`, `full_name`, `company_name`.

Then sign in at http://localhost:3000/login.

### 6. Useful commands

```bash
# Logs (development)
docker compose -f docker-compose.dev.yml logs -f api web

# Reset database and volumes (destructive)
docker compose -f docker-compose.dev.yml down -v

# Rebuild after dependency changes
docker compose -f docker-compose.dev.yml build --no-cache api web
```

### 7. Database migrations

**New** Docker volumes run automatically on first start:

1. `backend/migrations/init.sql` (schema + RLS)
2. `backend/migrations/003_performance_indexes.sql` (indexes)

If you already had a Postgres volume from an older clone, either remove the volume (`down -v`) or apply manually:

```bash
docker compose -f docker-compose.dev.yml exec db \
  psql -U mastercap -d mastercap -f /docker-entrypoint-initdb.d/02-performance.sql
```

On a non-Docker Postgres:

```bash
psql "$DATABASE_URL" -f backend/migrations/003_performance_indexes.sql
```

### 8. Troubleshooting

| Symptom | What to try |
|---------|-------------|
| `connection refused` on :3000 or :8080 | Wait until `api` and `web` are healthy: `docker compose -f docker-compose.dev.yml ps` |
| API exits on startup | Missing `ENCRYPTION_KEY` or `JWT_SECRET` in `.env` |
| Login 500 after DB upgrade | Recreate DB volume or run migration `003_performance_indexes.sql` |
| Port already in use | Stop local Postgres/Redis on 5432/6379 or change port mappings in compose |
| Frontend cannot reach API | Match `NEXT_PUBLIC_API_URL` to how you access the API (see sections 3 and 4) |
| `Bind for 0.0.0.0:5432 failed` | Another Postgres is using 5432 — stop it or remove the `5432:5432` mapping in dev compose |

### Manual setup (without Docker)

If you prefer native Postgres and Redis instead of containers, see below.

### Manual Setup (without Docker)

**Backend:**
```bash
cd backend
go mod tidy
# Set environment variables (see .env.example)
go run main.go
```

**Worker:**
```bash
cd backend
go run worker/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

## Architecture

**Modular Monolith** — single Go application with strictly separated internal packages. Each module has its own handler, service, and repository layers. Modules communicate via internal function calls, not HTTP.

### Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.23+, Fiber v2, pgx/v5, sqlc |
| Auth | JWT + Casbin RBAC |
| Jobs | Asynq (Redis-backed) |
| Frontend | Next.js 15, TypeScript, shadcn/ui, Tailwind v4 |
| Visualizations | D3.js, React Flow, Recharts |
| Database | PostgreSQL 16 with Row-Level Security |
| Cache | Redis 7 |
| File Storage | MinIO (S3-compatible) |
| Search | Typesense |

### Key Security Features

- **Row-Level Security (RLS):** Every query runs within a tenant-scoped transaction
- **PII Encryption:** AES-256-GCM encryption for all personally identifiable information
- **Immutable Audit Log:** Append-only audit trail for every data change
- **Immutable Share Ledger:** Share transactions are never modified — corrections create new entries
- **JWT with Token Rotation:** 15-minute access tokens, 7-day refresh tokens with rotation on refresh
- **MFA Support:** TOTP-based two-factor authentication

## Project Structure

```
mastercap/
├── backend/                    # Go modular monolith
│   ├── main.go                 # HTTP server
│   ├── worker/main.go          # Background job worker
│   ├── config/                 # Environment configuration
│   ├── migrations/             # PostgreSQL schema
│   └── internal/
│       ├── middleware/          # Auth, RLS tenant, RBAC, rate limiting
│       ├── crypto/             # AES-256-GCM encryption
│       ├── platform/           # Shared helpers (DB, audit, validation, response)
│       ├── modules/            # Business modules
│       │   ├── auth/           # Login, JWT, MFA, token refresh
│       │   ├── equity/         # Cap table, shares, ESOP
│       │   ├── governance/     # Directors, committees, resolutions
│       │   ├── vault/          # Document storage, OCR
│       │   ├── compliance/     # BRELA, GePG, TRA, stamp duty
│       │   ├── notifications/  # WhatsApp, email
│       │   └── admin/          # Internal back-office
│       └── jobs/               # Asynq job handlers
├── frontend/                   # Next.js 15
│   ├── messages/               # i18n (English + Swahili)
│   └── src/
│       ├── app/                # Pages (auth, dashboard, admin)
│       ├── components/         # UI, charts, vault
│       ├── hooks/              # Custom React hooks
│       ├── lib/                # API client, auth, utilities
│       └── types/              # TypeScript type definitions
├── nginx/                      # Reverse proxy config
├── docker-compose.yml          # Production stack
└── docker-compose.dev.yml      # Development with hot reload
```

## API

All API endpoints are prefixed with `/api/v1`. Responses follow a standard envelope:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "pagination": { "page": 1, "per_page": 20, "total": 150 }
}
```

### Route Groups

| Group | Auth | Description |
|-------|------|-------------|
| `/api/v1/auth/*` | Public | Login, refresh, MFA |
| `/api/v1/org/:orgId/*` | JWT | Org-scoped operations |
| `/api/v1/admin/*` | JWT + Internal | Admin back-office |
| `/api/v1/webhooks/*` | Token | WhatsApp webhooks |

## Localization

All user-facing strings support English and Swahili via `next-intl`. Translation files are in `frontend/messages/`.

## License

Proprietary. All rights reserved.
