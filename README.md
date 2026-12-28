# Storee

Architecture, conventions, and how to run the project: [AGENTS.md](AGENTS.md).

## Run

Needs Docker only. One host port:

```bash
APP_ENV=development make run-all   # local development
# open http://localhost:23001 (APP_PORT to change)
```

Compose defaults to production. Supply a random `AUTH_JWT_SECRET` of at least 32 bytes, shared by API replicas. Set `AUTH_ENFORCE_EMAIL_VERIFICATION=true` to require verification; production then also needs a real mail server (`EMAIL_SMTP_HOST`, `EMAIL_SMTP_PORT`, `EMAIL_SMTP_USERNAME`, `EMAIL_SMTP_PASSWORD`, `EMAIL_FROM`). Only explicit development mode enables the local signing fallback in Compose.

### Account names

Usernames are case-insensitive at registration and login. The migration stops if two active accounts have the same lowercase name. Rename one of them first, then run `make migrate` again.

To request a verification link, send `POST /api/users/_resend_verification` with `{"email":"user@example.org"}`. A valid request returns `202` for unknown, verified and unverified addresses. Unverified accounts can receive one email per minute. A resend preserves a valid link and its expiry. Expired links are replaced with a link valid for 24 hours. Keep the producer and email consumer running.

Use `APP_ENV=development DEV_INFRA=1 make run-all` to publish development services on loopback. Use the same flag with `make stop-all`. Live tests require `E2E_DISPOSABLE=1 make e2e-full` and use separate stores.

## Frontend / CORS

- API allows any origin by default: `web.cors.allowed_origins: "*"` in `settings/config.json`, forwarded in Docker as `WEB_CORS_ALLOWED_ORIGINS` (default `*`).
- Restrict it before production, e.g. `WEB_CORS_ALLOWED_ORIGINS=https://app.example.com`.
- Auth is a Bearer token (`Authorization` header), not cookies — no credentials mode needed.
- The same allow-list guards the presigned image proxy (`/image/...`).
- Host-run note: without the image proxy, presigned uploads go straight to MinIO, whose bucket must allow the same origin/methods (`PUT`, `GET`) or the browser blocks them.
- A browser frontend on another port (e.g. Vite on `:5173`) can call `http://localhost:23001/api/...` directly. No proxy needed.
