# ReplyFlow — Instagram Auto-DM Engine

Self-hosted Instagram comment-to-DM automation engine built with **Go**, **PostgreSQL**, and a **React + TypeScript + Tailwind v4** dashboard.

## Architecture

```text
cmd/server/main.go        # Entrypoint, config validation, graceful shutdown
internal/
  api/                    # httprouter handlers (auth, accounts, oauth, rules, catalog, webhooks, logs, analytics)
  auth/                   # HS256 JWT + bcrypt helpers
  config/                 # Env parsing & production guards
  crypto/                 # AES-256-GCM token cipher & constant-time X-Hub-Signature-256 HMAC
  db/                     # Embedded SQL migrations (sql/001_init.sql) with schema_migrations tracking
  meta/                   # Graph API v22.0 Private Replies, comment replies & OAuth client
  queue/                  # Durable Postgres FOR UPDATE SKIP LOCKED worker pool + stale-lock recovery
  ratelimit/              # Mutex-protected sliding-window limiter with stale-key pruning
  rules/                  # contains / exact / regex (eager RE2 validation) / any matcher & template renderer
  store/                  # Store interface + PostgresStore implementation
web/                      # React 18 + TypeScript + Vite + Tailwind v4 dashboard (nginx Dockerfile included)
```

## Quick Start (Docker Compose)

1. Copy `.env.example` to `.env` and fill in secrets:
   ```bash
   cp .env.example .env
   openssl rand -hex 32   # use for JWT_SECRET
   openssl rand -hex 32   # use for TOKEN_ENC_KEY (must be 64 hex chars)
   ```
2. Start PostgreSQL, Go API (`:8080`), and Web UI (`:5173`):
   ```bash
   docker compose up --build
   ```
3. Open **http://localhost:5173** — sign up, or click **"Explore with sample data"** to preview the full UI before linking a Meta app.

## Local Development (without Docker for Web/API)

```bash
# Backend
go vet ./...
go test -v ./...
go run ./cmd/server

# Frontend
cd web
npm install
npm run dev
```

## Meta OAuth & Webhooks

Set these variables in `.env` to enable one-click **Connect with Instagram** OAuth and verified webhooks:

| Variable | Purpose |
| --- | --- |
| `META_APP_ID` | Meta app ID for OAuth dialog & token exchange |
| `META_APP_SECRET` | Verifies `X-Hub-Signature-256` on webhooks & signs OAuth exchange |
| `META_REDIRECT_URI` | Defaults to `${BASE_URL}/api/oauth/meta/callback` |
| `VERIFY_TOKEN` | Challenge token for Meta webhook subscription (`GET /webhook`) |
| `TOKEN_ENC_KEY` | 64-char hex key (32 bytes) for AES-256-GCM access token encryption |
| `JWT_SECRET` | HS256 secret (min 16 chars in production); also signs stateless OAuth `state` |

Manual long-lived token linking with optional expiry tracking is also supported in **Accounts & security**.

## API Endpoints

- **Health & Redirects:** `GET /health`, `GET /r/:slug`
- **Webhooks:** `GET|POST /webhook`, `GET|POST /api/accounts/:account_id/webhook/comments`
- **Auth:** `POST /api/auth/signup`, `POST /api/auth/login`, `GET /api/auth/me`
- **Accounts & OAuth:** `GET|POST /api/accounts`, `DELETE /api/accounts/:account_id`, `GET /api/oauth/meta/start`, `GET /api/oauth/meta/callback`
- **Rules & Simulator:** `GET|POST /api/accounts/:account_id/rules`, `PATCH|DELETE /api/accounts/:account_id/rules/:rule_id`, `POST /api/accounts/:account_id/rules/simulate`
- **Products:** `GET|POST /api/accounts/:account_id/products`, `PATCH|DELETE /api/accounts/:account_id/products/:product_id`
- **DM Templates:** `GET|POST /api/accounts/:account_id/dm-templates`, `PATCH|DELETE /api/accounts/:account_id/dm-templates/:template_id`
- **Observability:** `GET /api/analytics`, `GET /api/logs`, `POST /api/jobs/:job_id/retry`

## Security Notes

- In production (`APP_ENV=production`), startup fails fast if `JWT_SECRET` (<16 chars) or `TOKEN_ENC_KEY` (≠64 hex chars) is missing.
- `ALLOW_UNSIGNED_WEBHOOKS` is ignored in production.
- `/r/:slug` rejects non-`http`/`https` redirect targets to prevent open `javascript:` redirects.
