.SILENT:

# tuistory wraps the long-running servers in named sessions so rerunning `make run-*`
# restarts them idempotently instead of spawning a duplicate (port/consumer conflicts).
# It is REQUIRED for the run-* targets. One-shot targets (migrate, tests) use plain
# go run/go test so they exit cleanly without a TUI.
HAS_TUISTORY := $(shell command -v tuistory 2>/dev/null)

# Session names are fixed so `run-all` and the individual targets address the same
# sessions (e.g. `make run-webserver` restarts the session `run-all` started).
# Truncating each log on restart is runsvc.sh's job, not the Makefile's: the restart
# is performed in-place by tuistory, so a `rm` here races the reopened descriptor.
WEB_SESSION           := storee-webserver
WORKERCONSUMER_SESSION := storee-workerconsumer
WORKERPRODUCER_SESSION := storee-workerproducer
CLEANER_SESSION       := storee-workeridempotencycleaner
ORDEREXPIRY_SESSION := storee-workerorderexpiry

define require_tuistory
@$(if $(HAS_TUISTORY),, $(error ❌ tuistory not found. Install: npm install -g tuistory (see 'make check-tools'). The run-* targets need it for idempotent restarts.))
endef

run-webserver:
	$(require_tuistory)
	mkdir -p logs
	tuistory launch -s $(WEB_SESSION) --background --no-wait -- scripts/dev/runsvc.sh cmd/webserver/main.go logs/webserver_log.jsonl

run-workerconsumer:
	$(require_tuistory)
	mkdir -p logs
	tuistory launch -s $(WORKERCONSUMER_SESSION) --background --no-wait -- scripts/dev/runsvc.sh cmd/workerconsumer/main.go logs/workerconsumer_log.jsonl

run-workerproducer:
	$(require_tuistory)
	mkdir -p logs
	tuistory launch -s $(WORKERPRODUCER_SESSION) --background --no-wait -- scripts/dev/runsvc.sh cmd/workerproducer/main.go logs/workerproducer_log.jsonl

run-workeridempotencycleaner:
	$(require_tuistory)
	mkdir -p logs
	tuistory launch -s $(CLEANER_SESSION) --background --no-wait -- scripts/dev/runsvc.sh cmd/workeridempotencycleaner/main.go logs/workeridempotencycleaner_log.jsonl

run-workerorderexpiry:
	$(require_tuistory)
	mkdir -p logs
	tuistory launch -s $(ORDEREXPIRY_SESSION) --background --no-wait -- scripts/dev/runsvc.sh cmd/workerorderexpiry/main.go logs/workerorderexpiry_log.jsonl

# Start every server in the background, one command. Idempotent: sessions already
# running are left alone. Inspect with `tuistory sessions`, attach with
# `tuistory attach -s <name>`, stop everything with `make stop-all`.
run-all:
	@echo "🚀 Starting all app servers in the background..."
	@$(MAKE) --no-print-directory run-webserver run-workerconsumer run-workerproducer run-workeridempotencycleaner run-workerorderexpiry
	@echo ""
	@echo "✅ App servers started. Inspect sessions with: tuistory sessions"
	@echo "   Live logs: tail -f logs/*.jsonl"
	@echo "   Stop all:  make stop-all"

# Stop every server session started by run-* / run-all.
stop-all:
	@$(if $(HAS_TUISTORY),, $(error ❌ tuistory not found. Install: npm install -g tuistory (see 'make check-tools').))
	@-tuistory close -s $(WEB_SESSION) >/dev/null 2>&1 && echo "✔ stopped webserver" || echo "· webserver not running"
	@-tuistory close -s $(WORKERCONSUMER_SESSION) >/dev/null 2>&1 && echo "✔ stopped workerconsumer" || echo "· workerconsumer not running"
	@-tuistory close -s $(WORKERPRODUCER_SESSION) >/dev/null 2>&1 && echo "✔ stopped workerproducer" || echo "· workerproducer not running"
	@-tuistory close -s $(CLEANER_SESSION) >/dev/null 2>&1 && echo "✔ stopped workeridempotencycleaner" || echo "· workeridempotencycleaner not running"
	@-tuistory close -s $(ORDEREXPIRY_SESSION) >/dev/null 2>&1 && echo "✔ stopped workerorderexpiry" || echo "· workerorderexpiry not running"
	@echo "✅ Done stopping app servers."

go-test:
	mkdir -p logs
	go test -count=1 -v ./internal/... > logs/go_test.jsonl 2>&1

go-e2e-test:
	mkdir -p logs
	go test -count=1 -v ./test/e2etest/... > logs/go_e2e_test.jsonl 2>&1

# Clean infra + migrate + seed + run-all + the e2e suite, in one shot.
e2e-full:
	scripts/dev/e2e.sh

#################################### 

migrate:
	go run cmd/migrate/main.go

#################################### 

seed:
	go run cmd/seed/main.go

#################################### 

docker-compose-up:
	docker compose up -d

docker-compose-up-clean:
	docker compose down -v && docker compose up -d

docker-compose-down:
	docker compose down

docker-compose-down-clean:
	docker compose down -v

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
	@if [ -z "$(filter-out $@,$(MAKECMDGOALS))" ]; then echo "usage: make trace-logs <trace-id> [OUT=<file>]"; exit 2; fi
	go run ./scripts/tracelogs "$(filter-out $@,$(MAKECMDGOALS))" $(if $(OUT),"$(OUT)",)

# Swallow the positional trace-id so make doesn't treat it as a target.
%:
	@:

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
	@echo "   1. make docker-compose-up            # start infra (wait for it to finish)"
	@echo "   2. make migrate                      # apply DB migrations"
	@echo "   3. make run-all                      # start all app servers in the background"

# Fails if generated code is stale: regenerate, then assert no diff.
# Runs in the pre-push hook (.githooks/pre-push); requires a clean working tree
# for the two generated dirs.
check-codegen:
	$(MAKE) generate
	$(MAKE) swag
	@git diff --exit-code -- internal/mock api || \
		(echo "❌ generated code is stale. Run 'make generate && make swag' and commit the result." && exit 1)

add-func-name:
	@find ./internal ./pkg ./cmd -name '*.go' -not -path '*/mock/*' | xargs go run ./scripts/addfuncname

check-tools:
	@echo "🔍 Checking required tools..."
	@missing=0; \
	if command -v go >/dev/null 2>&1; then echo "✔ go installed"; else echo "❌ go not found. Install: https://go.dev/"; missing=1; fi; \
	if command -v docker >/dev/null 2>&1; then echo "✔ docker installed"; else echo "❌ docker not found. Install: https://www.docker.com/"; missing=1; fi; \
	if command -v swag >/dev/null 2>&1; then echo "✔ swag installed"; else echo "❌ swag not found. Install: go install github.com/swaggo/swag/cmd/swag@latest"; missing=1; fi; \
	if command -v moq >/dev/null 2>&1; then echo "✔ moq installed"; else echo "❌ moq not found. Install: go install github.com/matryer/moq@latest"; missing=1; fi; \
	if command -v golangci-lint >/dev/null 2>&1; then echo "✔ golangci-lint installed"; else echo "❌ golangci-lint not found. Install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest"; missing=1; fi; \
	if command -v npm >/dev/null 2>&1; then echo "✔ npm installed"; else echo "❌ npm not found. Install Node.js: https://nodejs.org/"; missing=1; fi; \
	if command -v tuistory >/dev/null 2>&1; then echo "✔ tuistory installed"; else echo "❌ tuistory not found. Required for 'make run-*'. Install: npm install -g tuistory"; missing=1; fi; \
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
