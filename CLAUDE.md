# MasterCap — Claude Code Project Guide

## What is MasterCap?

A "Carta for Tanzania" — hybrid SaaS + Internal Admin platform for equity management, corporate governance visualization, and statutory compliance. Serves Tanzanian companies (2-person startups to large corporates) via a "Software-with-a-Service" (SwaS) model.

**North star — every feature must justify one of:**
1. Makes a Tanzanian company BRELA/TRA compliant faster
2. Makes a director or shareholder feel confident about their equity
3. Makes the internal team's data entry work faster and more accurate

---

## Architecture

**Modular Monolith in Docker** — single Go binary, strictly separated internal packages. Modules communicate via function calls, NOT HTTP. Future microservice extraction possible without rewriting business logic.

### Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.23+, Fiber v2, pgx/v5 (no ORM), sqlc |
| Auth | JWT (golang-jwt) + Casbin RBAC |
| Background jobs | Asynq (Redis-backed) |
| Frontend | Next.js 15 (App Router, RSC), TypeScript strict, shadcn/ui, Tailwind v4 |
| Visualizations | D3.js v7, React Flow v12, Recharts |
| Forms | React Hook Form + Zod |
| i18n | next-intl (English + Swahili) |
| Database | PostgreSQL 16 with Row-Level Security |
| Cache/Queue | Redis 7 |
| File storage | MinIO (S3-compatible, self-hosted) |
| Search | Typesense (self-hosted) |
| Encryption | AES-256-GCM for PII fields |

---

## Repository Structure

```
mastercap/
├── docker-compose.yml / docker-compose.dev.yml
├── nginx/nginx.conf
├── backend/                    # Go modular monolith
│   ├── main.go                 # HTTP server entrypoint
│   ├── worker/main.go          # Asynq worker entrypoint
│   ├── config/config.go        # Env var loading
│   ├── migrations/init.sql     # Foundation schema
│   ├── internal/
│   │   ├── middleware/         # auth, tenant (RLS), rbac, ratelimit, logger
│   │   ├── crypto/            # AES-256-GCM PII encryption
│   │   ├── platform/          # errors, pagination, response envelope
│   │   ├── db/queries/        # sqlc SQL files
│   │   ├── db/generated/      # sqlc generated Go code
│   │   ├── modules/           # auth, equity, governance, vault, compliance, notifications, admin
│   │   └── jobs/              # Asynq job handlers
│   └── sqlc.yaml
└── frontend/                   # Next.js 15
    ├── messages/en.json, sw.json
    └── src/
        ├── app/(auth)/, (dashboard)/, (admin)/
        ├── components/ui/, charts/, vault/, shared/
        ├── hooks/, lib/, types/
        └── i18n/request.ts
```

---

## Critical Security Rules (NON-NEGOTIABLE)

1. **RLS activation**: Every DB query MUST call `SET LOCAL app.current_org_id = $1` via `SetTenantForConn()` before executing. Use `WithTx()` helper to wrap queries in a transaction with tenant context.
2. **PII encryption**: TIN numbers, NIDA IDs, phone numbers, addresses — always encrypt before insert using `crypto.Encryptor`. Never store plaintext PII.
3. **Admin access**: All `/admin` routes MUST check `user.is_internal == true`. Never rely on `role` field alone.
4. **Audit log is append-only**: NO `UPDATE` or `DELETE` on `audit_log` table. Every state change writes an audit entry.
5. **Share transactions are immutable**: Never update a share transaction — create correcting transactions instead.
6. **JWT tokens**: Access = 15 min, Refresh = 7 days, rotation on refresh.
7. **Rate limiting**: Auth endpoints = 5 req/min/IP.
8. **Cap table is derived**: Always compute from `share_transactions` ledger aggregates. Never store "current shareholding" as a column.
9. **Resolution required**: Every share issuance/transfer MUST reference a `resolution_id`. Enforce at service layer.

---

## Module Pattern

Every module follows handler → service → repository:
- **handler.go** — HTTP handlers, request parsing, validation, response formatting
- **service.go** — Business logic, cross-module coordination, audit logging
- **repository.go** — Database queries via sqlc, tenant context injection

---

## API Conventions

- Base URL: `/api/v1`
- Response envelope: `{ "success": bool, "data": {}, "error": null, "pagination": {} }`
- Org-scoped routes: `/api/v1/org/:orgId/...`
- Admin routes: `/api/v1/admin/...` (is_internal=true only)
- Date format in API: ISO 8601. Display: DD/MM/YYYY.
- Currency: Always show both USD and TZS via `CurrencyDisplay` component.

---

## Build Phases

| Phase | Status | Scope |
|-------|--------|-------|
| 1. Foundation | Done | Scaffolding, docker, schema, middleware, crypto, platform |
| 2. Auth & RBAC | Done | Login, JWT, MFA, Casbin, frontend auth pages |
| 3. Equity Engine | Done | Cap table, shares, transactions, D3 donut |
| 4. Governance | Done | Directors, committees, resolutions, React Flow tree |
| 5. Legal Vault | Done | Document upload, MinIO, OCR, Typesense search |
| 6. Compliance | Done | BRELA, GePG, TRA, stamp duty, Form 14b |
| 7. ESOP | Done | Grants, vesting calculator, timeline chart |
| 8. Notifications | Done | WhatsApp bot, email, exchange rate job |
| 9. Admin Back-Office | Done | Kanban pipeline, side-by-side verifier, config |
| 10. Polish | Done | TLS, README, hot reload, .gitignore, migration updates |

---

## Coding Standards

- **Go**: No `any` types in business logic. Always handle errors explicitly. Use `zerolog` for structured logging. Use `context.Context` propagation. Use `go-playground/validator` for input validation.
- **TypeScript**: `strict: true`, no `any`. All API types in `src/types/api.ts`. Use Zod schemas that mirror backend validation.
- **SQL**: All queries via sqlc. No raw string concatenation. Parameterized queries only.
- **Testing**: RLS isolation tests for every module. Service-layer unit tests. Integration tests hit real database.
- **Git**: Conventional commits. Feature branches per phase.

---

## Environment Variables

See `.env.example` for all required variables. Critical:
- `DATABASE_URL` — PostgreSQL connection string
- `JWT_SECRET` / `JWT_REFRESH_SECRET` — HMAC signing keys
- `ENCRYPTION_KEY` — 32-byte hex for AES-256-GCM
- `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` — Object storage credentials
