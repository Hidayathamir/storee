#!/usr/bin/env bash
# Focused end-to-end run for the story-views feature: infra + migrations + all
# servers, then only the story e2e tests. Use scripts/dev/e2e.sh for the full
# suite from a clean slate.
#
# Usage:
#   scripts/dev/e2e-story-views.sh           # reuse running infra and servers
#   scripts/dev/e2e-story-views.sh --clean   # docker compose down -v + up -d first
#
# TEST_PATTERN overrides the go test -run regex (default: the story tests).
set -euo pipefail
cd "$(dirname "$0")/../.."

# A worktree gets its own compose project name from the directory, which would
# collide with the main checkout's fixed container names. Pin it so every
# checkout drives the same infra containers.
export COMPOSE_PROJECT_NAME=storee

PORT=3000
BASE="http://127.0.0.1:${PORT}"
TEST_PATTERN=${TEST_PATTERN:-'TestStory'}
CLEAN=0
[[ ${1:-} == "--clean" ]] && CLEAN=1

log() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }

wait_http() {
	local url=$1 name=$2 tries=${3:-120}
	for ((i = 1; i <= tries; i++)); do
		code=$(curl -s -o /dev/null --max-time 2 -w '%{http_code}' "$url" || true)
		if [[ -n $code && $code != "000" ]]; then
			echo "    ${name} ready (HTTP ${code})"
			return 0
		fi
		sleep 1
	done
	echo "    ${name} did not become ready at ${url}" >&2
	return 1
}

if [[ $CLEAN -eq 1 ]]; then
	log "stopping any servers left over from a previous run"
	make stop-all >/dev/null 2>&1 || true
	log "recreating infrastructure (docker compose down -v + up -d)"
	make docker-compose-up-clean
else
	log "starting infrastructure (idempotent)"
	make docker-compose-up
fi

log "waiting for infrastructure"
wait_http "http://127.0.0.1:9100/minio/health/live" "minio" 180
wait_http "http://127.0.0.1:9200" "elasticsearch" 180
wait_http "http://127.0.0.1:8025/api/v1/messages" "mailpit" 120
# The servers probe the collector at startup and panic when it is not accepting
# spans yet, which happens on a cold compose up.
wait_http "http://127.0.0.1:4318/" "otel collector" 180
for ((i = 1; i <= 120; i++)); do
	if docker compose exec -T postgres pg_isready -q 2>/dev/null; then
		echo "    postgres ready"
		break
	fi
	[[ $i -eq 120 ]] && {
		echo "    postgres did not become ready" >&2
		exit 1
	}
	sleep 1
done

# TestMain migrates too, but the servers need the schema to boot.
log "applying migrations"
make migrate

# A server left over from an earlier run keeps serving the old binary on :3000,
# so stop first instead of trusting `make run-all` to restart a live session.
log "starting app servers (webserver + 3 workers)"
make stop-all >/dev/null 2>&1 || true
make run-all
log "waiting for the API"
# A cold collector start can make the servers panic on their first span export.
if ! wait_http "${BASE}/swagger/index.html" "webserver" 60; then
	log "webserver not ready; restarting the servers once"
	make stop-all >/dev/null 2>&1 || true
	make run-all
	wait_http "${BASE}/swagger/index.html" "webserver" 180
fi

if [[ $(tuistory sessions 2>/dev/null | grep -c 'alive') -lt 4 ]]; then
	log "a server died during startup; restarting once"
	make run-all
	wait_http "${BASE}/swagger/index.html" "webserver" 180
fi

# A webserver left over from an older run holds a stale JWT secret and would
# answer on the same port, which surfaces much later as "invalid signature".
if ! docker compose exec -T minio sh -c 'mc alias set h http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null && mc stat h/image' >/dev/null 2>&1; then
	echo "    the webserver did not create the 'image' bucket in the new minio — is a stale server holding the port?" >&2
	exit 1
fi

log "running story-views e2e (pattern: ${TEST_PATTERN})"
set +e
go test -count=1 -v ./test/e2etest/ -run "${TEST_PATTERN}" > logs/go_e2e_story_views.jsonl 2>&1
test_status=$?
set -e

if [[ $test_status -ne 0 ]]; then
	log "E2E FAILED — see logs/go_e2e_story_views.jsonl"
	grep -E -- '--- FAIL|^FAIL|Error Trace|Error:' logs/go_e2e_story_views.jsonl | head -30 || true
	exit "$test_status"
fi

log "E2E PASSED"
grep -c -- '--- PASS' logs/go_e2e_story_views.jsonl || true
