# Storee

Architecture, conventions, and how to run the project: [AGENTS.md](AGENTS.md).

## Run

Needs Docker only. One host port:

```bash
make run-all   # build + start the full stack
# open http://localhost:23001 (APP_PORT to change)
```

## Frontend / CORS

- API allows any origin by default: `web.cors.allowed_origins: "*"` in `settings/config.json`, forwarded in Docker as `CORS_ALLOWED_ORIGINS` (default `*`).
- Restrict it before production, e.g. `CORS_ALLOWED_ORIGINS=http://localhost:5173 make run-all`. An explicitly empty value (`CORS_ALLOWED_ORIGINS=`) allows no origin (fail closed); unset defaults to `*`.
- Auth is a Bearer token (`Authorization` header), not cookies — no credentials mode needed.
- The same allow-list guards the presigned image proxy (`/image/...`).
- Host-run note: without the image proxy, presigned uploads go straight to MinIO, whose bucket must allow the same origin/methods (`PUT`, `GET`) or the browser blocks them.
- A browser frontend on another port (e.g. Vite on `:5173`) can call `http://localhost:23001/api/...` directly. No proxy needed.
