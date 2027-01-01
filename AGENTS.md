# AGENTS.md

## Uninitialized fork — check this first

If `TEMPLATE_NOT_INITIALIZED` exists at the repo root, this checkout is still the
template and the demo domain is not your project.

1. Ask the user for the project name and Go module path, then run once:
   `make init-project NAME=<project> MODULE=<github.com/user/project>`
2. Read `architecture` before touching code.
3. Treat the demo domain (stories, images, comments, chat, reposts) as sample
   code to delete, not to extend. Propose the new domain and its migrations, and
   wait for approval before writing implementation code.

`make init-project` deletes the marker, so this section is inert in a real project.

---

## This is a TEMPLATE project

Dummy credentials in `settings/config.json`, seeds, and e2e fixtures are intentional.
Do not flag them as secrets or security bugs. Flag real code issues only.

---

Always-on rules and workflow for this repo. Deep reference lives in skills — see **Skills** at the bottom.

---

# Rules (enforced by hooks)

These are checked automatically. Run `make setup` once after cloning to activate the hooks.

This project is local-first and has no CI. `make verify` takes its place: project rules, generated code, build, vet, and the unit tests with the race detector, on a clean working tree. It runs in the pre-push hook. Run `E2E_DISPOSABLE=1 make e2e-full` before a merge.

## Code generation — run after interface changes

```bash
make generate         # Regenerate all mocks in internal/mock/ (deletes dir first, uses moq)
make swag             # Regenerate swagger docs in api/ (deletes dir first)
```

**Never edit `internal/mock/` or `api/` by hand.** Both are fully generated. Editing them is denied via `permissions` in `opencode.jsonc` (as are `logs/`).

**Enforced** by a shared pre-commit hook (`.githooks/pre-commit` → `make check-rules`). Stale generated code is caught by the **pre-push** hook (`.githooks/pre-push` → `make check-codegen`): regenerate + assert no diff, so a push is blocked until the regenerated `internal/mock`/`api` is committed.

## Commit messages — Conventional Commits 1.0.0

Every commit message must follow Conventional Commits — `<type>[(scope)][!]: <description>`, using types `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `style`, `refactor`, `perf`, `test`, `revert`. Merge, revert and fixup/squash commits are exempt.

**Enforced** by the shared commit-msg hook (`.githooks/commit-msg` → `make check-commit-msg`, `scripts/checkcommitmsg`). Also available manually: `make check-commit-msg MSG_FILE=<file>`. Full spec: the `git-commit-convention` skill.

## Decorator pattern — mandatory for all outbound interfaces

Every outbound interface (repository, cache, messaging, storage, search) **must** have a logger-middleware wrapper (`_mw_logger.go`) that wraps the real implementation in a `{Interface}MwLogger` struct with a `Next {Interface}` field and satisfies the interface (`var _ Interface = &InterfaceMwLogger{}`).

Same pattern applies to usecases: `usecase → UserUsecaseMwLogger(UserUsecase)`.

Wire the decorator chain in `dependency_injection/` — real impl first, then logger wrapper:
```go
var userRepo repository.UserRepository
userRepo = repository.NewUserRepository(cfg)
userRepo = repository.NewUserRepositoryMwLogger(userRepo)  // decorates
```

**Enforced** via `make check-rules` (`scripts/checkrules`): every interface in `internal/outbound/` must have a sibling `<name>_mw_logger.go` declaring `<Name>MwLogger`, and every interface in `internal/usecase/` must have a sibling `<name>_usecase_mw_logger.go` declaring `<Name>MwLogger`.

Every decorated method follows the same four steps — start span, call the real method (wrapped in retry), record the error on the span, emit the log (see `internal/outbound/repository/follow_repository_mw_logger.go:26`):

```go
func (r *FollowRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
	ctx, span := telemetry.Start(ctx) // span named after the caller's func
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error { // no-value; DBRetryWithData for value-returning
		return r.Next.Create(ctx, db, follow)
	})
	telemetry.RecordError(span, err) // span.RecordError + status=ERROR
	fields := logrus.Fields{"follow": follow}
	logkit.LogMw(ctx, fields, err) // Debug on success, Error on failure
	return err
}
```

- The retry helper matches the outbound layer: `DBRetry`/`DBRetryWithData` (repository), `CacheRetry`/`CacheRetryWithData` (cache), `MessagingRetry`/`MessagingRetryWithData` (messaging), `SearchRetry`/`SearchRetryWithData` (search), `StorageRetry`/`StorageRetryWithData` (storage), `EmailRetry`/`EmailRetryWithData` (email). Use the `*WithData` form for value-returning methods. Each layer has its own tuning in `pkg/retrykit`. Usecases call `Next` directly — no retry.
- **Enforced** by `make check-rules`: every error-returning method in an outbound `_mw_logger.go` must contain `telemetry.Start(ctx)`, `defer span.End()`, a `retrykit.` call, `telemetry.RecordError(span, err)`, and `logkit.LogMw(ctx, ...)`; usecase decorators are exempt from the retry marker.
- The telemetry mechanics (span naming, error recording, log correlation) live in the `otel-architecture` skill → "Decorator pattern".

## File naming conventions

Go files under `internal/`, `pkg/`, `cmd/` must be snake_case (with optional `_test`), except generated mocks. Decorators end in `_mw_logger.go`; tests end in `_test.go`; per-package fixtures are `helper_test.go`; moq mocks are `mock/Mock{Interface}.go`.

**Enforced** via `make check-rules` (`scripts/checkrules`). Full table: the `architecture` skill.

## Testing conventions

Test files under `internal/` must declare `package {dir}_test` (external, black-box).

**Enforced** via `make check-rules` (`scripts/checkrules`). DB mocking, fixtures, and how to run tests: the `architecture` skill.

## Migration file naming

Migration files under `db/migrations/` must be named `<14-digit-timestamp>_<snake_case>.sql` and carry both `-- +migrate Up` and `-- +migrate Down` sections, Up first.

**Enforced** via `make check-rules` (`scripts/checkrules`). How to run migrations: see **Database migrations** under Workflow.

## Repository table/column names — use the constants

Repository implementations (`internal/outbound/repository/`) must never hardcode table or column names as string literals. Use `pkg/constant/table` (e.g. `Table(table.User)`) and `pkg/constant/column` (e.g. `column.CreatedAt.Eq(t)`). Entities' `TableName()` return the same `table.*` constant.

**Enforced** via `make check-rules` (`scripts/checkrules`): any string literal equal to a known table/column name in a repository impl fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Struct field names — mirror the outbound interface

A struct field whose type is an outbound interface (`cache.*`, `repository.*`, `messaging.*`, `search.*`, `storage.*`) must be named after that interface — `NotificationPublisher cache.NotificationPublisher`, not `Publisher cache.NotificationPublisher`. Controllers and consumers keep their single short `Usecase` field; that is intentional and out of scope.

**Enforced** via `make check-rules` (`scripts/checkrules`): a mismatched field name in `internal/outbound`, `internal/usecase`, `internal/inbound`, or `internal/dependency_injection` fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Dependency injection containers — one layer per file

`internal/dependency_injection/` has one file per layer — `inbound_dependency_injection.go`, `usecase_dependency_injection.go`, `outbound_dependency_injection.go`, `middleware_dependency_injection.go`. Each declares plural container structs (`Controllers`, `Hubs`, `Consumers`, `Usecases`, `Caches`, `Messagings`, `Repositories`, `Searches`, `Storages`, `Middlewares`) that hold **only** that layer's type, each with a matching `Setup<Container>` func.

A container must not mix layers — e.g. no `Usecases` field in a `Consumers` struct, no raw client or repository in `Usecases`. Pass cross-layer dependencies as `SetupX` parameters instead.

**Enforced** via `make check-rules` (`scripts/checkrules`): a container file declaring a struct field from a different layer fails.

## Layer imports — inbound → usecase → outbound

The flow runs one way. A layer may import the layer below it, never the layer above.

| From | May import | Must not import |
| :--- | :--- | :--- |
| `internal/inbound/**` | `internal/usecase/**` | `internal/outbound/**` |
| `internal/usecase/**` | `internal/outbound/**` | `internal/inbound/**` |
| `internal/outbound/**` | — | `internal/inbound/**`, `internal/usecase/**` |

`internal/dto`, `internal/entity`, `internal/config`, `internal/converter`, and `internal/provider` are shared and allowed everywhere. `internal/dependency_injection` wires all layers and is out of scope.

A consumer that needs work done calls a usecase, not an outbound interface. `EmailConsumer` holds `userusecase.UserUsecase`; it does not hold `email.Sender`.

**Enforced** via `make check-rules` (`scripts/checkrules`): an import that crosses one of those edges fails, with the file and line.

## Error wrapping — `errkit.AddFuncName`

A handled error must be wrapped with `errkit.AddFuncName(err, "<call site>")` before it is returned, in the impl files of every layer: `internal/outbound/*`, `internal/usecase`, `internal/inbound`.

Bare propagation of an `err` identifier (e.g. the outer `return err` after a `DB.Transaction` closure whose body already wrapped) is exempt. Decorators (`_mw_logger.go`) and tests are exempt — decorators record the error instead of wrapping it.

**Enforced** via `make check-rules` (`scripts/checkrules`): a return inside an `if err != nil` guard that returns an unwrapped error value fails.

## Error handling — tagged via `pkg/errkit`

Errors carry their HTTP status, a client-facing message, and the call site that produced them, all handled centrally by `pkg/errkit`. Non-retryable errors for Kafka are marked with `errkit.WrapNonRetryable` / read back with `errkit.IsNonRetryable` (see the `kafka-error-handling` skill → "Error Classification"). Details live in the `architecture` skill → "Error handling".

## Comments — doc comments describe, inline comments explain why

Two comment jobs. Mixing them is what caused the boilerplate problem.

- **Doc comments** (on exported `func`/`type`/`var`/`const`, starting with the declaration name per godoc convention) describe the API contract.
- **Inline/body comments** state a why in plain words (hazard, invariant, tradeoff). If it adds nothing, delete it.
- **Banned form:** `The reason ... is because ...` — the forced prefix replaced the reason instead of stating it. The check rejects any inline group using it.
- **Tool directives are exempt** — `//go:generate`, `//go:build`, `//nolint`, swag `//@tag`.
- **Enforced** via `make check-rules`: godoc convention above; banned prefix anywhere inline. No baseline.
- No section-header noise, no commented-out code.
---

# Workflow

## How to run the project

**After cloning, run `make setup` once** — it verifies all required tools (hard-fails if any are missing), downloads Go dependencies, activates the shared pre-commit hook, and prints the next steps. It is idempotent, so rerun it any time.

Configuration is `settings/config.json` (Viper), with automatic env overrides for every key (`ratelimit.enabled` → `RATELIMIT_ENABLED`, etc. — see `internal/config/config.go`). The whole stack runs in Docker and publishes **one host port** (`${APP_PORT:-23001}`); all other services talk by Compose service name on the internal network.

Run it in one command:

```bash
APP_ENV=development make run-all   # build + start webserver, workers, migrate, and infra
make stop-all           # stops everything
```

Open `http://localhost:${APP_PORT:-23001}`. The `migrate` service runs automatically before the app services. Optional seed data: `make seed`.

All services are part of a working system:

| Service | Purpose | Required? |
| :--- | :--- | :--- |
| `webserver` | Serves the HTTP API on `${APP_PORT:-23001}` | **Yes** |
| `workerconsumer` | Handles async Kafka tasks (notifications, image uploads) | **Yes** |
| `workerproducer` | Polls the `outboxes` table and produces events to Kafka (at-least-once with crash recovery) | **Yes** |
| `workeridempotencycleaner` | Prunes old `message_idempotency` rows on a ticker | Yes |
| `workerorderexpiry` | Expires unpaid orders past their payment TTL | **Yes** |

Without `workerproducer`, outbox events never reach Kafka; without `workerconsumer`, they never get processed. Each app service can also be started individually (`make run-webserver`, etc.).

Polling is deliberate: events wait up to `outbox.poll_interval_seconds` (default 5s) for the next tick. Switch to a log-based relay (Debezium on Postgres WAL) only when that latency hurts users — it needs a replication slot and Kafka Connect to operate.

Inspect with `docker compose -p <project> ps`, and read live logs with `docker compose -p <project> logs -f`. To run a second independent instance (own DB, Kafka, volumes): `APP_ENV=development APP_PORT=23002 COMPOSE_PROJECT_NAME=app2 make run-all` (override its dev ports too: `DB_HOST_PORT`, `REDIS_HOST_PORT`, `ES_HOST_PORT`, `KAFKA_HOST_PORT`, `MINIO_HOST_PORT`, `MAILPIT_UI_PORT`, `GRAFANA_HOST_PORT`, …).

**Always start services with the `make run-*` / `make run-all` commands.** Never use `go run` or `nohup` directly — they bypass Compose and cause stale-process conflicts. One-shot targets (`make migrate`, `make go-test`) call plain `docker compose run` / `go test` and exit cleanly. `E2E_DISPOSABLE=1 make e2e-full` starts its own stack and removes it.

Dev UIs and host DB access are opt-in via `docker-compose.dev.yml` (loaded with `-f docker-compose.dev.yml`) and profiles: `--profile dev-ui` (Kibana, Redpanda Console). LGTM runs by default (no profile); its host ports come from the dev file. Host ports are overridable (`DB_HOST_PORT`, `MAILPIT_UI_PORT`, `KAFKA_HOST_PORT`, …). The agent tools in `opencode.jsonc` start through `scripts/dev/mcp.sh`, which reads the same `DB_HOST_PORT` and `KAFKA_HOST_PORT`. Host Kafka access needs the dev file: without it nothing publishes the advertised `localhost:${KAFKA_HOST_PORT:-29093}` listener. Host-run binaries without the dev file cannot reach the published ports in `settings/config.json`. There is no `email.verification_url` in the file: Compose sets `EMAIL_VERIFICATION_URL` to the page of the website, and a binary without it derives the URL of the API from `AWS_EXTERNAL_ENDPOINT`. `AWS_EXTERNAL_ENDPOINT` must be a bare origin (`scheme://host[:port]`): path prefixes, queries, fragments, and credentials are rejected at boot.

## Tooling prerequisites

`make setup` runs `make check-tools` (which **fails** if anything is missing), downloads Go deps, then activates git hooks. Required tools:

- **go** — compiler/runtime (host dev tools only; the stack itself needs Docker only).
- **docker** — the full stack via `make run-all`.
- **swag** — `make swag` (swagger docs). Pinned version: `make install-generators`.
- **moq** — `make generate` (mocks). Pinned version: `make install-generators`.
- **golangci-lint** — `make format`. `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`.
- **npm / Node** — `make diagram` (mmdc).

## Database migrations

There is exactly **one** migration path:

```bash
make migrate   # cmd/migrate -> pkg/migrate -> sql-migrate (library), Up only
```

- Config comes from `settings/config.json` (`database.*`) — the single source of truth for DB credentials.
- `sql-migrate` is used as a **Go library** (`pkg/migrate/migrate.go`), not as a CLI. There is no `dbconfig.yml` and no `new-migration`/`migrate-up`/`migrate-down`/`migrate-status` target.

**Enforced** via `make check-rules` (`scripts/checkrules`): no `dbconfig.yml`, no `sql-migrate` import outside `pkg/migrate`, and no `new-migration`, `migrate-down`, or `migrate-status` Makefile target.
- Migration files live in `db/migrations/`, named `<timestamp>_<name>.sql`, with `-- +migrate Up` / `-- +migrate Down` sections.
- `make migrate` only applies **Up** (all pending). It cannot roll back or show status; use `psql` against the `gorp_migrations` table for that.

## Every fault gets a test

When you find a fault, by hand or in any other way, a test was missing. Add it with the fix.

- The test must fail without the fix.
- Test the general scenario, not only the one page or value where you saw the fault.
- This also counts for faults that you made yourself and fixed before the commit.

## Finding logs for one request

Each container writes structured logs to stdout, and every line carries the request's `trace_id`. The trace id is returned to the caller as the **`X-Trace-ID`** response header.

```bash
# 1. Make a request and read the trace id from the response.
curl -i http://localhost:23001/api/users/_current
# -> X-Trace-ID: 6e49d1047e1d41e0a295caad7bbecaeb

# 2. Merge every matching line from the app containers into one, time-sorted, tagged file.
make trace-logs TRACE_ID=6e49d1047e1d41e0a295caad7bbecaeb
# -> logs/trace_logs_search_result.jsonl   (override path with OUT=<file>)
```

Full detail — the tool, Grafana/Tempo correlation, and the async-work caveat: the `tracing-logs` skill.

---

# Reference

Pointers to the deep-dive skills. Load the skill when you need the detail.

## Observability & management tools

| Tool | URL | Description |
| :--- | :--- | :--- |
| **Grafana (LGTM)** | http://localhost:23002 (dev file) | Distributed traces (Tempo), logs (Loki), metrics (Prometheus). Login `admin` / `admin`. |
| **Redpanda Console** | http://localhost:28080 (profile `dev-ui`, dev file) | Kafka topics, consumers, messages in real-time. |
| **Swagger** | http://localhost:23001/swagger | Interactive API documentation and testing. |
| **Kibana** | http://localhost:25601 (profile `dev-ui`, dev file) | Explore/visualize data in Elasticsearch. |
| **MinIO Console** | http://localhost:29001 (dev file) | Browse/inspect the S3 (`image`) bucket. Login `test` / `testtesttest`. |
| **Mailpit** | http://localhost:28025 (dev file) | Captured outbound email (SMTP internal). API at `/api/v1/messages`. |

## Idempotency

Kafka consumers are **at-least-once**, so every message carries an **`x-idempotency-key` header** and nearly every handler in `route_messaging.go` is wrapped by a de-dup decorator (skipped duplicates commit the offset, no retry/DLQ; a message without the header still runs, and a failed check returns an error so the message is retried; run `make run-workeridempotencycleaner` in production).

**Enforced** via `make check-rules` (`scripts/checkrules`): every `ConsumeEventSingle`/`ConsumeEventBatch`/`ConsumeEventRetry` call in `route_messaging.go` must pass a handler wrapped by `messaging.IdempotencyHandlerSingle`/`Batch`. Inherently idempotent consumers (the Elasticsearch sync ones) are allowlisted in `checkConsumerIdempotency`.

Full detail — the table, wrapper functions, and behavior: the `idempotency` skill.

## Email verification

A worked example of the full async email path. On `POST /api/users` the user row and an `email.verification` outbox event commit together; the worker producer ships it to Kafka, the worker consumer calls the outbound `email.Sender` (SMTP → **Mailpit**), and the emailed link (`GET /api/users/_verify_email?token=...`) sets `users.email_verified_at`. Verification is idempotent; an unknown token is `404`.

- Outbound: `internal/outbound/email/` (`Sender` + SMTP impl + `_mw_logger`), wired as the `Emails` container.
- Producer/consumer: `internal/outbound/messaging/email_producer.go`, `internal/inbound/messaging/email_consumer.go`.
- Usecases: `userusecase.Create` (enqueues), `SendEmailVerification` (consumer handler), `VerifyEmail`.
- Config: `email.*` in `settings/config.json` (SMTP host/port, from, verification URL).

Covered end-to-end by `test/e2etest/email_verification_test.go` — run `E2E_DISPOSABLE=1 make e2e-full` (starts and removes its own stack) to confirm it still works.

## Architecture, layout, and adding features

Layers (`cmd`/`internal`/`pkg`), route conventions, config, and the step-by-step for adding a feature: the `architecture` skill.

---
<!-- SYNC-RULES:END -->

<!-- SYNC-RULES:START -->
# Rules (enforced by hooks)

These are checked automatically. Run `make setup` once after cloning to activate the hooks.

## Code generation — run after interface changes

```bash
make generate         # Regenerate all mocks in internal/mock/ (deletes dir first, uses moq)
make swag             # Regenerate swagger docs in api/ (deletes dir first)
```

**Never edit `internal/mock/` or `api/` by hand.** Both are fully generated. Editing them is denied via `permissions` in `opencode.jsonc` (as are `logs/`).

**Enforced** by a shared pre-commit hook (`.githooks/pre-commit` → `make check-rules`). Stale generated code is caught by the **pre-push** hook (`.githooks/pre-push` → `make check-codegen`): regenerate + assert no diff, so a push is blocked until the regenerated `internal/mock`/`api` is committed.

## Commit messages — Conventional Commits 1.0.0

Every commit message must follow Conventional Commits — `<type>[(scope)][!]: <description>`, using types `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `style`, `refactor`, `perf`, `test`, `revert`. Merge, revert and fixup/squash commits are exempt.

**Enforced** by the shared commit-msg hook (`.githooks/commit-msg` → `make check-commit-msg`, `scripts/checkcommitmsg`). Also available manually: `make check-commit-msg MSG_FILE=<file>`. Full spec: the `git-commit-convention` skill.

## Decorator pattern — mandatory for all outbound interfaces

Every outbound interface (repository, cache, messaging, storage, search) **must** have a logger-middleware wrapper (`_mw_logger.go`) that wraps the real implementation in a `{Interface}MwLogger` struct with a `Next {Interface}` field and satisfies the interface (`var _ Interface = &InterfaceMwLogger{}`).

Same pattern applies to usecases: `usecase → UserUsecaseMwLogger(UserUsecase)`.

Wire the decorator chain in `dependency_injection/` — real impl first, then logger wrapper:
```go
var userRepo repository.UserRepository
userRepo = repository.NewUserRepository(cfg)
userRepo = repository.NewUserRepositoryMwLogger(userRepo)  // decorates
```

**Enforced** via `make check-rules` (`scripts/checkrules`): every interface in `internal/outbound/` must have a sibling `<name>_mw_logger.go` declaring `<Name>MwLogger`, and every interface in `internal/usecase/` must have a sibling `<name>_usecase_mw_logger.go` declaring `<Name>MwLogger`.

Every decorated method follows the same four steps — start span, call the real method (wrapped in retry), record the error on the span, emit the log (see `internal/outbound/repository/follow_repository_mw_logger.go:26`):

```go
func (r *FollowRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
	ctx, span := telemetry.Start(ctx) // span named after the caller's func
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error { // no-value; DBRetryWithData for value-returning
		return r.Next.Create(ctx, db, follow)
	})
	telemetry.RecordError(span, err) // span.RecordError + status=ERROR
	fields := logrus.Fields{"follow": follow}
	logkit.LogMw(ctx, fields, err) // Debug on success, Error on failure
	return err
}
```

- The retry helper matches the outbound layer: `DBRetry`/`DBRetryWithData` (repository), `CacheRetry`/`CacheRetryWithData` (cache), `MessagingRetry`/`MessagingRetryWithData` (messaging), `SearchRetry`/`SearchRetryWithData` (search), `StorageRetry`/`StorageRetryWithData` (storage), `EmailRetry`/`EmailRetryWithData` (email). Use the `*WithData` form for value-returning methods. Each layer has its own tuning in `pkg/retrykit`. Usecases call `Next` directly — no retry.
- **Enforced** by `make check-rules`: every error-returning method in an outbound `_mw_logger.go` must contain `telemetry.Start(ctx)`, `defer span.End()`, a `retrykit.` call, `telemetry.RecordError(span, err)`, and `logkit.LogMw(ctx, ...)`; usecase decorators are exempt from the retry marker.
- The telemetry mechanics (span naming, error recording, log correlation) live in the `otel-architecture` skill → "Decorator pattern".

## File naming conventions

Go files under `internal/`, `pkg/`, `cmd/` must be snake_case (with optional `_test`), except generated mocks. Decorators end in `_mw_logger.go`; tests end in `_test.go`; per-package fixtures are `helper_test.go`; moq mocks are `mock/Mock{Interface}.go`.

**Enforced** via `make check-rules` (`scripts/checkrules`). Full table: the `architecture` skill.

## Testing conventions

Test files under `internal/` must declare `package {dir}_test` (external, black-box).

**Enforced** via `make check-rules` (`scripts/checkrules`). DB mocking, fixtures, and how to run tests: the `architecture` skill.

## Migration file naming

Migration files under `db/migrations/` must be named `<14-digit-timestamp>_<snake_case>.sql` and carry both `-- +migrate Up` and `-- +migrate Down` sections, Up first.

**Enforced** via `make check-rules` (`scripts/checkrules`). How to run migrations: see **Database migrations** under Workflow.

## Repository table/column names — use the constants

Repository implementations (`internal/outbound/repository/`) must never hardcode table or column names as string literals. Use `pkg/constant/table` (e.g. `Table(table.User)`) and `pkg/constant/column` (e.g. `column.CreatedAt.Eq(t)`). Entities' `TableName()` return the same `table.*` constant.

**Enforced** via `make check-rules` (`scripts/checkrules`): any string literal equal to a known table/column name in a repository impl fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Struct field names — mirror the outbound interface

A struct field whose type is an outbound interface (`cache.*`, `repository.*`, `messaging.*`, `search.*`, `storage.*`) must be named after that interface — `NotificationPublisher cache.NotificationPublisher`, not `Publisher cache.NotificationPublisher`. Controllers and consumers keep their single short `Usecase` field; that is intentional and out of scope.

**Enforced** via `make check-rules` (`scripts/checkrules`): a mismatched field name in `internal/outbound`, `internal/usecase`, `internal/inbound`, or `internal/dependency_injection` fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Dependency injection containers — one layer per file

`internal/dependency_injection/` has one file per layer — `inbound_dependency_injection.go`, `usecase_dependency_injection.go`, `outbound_dependency_injection.go`, `middleware_dependency_injection.go`. Each declares plural container structs (`Controllers`, `Hubs`, `Consumers`, `Usecases`, `Caches`, `Messagings`, `Repositories`, `Searches`, `Storages`, `Middlewares`) that hold **only** that layer's type, each with a matching `Setup<Container>` func.

A container must not mix layers — e.g. no `Usecases` field in a `Consumers` struct, no raw client or repository in `Usecases`. Pass cross-layer dependencies as `SetupX` parameters instead.

**Enforced** via `make check-rules` (`scripts/checkrules`): a container file declaring a struct field from a different layer fails.

## Layer imports — inbound → usecase → outbound

The flow runs one way. A layer may import the layer below it, never the layer above.

| From | May import | Must not import |
| :--- | :--- | :--- |
| `internal/inbound/**` | `internal/usecase/**` | `internal/outbound/**` |
| `internal/usecase/**` | `internal/outbound/**` | `internal/inbound/**` |
| `internal/outbound/**` | — | `internal/inbound/**`, `internal/usecase/**` |

`internal/dto`, `internal/entity`, `internal/config`, `internal/converter`, and `internal/provider` are shared and allowed everywhere. `internal/dependency_injection` wires all layers and is out of scope. `internal/searchusecase` is a usecase and follows the usecase row.

A consumer that needs work done calls a usecase, not an outbound interface. `EmailConsumer` holds `userusecase.UserUsecase`; it does not hold `email.Sender`.

**Enforced** via `make check-rules` (`scripts/checkrules`): an import that crosses one of those edges fails, with the file and line.

## Error wrapping — `errkit.AddFuncName`

A handled error must be wrapped with `errkit.AddFuncName(err, "<call site>")` before it is returned, in the impl files of every layer: `internal/outbound/*`, `internal/usecase`, `internal/inbound`.

Bare propagation of an `err` identifier (e.g. the outer `return err` after a `DB.Transaction` closure whose body already wrapped) is exempt. Decorators (`_mw_logger.go`) and tests are exempt — decorators record the error instead of wrapping it.

**Enforced** via `make check-rules` (`scripts/checkrules`): a return inside an `if err != nil` guard that returns an unwrapped error value fails.

## Error handling — tagged via `pkg/errkit`

Errors carry their HTTP status, a client-facing message, and the call site that produced them, all handled centrally by `pkg/errkit`. Non-retryable errors for Kafka are marked with `errkit.WrapNonRetryable` / read back with `errkit.IsNonRetryable` (see the `kafka-error-handling` skill → "Error Classification"). Details live in the `architecture` skill → "Error handling".

## Outbound interfaces — one per domain

Every outbound interface belongs to one domain: `ImageStorage`, `UserRepository`, `NotifNotificationPublisher`. A generic port shared by two domains hides domain rules in the shared code. Implementations stay thin: the domain impl forwards to one shared engine (S3, SMTP, Redis) inside the same package, so splitting the interface does not duplicate logic. `OutboxProducer` is the only exemption: it is infrastructure, one relay for all domains.

**Enforced** via `make check-rules` (`scripts/checkrules`): an interface in `internal/outbound/{cache,email,search,storage}` used by more than one usecase package fails. Repository and messaging are exempt by construction (per aggregate, per topic).

## Comments — doc comments describe, inline comments explain why

Two comment jobs. Mixing them is what caused the boilerplate problem.

- **Doc comments** (on exported `func`/`type`/`var`/`const`, starting with the declaration name per godoc convention) describe the API contract.
- **Inline/body comments** state a why in plain words (hazard, invariant, tradeoff). If it adds nothing, delete it.
- **Banned form:** `The reason ... is because ...` — the forced prefix replaced the reason instead of stating it. The check rejects any inline group using it.
- **Tool directives are exempt** — `//go:generate`, `//go:build`, `//nolint`, swag `//@tag`.
- **Enforced** via `make check-rules`: godoc convention above; banned prefix anywhere inline. No baseline.
- No section-header noise, no commented-out code.
---
<!-- SYNC-RULES:END -->

<!-- SYNC-RULES:START -->
# Rules (enforced by hooks)

These are checked automatically. Run `make setup` once after cloning to activate the hooks.

## Code generation — run after interface changes

```bash
make generate         # Regenerate all mocks in internal/mock/ (deletes dir first, uses moq)
make swag             # Regenerate swagger docs in api/ (deletes dir first)
```

**Never edit `internal/mock/` or `api/` by hand.** Both are fully generated. Editing them is denied via `permissions` in `opencode.jsonc` (as are `logs/`).

**Enforced** by a shared pre-commit hook (`.githooks/pre-commit` → `make check-rules`). Stale generated code is caught by the **pre-push** hook (`.githooks/pre-push` → `make verify`): regenerate + assert no diff, so a push is blocked until the regenerated `internal/mock`/`api` is committed.

This project is local-first and has no CI. `make verify` takes its place: project rules, generated code, build, vet, and the unit tests with the race detector, on a clean working tree. Every `make` command activates the hooks. Run `make e2e-full` before a merge.

## Commit messages — Conventional Commits 1.0.0

Every commit message must follow Conventional Commits — `<type>[(scope)][!]: <description>`, using types `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `style`, `refactor`, `perf`, `test`, `revert`. Merge, revert and fixup/squash commits are exempt.

**Enforced** by the shared commit-msg hook (`.githooks/commit-msg` → `make check-commit-msg`, `scripts/checkcommitmsg`). Also available manually: `make check-commit-msg MSG_FILE=<file>`. Full spec: the `git-commit-convention` skill.

## Decorator pattern — mandatory for all outbound interfaces

Every outbound interface (repository, cache, messaging, storage, search) **must** have a logger-middleware wrapper (`_mw_logger.go`) that wraps the real implementation in a `{Interface}MwLogger` struct with a `Next {Interface}` field and satisfies the interface (`var _ Interface = &InterfaceMwLogger{}`).

Same pattern applies to usecases: `usecase → UserUsecaseMwLogger(UserUsecase)`.

Wire the decorator chain in `dependency_injection/` — real impl first, then logger wrapper:
```go
var userRepo repository.UserRepository
userRepo = repository.NewUserRepository(cfg)
userRepo = repository.NewUserRepositoryMwLogger(userRepo)  // decorates
```

**Enforced** via `make check-rules` (`scripts/checkrules`): every interface in `internal/outbound/` must have a sibling `<name>_mw_logger.go` declaring `<Name>MwLogger`, and every interface in `internal/usecase/` must have a sibling `<name>_usecase_mw_logger.go` declaring `<Name>MwLogger`.

Every decorated method follows the same four steps — start span, call the real method (wrapped in retry), record the error on the span, emit the log (see `internal/outbound/repository/follow_repository_mw_logger.go:26`):

```go
func (r *FollowRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
	ctx, span := telemetry.Start(ctx) // span named after the caller's func
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error { // no-value; DBRetryWithData for value-returning
		return r.Next.Create(ctx, db, follow)
	})
	telemetry.RecordError(span, err) // span.RecordError + status=ERROR
	fields := logrus.Fields{"follow": follow}
	logkit.LogMw(ctx, fields, err) // Debug on success, Error on failure
	return err
}
```

- The retry helper matches the outbound layer: `DBRetry`/`DBRetryWithData` (repository), `CacheRetry`/`CacheRetryWithData` (cache), `MessagingRetry`/`MessagingRetryWithData` (messaging), `SearchRetry`/`SearchRetryWithData` (search), `StorageRetry`/`StorageRetryWithData` (storage), `EmailRetry`/`EmailRetryWithData` (email). Use the `*WithData` form for value-returning methods. Each layer has its own tuning in `pkg/retrykit`. Usecases call `Next` directly — no retry.
- **Enforced** by `make check-rules`: every error-returning method in an outbound `_mw_logger.go` must contain `telemetry.Start(ctx)`, `defer span.End()`, a `retrykit.` call, `telemetry.RecordError(span, err)`, and `logkit.LogMw(ctx, ...)`; usecase decorators are exempt from the retry marker.
- The telemetry mechanics (span naming, error recording, log correlation) live in the `otel-architecture` skill → "Decorator pattern".

## File naming conventions

Go files under `internal/`, `pkg/`, `cmd/` must be snake_case (with optional `_test`), except generated mocks. Decorators end in `_mw_logger.go`; tests end in `_test.go`; per-package fixtures are `helper_test.go`; moq mocks are `mock/Mock{Interface}.go`.

**Enforced** via `make check-rules` (`scripts/checkrules`). Full table: the `architecture` skill.

## Testing conventions

Test files under `internal/` must declare `package {dir}_test` (external, black-box).

**Enforced** via `make check-rules` (`scripts/checkrules`). DB mocking, fixtures, and how to run tests: the `architecture` skill.

## Migration file naming

Migration files under `db/migrations/` must be named `<14-digit-timestamp>_<snake_case>.sql` and carry both `-- +migrate Up` and `-- +migrate Down` sections, Up first.

**Enforced** via `make check-rules` (`scripts/checkrules`). How to run migrations: see **Database migrations** under Workflow.

## Repository table/column names — use the constants

Repository implementations (`internal/outbound/repository/`) must never hardcode table or column names as string literals. Use `pkg/constant/table` (e.g. `Table(table.User)`) and `pkg/constant/column` (e.g. `column.CreatedAt.Eq(t)`). Entities' `TableName()` return the same `table.*` constant.

**Enforced** via `make check-rules` (`scripts/checkrules`): any string literal equal to a known table/column name in a repository impl fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Struct field names — mirror the outbound interface

A struct field whose type is an outbound interface (`cache.*`, `repository.*`, `messaging.*`, `search.*`, `storage.*`) must be named after that interface — `NotificationPublisher cache.NotificationPublisher`, not `Publisher cache.NotificationPublisher`. Controllers and consumers keep their single short `Usecase` field; that is intentional and out of scope.

**Enforced** via `make check-rules` (`scripts/checkrules`): a mismatched field name in `internal/outbound`, `internal/usecase`, `internal/inbound`, or `internal/dependency_injection` fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Dependency injection containers — one layer per file

`internal/dependency_injection/` has one file per layer — `inbound_dependency_injection.go`, `usecase_dependency_injection.go`, `outbound_dependency_injection.go`, `middleware_dependency_injection.go`. Each declares plural container structs (`Controllers`, `Hubs`, `Consumers`, `Usecases`, `Caches`, `Messagings`, `Repositories`, `Searches`, `Storages`, `Middlewares`) that hold **only** that layer's type, each with a matching `Setup<Container>` func.

A container must not mix layers — e.g. no `Usecases` field in a `Consumers` struct, no raw client or repository in `Usecases`. Pass cross-layer dependencies as `SetupX` parameters instead.

**Enforced** via `make check-rules` (`scripts/checkrules`): a container file declaring a struct field from a different layer fails.

## Layer imports — inbound → usecase → outbound

The flow runs one way. A layer may import the layer below it, never the layer above.

| From | May import | Must not import |
| :--- | :--- | :--- |
| `internal/inbound/**` | `internal/usecase/**` | `internal/outbound/**` |
| `internal/usecase/**` | `internal/outbound/**` | `internal/inbound/**` |
| `internal/outbound/**` | — | `internal/inbound/**`, `internal/usecase/**` |

`internal/dto`, `internal/entity`, `internal/config`, `internal/converter`, and `internal/provider` are shared and allowed everywhere. `internal/dependency_injection` wires all layers and is out of scope. `internal/searchusecase` is a usecase and follows the usecase row.

A consumer that needs work done calls a usecase, not an outbound interface. `EmailConsumer` holds `userusecase.UserUsecase`; it does not hold `email.Sender`.

**Enforced** via `make check-rules` (`scripts/checkrules`): an import that crosses one of those edges fails, with the file and line.

## Error wrapping — `errkit.AddFuncName`

A handled error must be wrapped with `errkit.AddFuncName(err, "<call site>")` before it is returned, in the impl files of every layer: `internal/outbound/*`, `internal/usecase`, `internal/inbound`.

Bare propagation of an `err` identifier (e.g. the outer `return err` after a `DB.Transaction` closure whose body already wrapped) is exempt. Decorators (`_mw_logger.go`) and tests are exempt — decorators record the error instead of wrapping it.

**Enforced** via `make check-rules` (`scripts/checkrules`): a return inside an `if err != nil` guard that returns an unwrapped error value fails.

## Env reads — only `internal/config` may read the environment

Only `internal/config` may call `os.Getenv`/`os.LookupEnv`/`os.Environ`. Every other file must read configuration through `config.Get*()` getters, so Viper `AutomaticEnv` stays the single override layer. Tests (`_test.go`) and `scripts/` operator tooling are exempt.

**Enforced** via `make check-rules` (`scripts/checkrules`): a direct env read outside `internal/config` in `internal/`, `pkg/`, or `cmd/` fails.

## Error handling — tagged via `pkg/errkit`

Errors carry their HTTP status, a client-facing message, and the call site that produced them, all handled centrally by `pkg/errkit`. Non-retryable errors for Kafka are marked with `errkit.WrapNonRetryable` / read back with `errkit.IsNonRetryable` (see the `kafka-error-handling` skill → "Error Classification"). Details live in the `architecture` skill → "Error handling".

## Outbound interfaces — one per domain

Every outbound interface belongs to one domain: `ImageStorage`, `UserRepository`, `NotifNotificationPublisher`. A generic port shared by two domains hides domain rules in the shared code. Implementations stay thin: the domain impl forwards to one shared engine (S3, SMTP, Redis) inside the same package, so splitting the interface does not duplicate logic. `OutboxProducer` is the only exemption: it is infrastructure, one relay for all domains.

**Enforced** via `make check-rules` (`scripts/checkrules`): an interface in `internal/outbound/{cache,email,search,storage}` used by more than one usecase package fails. Repository and messaging are exempt by construction (per aggregate, per topic).

## Comments — doc comments describe, inline comments explain why

Two comment jobs. Mixing them is what caused the boilerplate problem.

- **Doc comments** (on exported `func`/`type`/`var`/`const`, starting with the declaration name per godoc convention) describe the API contract.
- **Inline/body comments** must use the required form `The reason <choice> is because <hazard, invariant, or tradeoff>`. If it adds nothing, delete it.
- **Tool directives are exempt** — `//go:generate`, `//go:build`, `//nolint`, swag `//@tag`.
- **Enforced** via `make check-rules`: godoc convention above; every inline group must use the reason form. No baseline.
- No section-header noise, no commented-out code.
---
<!-- SYNC-RULES:END -->

<!-- SYNC-RULES:START -->
# Rules (enforced by hooks)

These are checked automatically. Run `make setup` once after cloning to activate the hooks.

## Code generation — run after interface changes

```bash
make generate         # Regenerate all mocks in internal/mock/ (deletes dir first, uses moq)
make swag             # Regenerate swagger docs in api/ (deletes dir first)
```

**Never edit `internal/mock/` or `api/` by hand.** Both are fully generated. Editing them is denied via `permissions` in `opencode.jsonc` (as are `logs/`).

**Enforced** by a shared pre-commit hook (`.githooks/pre-commit` → `make check-rules`). Stale generated code is caught by the **pre-push** hook (`.githooks/pre-push` → `make check-codegen`): regenerate + assert no diff, so a push is blocked until the regenerated `internal/mock`/`api` is committed.

## Commit messages — Conventional Commits 1.0.0

Every commit message must follow Conventional Commits — `<type>[(scope)][!]: <description>`, using types `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `style`, `refactor`, `perf`, `test`, `revert`. Merge, revert and fixup/squash commits are exempt.

**Enforced** by the shared commit-msg hook (`.githooks/commit-msg` → `make check-commit-msg`, `scripts/checkcommitmsg`). Also available manually: `make check-commit-msg MSG_FILE=<file>`. Full spec: the `git-commit-convention` skill.

## Decorator pattern — mandatory for all outbound interfaces

Every outbound interface (repository, cache, messaging, storage, search) **must** have a logger-middleware wrapper (`_mw_logger.go`) that wraps the real implementation in a `{Interface}MwLogger` struct with a `Next {Interface}` field and satisfies the interface (`var _ Interface = &InterfaceMwLogger{}`).

Same pattern applies to usecases: `usecase → UserUsecaseMwLogger(UserUsecase)`.

Wire the decorator chain in `dependency_injection/` — real impl first, then logger wrapper:
```go
var userRepo repository.UserRepository
userRepo = repository.NewUserRepository(cfg)
userRepo = repository.NewUserRepositoryMwLogger(userRepo)  // decorates
```

**Enforced** via `make check-rules` (`scripts/checkrules`): every interface in `internal/outbound/` must have a sibling `<name>_mw_logger.go` declaring `<Name>MwLogger`, and every interface in `internal/usecase/` must have a sibling `<name>_usecase_mw_logger.go` declaring `<Name>MwLogger`.

Every decorated method follows the same four steps — start span, call the real method (wrapped in retry), record the error on the span, emit the log (see `internal/outbound/repository/follow_repository_mw_logger.go:26`):

```go
func (r *FollowRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
	ctx, span := telemetry.Start(ctx) // span named after the caller's func
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error { // no-value; DBRetryWithData for value-returning
		return r.Next.Create(ctx, db, follow)
	})
	telemetry.RecordError(span, err) // span.RecordError + status=ERROR
	fields := logrus.Fields{"follow": follow}
	logkit.LogMw(ctx, fields, err) // Debug on success, Error on failure
	return err
}
```

- The retry helper matches the outbound layer: `DBRetry`/`DBRetryWithData` (repository), `CacheRetry`/`CacheRetryWithData` (cache), `MessagingRetry`/`MessagingRetryWithData` (messaging), `SearchRetry`/`SearchRetryWithData` (search), `StorageRetry`/`StorageRetryWithData` (storage), `EmailRetry`/`EmailRetryWithData` (email). Use the `*WithData` form for value-returning methods. Each layer has its own tuning in `pkg/retrykit`. Usecases call `Next` directly — no retry.
- **Enforced** by `make check-rules`: every error-returning method in an outbound `_mw_logger.go` must contain `telemetry.Start(ctx)`, `defer span.End()`, a `retrykit.` call, `telemetry.RecordError(span, err)`, and `logkit.LogMw(ctx, ...)`; usecase decorators are exempt from the retry marker.
- The telemetry mechanics (span naming, error recording, log correlation) live in the `otel-architecture` skill → "Decorator pattern".

## File naming conventions

Go files under `internal/`, `pkg/`, `cmd/` must be snake_case (with optional `_test`), except generated mocks. Decorators end in `_mw_logger.go`; tests end in `_test.go`; per-package fixtures are `helper_test.go`; moq mocks are `mock/Mock{Interface}.go`.

**Enforced** via `make check-rules` (`scripts/checkrules`). Full table: the `architecture` skill.

## Testing conventions

Test files under `internal/` must declare `package {dir}_test` (external, black-box).

**Enforced** via `make check-rules` (`scripts/checkrules`). DB mocking, fixtures, and how to run tests: the `architecture` skill.

## Migration file naming

Migration files under `db/migrations/` must be named `<14-digit-timestamp>_<snake_case>.sql` and carry both `-- +migrate Up` and `-- +migrate Down` sections, Up first.

**Enforced** via `make check-rules` (`scripts/checkrules`). How to run migrations: see **Database migrations** under Workflow.

## Repository table/column names — use the constants

Repository implementations (`internal/outbound/repository/`) must never hardcode table or column names as string literals. Use `pkg/constant/table` (e.g. `Table(table.User)`) and `pkg/constant/column` (e.g. `column.CreatedAt.Eq(t)`). Entities' `TableName()` return the same `table.*` constant.

**Enforced** via `make check-rules` (`scripts/checkrules`): any string literal equal to a known table/column name in a repository impl fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Struct field names — mirror the outbound interface

A struct field whose type is an outbound interface (`cache.*`, `repository.*`, `messaging.*`, `search.*`, `storage.*`) must be named after that interface — `NotificationPublisher cache.NotificationPublisher`, not `Publisher cache.NotificationPublisher`. Controllers and consumers keep their single short `Usecase` field; that is intentional and out of scope.

**Enforced** via `make check-rules` (`scripts/checkrules`): a mismatched field name in `internal/outbound`, `internal/usecase`, `internal/inbound`, or `internal/dependency_injection` fails. Decorators (`_mw_logger.go`) and tests are exempt.

## Dependency injection containers — one layer per file

`internal/dependency_injection/` has one file per layer — `inbound_dependency_injection.go`, `usecase_dependency_injection.go`, `outbound_dependency_injection.go`, `middleware_dependency_injection.go`. Each declares plural container structs (`Controllers`, `Hubs`, `Consumers`, `Usecases`, `Caches`, `Messagings`, `Repositories`, `Searches`, `Storages`, `Middlewares`) that hold **only** that layer's type, each with a matching `Setup<Container>` func.

A container must not mix layers — e.g. no `Usecases` field in a `Consumers` struct, no raw client or repository in `Usecases`. Pass cross-layer dependencies as `SetupX` parameters instead.

**Enforced** via `make check-rules` (`scripts/checkrules`): a container file declaring a struct field from a different layer fails.

## Layer imports — inbound → usecase → outbound

The flow runs one way. A layer may import the layer below it, never the layer above.

| From | May import | Must not import |
| :--- | :--- | :--- |
| `internal/inbound/**` | `internal/usecase/**` | `internal/outbound/**` |
| `internal/usecase/**` | `internal/outbound/**` | `internal/inbound/**` |
| `internal/outbound/**` | — | `internal/inbound/**`, `internal/usecase/**` |

`internal/dto`, `internal/entity`, `internal/config`, `internal/converter`, and `internal/provider` are shared and allowed everywhere. `internal/dependency_injection` wires all layers and is out of scope. `internal/searchusecase` is a usecase and follows the usecase row.

A consumer that needs work done calls a usecase, not an outbound interface. `EmailConsumer` holds `userusecase.UserUsecase`; it does not hold `email.Sender`.

**Enforced** via `make check-rules` (`scripts/checkrules`): an import that crosses one of those edges fails, with the file and line.

## Error wrapping — `errkit.AddFuncName`

A handled error must be wrapped with `errkit.AddFuncName(err, "<call site>")` before it is returned, in the impl files of every layer: `internal/outbound/*`, `internal/usecase`, `internal/inbound`.

Bare propagation of an `err` identifier (e.g. the outer `return err` after a `DB.Transaction` closure whose body already wrapped) is exempt. Decorators (`_mw_logger.go`) and tests are exempt — decorators record the error instead of wrapping it.

**Enforced** via `make check-rules` (`scripts/checkrules`): a return inside an `if err != nil` guard that returns an unwrapped error value fails.

## Error handling — tagged via `pkg/errkit`

Errors carry their HTTP status, a client-facing message, and the call site that produced them, all handled centrally by `pkg/errkit`. Non-retryable errors for Kafka are marked with `errkit.WrapNonRetryable` / read back with `errkit.IsNonRetryable` (see the `kafka-error-handling` skill → "Error Classification"). Details live in the `architecture` skill → "Error handling".

## Outbound interfaces — one per domain

Every outbound interface belongs to one domain: `ImageStorage`, `UserRepository`, `NotifNotificationPublisher`. A generic port shared by two domains hides domain rules in the shared code. Implementations stay thin: the domain impl forwards to one shared engine (S3, SMTP, Redis) inside the same package, so splitting the interface does not duplicate logic. `OutboxProducer` is the only exemption: it is infrastructure, one relay for all domains.

**Enforced** via `make check-rules` (`scripts/checkrules`): an interface in `internal/outbound/{cache,email,search,storage}` used by more than one usecase package fails. Repository and messaging are exempt by construction (per aggregate, per topic).

## Comments — doc comments describe, inline comments explain why

Two comment jobs. Mixing them is what caused the boilerplate problem.

- **Doc comments** (on exported `func`/`type`/`var`/`const`, starting with the declaration name per godoc convention) describe the API contract.
- **Inline/body comments** must use the required form `The reason <choice> is because <hazard, invariant, or tradeoff>`. If it adds nothing, delete it.
- **Tool directives are exempt** — `//go:generate`, `//go:build`, `//nolint`, swag `//@tag`.
- **Enforced** via `make check-rules`: godoc convention above; every inline group must use the reason form. No baseline.
- No section-header noise, no commented-out code.
---
<!-- SYNC-RULES:END -->
