# Storee

Architecture, conventions, and how to run the project: [AGENTS.md](AGENTS.md).

## Run

Needs Docker only (plus Go 1.27 for host-run/tests). One host port:

```bash
make run-all   # build + start the full stack (webserver + workers + migrate + infra)
# open http://localhost:23001 (APP_PORT to change)
curl -s http://localhost:${APP_PORT:-23001}/health
# -> {"status":"ok"}
make stop-all  # stop everything
```

Individual services: `make run-webserver`, `make run-workerconsumer`, `make run-workerproducer`, `make run-workerorderexpiry`. Config: `settings/config.json` (Viper), env overrides in `.env.example` (`cp .env.example .env`).

Verify without Docker (infra from `make run-all` must be up; the webserver still connects to Postgres/Redis/Kafka/etc. at boot):

```bash
go build ./cmd/webserver
go test ./internal/inbound/http/route/ -count=1
```

Entrypoint: `cmd/webserver/main.go`. Health: `GET /health` returns `{"status":"ok"}`; `GET /` returns `hi`; Swagger at `/swagger`.

## Frontend / CORS

- API allows any origin by default: `web.cors.allowed_origins: "*"` in `settings/config.json`, forwarded in Docker as `CORS_ALLOWED_ORIGINS` (default `*`).
- Restrict it before production, e.g. `CORS_ALLOWED_ORIGINS=http://localhost:5173 make run-all`. An explicitly empty value (`CORS_ALLOWED_ORIGINS=`) allows no origin (fail closed); unset defaults to `*`.
- Auth is a Bearer token (`Authorization` header), not cookies — no credentials mode needed.
- The same allow-list guards the presigned image proxy (`/image/...`).
- Host-run note: without the image proxy, presigned uploads go straight to MinIO, whose bucket must allow the same origin/methods (`PUT`, `GET`) or the browser blocks them.
- A browser frontend on another port (e.g. Vite on `:5173`) can call `http://localhost:23001/api/...` directly. No proxy needed.
