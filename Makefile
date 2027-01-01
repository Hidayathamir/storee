.SILENT:

# Git cannot turn on hooks in a new clone, so every make command does it.
HOOKS_PATH := $(shell test "$$(git config core.hooksPath 2>/dev/null)" = .githooks || git config core.hooksPath .githooks 2>/dev/null)

# The reason every run target goes through Compose is because containers keep the one-port stack identical on every machine and per-instance project name.
COMPOSE_PROJECT_NAME ?= storee
APP_PORT ?= 23001
KAFKA_HOST_PORT ?= 29093
export APP_PORT
export COMPOSE_PROJECT_NAME
export KAFKA_HOST_PORT
# The reason Compose files and profiles are explicit variables is because `make` must select the same project, files, and profiles as the e2e scripts and trace-logs.
COMPOSE_FILES ?= docker-compose.yml
COMPOSE_PROFILES ?=
ifeq ($(DEV_INFRA),1)
COMPOSE_FILES += -f docker-compose.dev.yml
COMPOSE_PROFILES += --profile dev-ui
endif
COMPOSE = docker compose -p $(COMPOSE_PROJECT_NAME) -f $(COMPOSE_FILES) $(COMPOSE_PROFILES)

run-webserver:
	$(COMPOSE) up -d --build webserver

run-workerconsumer:
	$(COMPOSE) up -d --build workerconsumer

run-workerproducer:
	$(COMPOSE) up -d --build workerproducer

run-workeridempotencycleaner:
	$(COMPOSE) up -d --build workeridempotencycleaner

run-workerorderexpiry:
	$(COMPOSE) up -d --build workerorderexpiry

# The reason the app services stop before the start is because an old version must not write rows while the migration changes the tables.
APP_SERVICES = webserver workerconsumer workerproducer workeridempotencycleaner workerorderexpiry

# Start the full stack in the background, one command.
run-all:
	@echo "🚀 Starting all app servers in the background..."
	@$(COMPOSE) build
	@$(COMPOSE) stop $(APP_SERVICES)
	@$(COMPOSE) up -d
	@echo ""
	@echo "✅ App servers started. Inspect with: docker compose -p $(COMPOSE_PROJECT_NAME) ps"
	@echo "   Live logs: $(COMPOSE) logs -f"
	@echo "   Stop all:  make stop-all"

# Stop every container in this Compose project.
stop-all:
	@$(COMPOSE) down
	@echo "✅ Done stopping app servers."

go-test:
	mkdir -p logs
	@go test -count=1 -v ./internal/... > logs/go_test.jsonl 2>&1 || { \
		grep -E -B 30 '^ *--- FAIL|^panic:|\[(build|setup) failed\]' logs/go_test.jsonl | tail -n 80; exit 1; }

go-e2e-test e2e-full:
	bash scripts/dev/e2e.sh

# Wipe volumes, migrate, seed, and start everything. One command, every run.
fresh:
	scripts/dev/fresh.sh

smoke:
	bash scripts/dev/e2e.sh smoke

#################################### 

migrate:
	$(COMPOSE) run --rm migrate

#################################### 

seed:
	$(COMPOSE) run --rm seed

#################################### 

docker-compose-up:
	$(COMPOSE) up -d

docker-compose-up-clean docker-compose-down-clean:
	@echo "Refusing volume reset. Use E2E_DISPOSABLE=1 make e2e-full for a fresh isolated test project." >&2
	@exit 1

docker-compose-down:
	$(COMPOSE) down

#################################### 

run-clean:
	make clean && make run

clean:
	make generate && make swag && make format && echo "done"

format:
	golangci-lint run ./... --fix --tests=false

# Lint without mutating files — used by the pre-commit hook.
lint:
	golangci-lint run ./... --tests=false

generate:
	rm -rf internal/mock &&	go generate ./internal/...

swag:
	rm -rf api/ && swag fmt --exclude ./internal/mock && swag init --parseDependency --parseInternal --generalInfo ./cmd/webserver/main.go --output ./api/

check-rules:
	go run ./scripts/checkrules

# Enforce Conventional Commits on a commit message file (see .githooks/commit-msg).
check-commit-msg:
	@if [ -z "$(MSG_FILE)" ]; then echo "usage: make check-commit-msg MSG_FILE=<file>"; exit 2; fi
	go run ./scripts/checkcommitmsg "$(MSG_FILE)"

# Aggregate every logs/<service>_log.jsonl line for one trace into a single
# time-sorted file, prefixing each line with [source] and keeping the JSON verbatim.
# Usage: make trace-logs <trace-id>   (output: logs/trace_logs_search_result.jsonl)
# Override the output path with OUT=<file>.
trace-logs:
	@if [ -z "$(TRACE_ID)$(filter-out $@,$(MAKECMDGOALS))" ]; then echo "usage: make trace-logs <trace-id>  or  make trace-logs TRACE_ID=<id> [OUT=<file>]"; exit 2; fi
	COMPOSE_FILES="$(COMPOSE_FILES)" COMPOSE_PROFILES="$(COMPOSE_PROFILES)" go run ./scripts/tracelogs "$(if $(TRACE_ID),$(TRACE_ID),$(filter-out $@,$(MAKECMDGOALS)))" $(if $(OUT),"$(OUT)",)

# The reason the catch-all checks the first goal is because a bare catch-all would let typo'd targets like `make run-al` succeed silently.
ifeq ($(firstword $(MAKECMDGOALS)),trace-logs)
%:
	@:
endif

# Run one session per unchecked feature in todo/features.md, in sequence.
# Usage: make queue-list | make queue-dry-run | make queue-run [MODEL=...] [MAX_TASKS=n]
queue-list:
	@./scripts/queue-runner list

queue-dry-run:
	@./scripts/queue-runner dry-run $(if $(MODEL),--model $(MODEL),)

queue-run:
	@./scripts/queue-runner run --max-tasks $(or $(MAX_TASKS),0) $(if $(MODEL),--model $(MODEL),)

# Render docs/*.mermaid to docs/*.png (requires Node; fetches mmdc via npx).
# -s 3 renders at 3x scale for crisp text on hi-dpi displays.
diagram:
	npx -y @mermaid-js/mermaid-cli -i docs/architecture.mermaid -o docs/architecture.png -b white -s 3 -p docs/puppeteer-config.json

# One-time onboarding after clone. Idempotent — safe to rerun.
# 1) verify tools (hard-fails if missing)  2) download Go deps
# 3) activate git hooks  4) verify the hook is live  5) print next steps.
setup:
	@echo "🚀 Setting up the project..."
	@$(MAKE) --no-print-directory check-tools
	@echo "📦 Downloading Go dependencies..."
	@go mod download
	@echo "🪝 Activating git hooks..."
	@git config core.hooksPath .githooks
	@test "$$(git config core.hooksPath)" = ".githooks" || (echo "❌ Failed to activate git hooks." && exit 1)
	@if [ ! -x .githooks/pre-commit ]; then echo "❌ .githooks/pre-commit is not executable."; exit 1; fi
	@echo "✅ Git hooks activated (core.hooksPath = .githooks)"
	@echo ""
	@echo "✅ Setup complete. Next steps:"
	@echo "   APP_ENV=development make run-all      # build, migrate and start everything"

# The local replacement for CI: every check that a push must pass, on exactly the
# committed files. Runs in the pre-push hook. The end-to-end suite is separate,
# because it needs the full stack: run `make e2e-full` before a merge.
verify:
	@test -z "$$(git status --porcelain)" || { git status --short; echo "❌ Commit or stash these files first: verify checks the commit."; exit 1; }
	sh scripts/dev/check_ports.sh
	$(MAKE) check-rules
	$(MAKE) check-codegen
	go build ./...
	go vet ./...
	CGO_ENABLED=1 go test -race $$(go list ./... | grep -v '/test/e2etest\|/test/limittest')
	@test -z "$$(git status --porcelain)" || { git status --short; echo "❌ The checks changed these files. Commit the result."; exit 1; }
	@echo "✅ verify passed"

# Fails if generated code is stale: regenerate, then require that the two
# generated dirs match the commit exactly. New, changed, and deleted files all
# count. Runs in the pre-push hook (.githooks/pre-push).
check-codegen: check-generators
	$(MAKE) generate
	$(MAKE) swag
	@changes=$$(git status --porcelain --untracked-files=all -- internal/mock api) && test -z "$$changes" || \
		(echo "$$changes"; echo "❌ generated code is stale. Run 'make generate && make swag' and commit the result." && exit 1)

# The generator versions are pinned because another version can change the output.
SWAG_VERSION := v1.16.6
MOQ_VERSION := v0.8.1

install-generators:
	go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)
	go install github.com/matryer/moq@$(MOQ_VERSION)

check-generators:
	@for tool in swag:$(SWAG_VERSION) moq:$(MOQ_VERSION); do \
		name=$${tool%%:*}; want=$${tool#*:}; \
		path=$$(command -v $$name) || { echo "❌ $$name not found. Run 'make install-generators'."; exit 1; }; \
		have=$$(go version -m "$$path" | awk '$$1 == "mod" {print $$3}'); \
		if [ "$$have" != "$$want" ]; then echo "❌ $$name is $$have, but this project uses $$want. Run 'make install-generators'."; exit 1; fi; \
	done

add-func-name:
	@find ./internal ./pkg ./cmd -name '*.go' -not -name '*_test.go' -not -path '*/mock/*' | xargs go run ./scripts/addfuncname

check-tools:
	@echo "🔍 Checking required tools..."
	@missing=0; \
	if command -v go >/dev/null 2>&1; then echo "✔ go installed"; else echo "❌ go not found. Install: https://go.dev/"; missing=1; fi; \
	if command -v docker >/dev/null 2>&1; then echo "✔ docker installed"; else echo "❌ docker not found. Install: https://www.docker.com/"; missing=1; fi; \
	if command -v swag >/dev/null 2>&1; then echo "✔ swag installed"; else echo "❌ swag not found. Run: make install-generators"; missing=1; fi; \
	if command -v moq >/dev/null 2>&1; then echo "✔ moq installed"; else echo "❌ moq not found. Run: make install-generators"; missing=1; fi; \
	if command -v golangci-lint >/dev/null 2>&1; then echo "✔ golangci-lint installed"; else echo "❌ golangci-lint not found. Install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest"; missing=1; fi; \
	if command -v npm >/dev/null 2>&1; then echo "✔ npm installed"; else echo "❌ npm not found. Install Node.js: https://nodejs.org/"; missing=1; fi; \
	if [ $$missing -ne 0 ]; then echo "❌ One or more required tools are missing — install them, then rerun 'make setup'."; exit 1; fi; \
	echo "✅ All required tools installed."

# Rewrites the template's identity (Go module path, app name, database name) for
# a new project. Run once, from a fresh clone. Refuses to run twice: the
# TEMPLATE_NOT_INITIALIZED marker is deleted on success.
init-project:
	@go run ./scripts/initproject -name "$(NAME)" -module "$(MODULE)" -db "$(DB)"

# --- synced rules (make sync-rules) ---
sync-rules:
	@go run ./scripts/syncrules -src https://github.com/Hidayathamir/golang-clean-architecture -ref main
