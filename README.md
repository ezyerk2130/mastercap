# MasterCap

**Equity & Governance Platform for Tanzania**

MasterCap is a "Carta for Tanzania" — a hybrid SaaS + Internal Admin platform for equity management, corporate governance visualization, and statutory compliance. It serves Tanzanian companies of all sizes via a "Software-with-a-Service" (SwaS) model.

## Quick Start

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- Copy `.env.example` to `.env` and fill in the values

### Run with Docker

```bash
# Production
cp .env.example .env
# Edit .env with your secrets
docker compose up --build

# Development (with hot reload)
docker compose -f docker-compose.yml -f docker-compose.dev.yml up --build
```

The app will be available at:
- **Frontend:** http://localhost:80 (production) or http://localhost:3000 (dev)
- **API:** http://localhost:8080
- **MinIO Console:** http://localhost:9001
- **Typesense:** http://localhost:8108

### Database migrations

Fresh installs load `backend/migrations/init.sql` via Docker. On an existing database, apply incremental scripts in order (for example performance indexes):

```bash
psql "$DATABASE_URL" -f backend/migrations/003_performance_indexes.sql
```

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
