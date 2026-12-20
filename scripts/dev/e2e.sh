#!/usr/bin/env bash
# Full e2e run from a clean slate: fresh volumes, build, servers, then the
# end-to-end suite. Use it when you want to prove the whole system works, not
# just the unit tests.
set -euo pipefail

cd "$(dirname "$0")/../.."

export COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-storee}"
export COMPOSE_FILES="${COMPOSE_FILES:-docker-compose.yml -f docker-compose.dev.yml}"
export COMPOSE_PROFILES="${COMPOSE_PROFILES:---profile dev-ui}"
export E2E_DATABASE_PORT="${E2E_DATABASE_PORT:-${DB_HOST_PORT:-25432}}"
export E2E_REDIS_PORT="${E2E_REDIS_PORT:-${REDIS_HOST_PORT:-26379}}"
export E2E_KAFKA_BOOTSTRAP="${E2E_KAFKA_BOOTSTRAP:-127.0.0.1:${KAFKA_HOST_PORT:-29093}}"
# The reason a wrapper builds the Compose args is because make, e2e scripts, and trace-logs must all select the same project, files, and profiles.
compose() {
	local args=(compose -p "$COMPOSE_PROJECT_NAME")
	local file profile
	for file in $COMPOSE_FILES; do
		[[ "$file" != "-f" ]] && args+=(-f "$file")
	done
	for profile in $COMPOSE_PROFILES; do
		[[ "$profile" != "--profile" ]] && args+=(--profile "$profile")
	done
	docker "${args[@]}" "$@"
}
export APP_PORT="${APP_PORT:-23001}"
BASE="http://127.0.0.1:${APP_PORT}"
export E2E_BASE_URL="${BASE}"
export E2E_MAILPIT_URL="http://127.0.0.1:${MAILPIT_UI_PORT:-28025}/api/v1"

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

log "recreating the stack (compose down -v + up --build)"
make docker-compose-up-clean >/dev/null 2>&1 || true
make run-all

log "waiting for the API"
wait_http "${BASE}/swagger/index.html" "webserver" 300

# A worker that panics during startup (e.g. cold collector) never logs the
# successful probe line, so that line is the real "worker is consuming" signal.
wait_startup_probe() {
	local service=$1 tries=${2:-150}
	for ((i = 1; i <= tries; i++)); do
		if compose logs --no-color "$service" 2>/dev/null | grep -q 'Successfully sent manual trace'; then
			echo "    ${service} ready"
			return 0
		fi
		if compose logs --no-color "$service" 2>/dev/null | grep -q 'ValidateAbleToExportSpan'; then
			echo "    ${service} panicked during startup" >&2
			return 1
		fi
		sleep 1
	done
	echo "    ${service} did not finish startup" >&2
	return 1
}

if ! wait_startup_probe workerconsumer || ! wait_startup_probe workerproducer; then
	log "a worker died during startup; restarting once"
	make run-all
	wait_http "${BASE}/swagger/index.html" "webserver" 180
	wait_startup_probe workerconsumer
	wait_startup_probe workerproducer
fi

# A webserver left over from an older run keeps its own copy of the config (and
# its own JWT secret), and it would answer on the same port with a stale secret,
# which the suite reports as "token signature is invalid" much further down.
if ! compose exec -T minio sh -c 'mc alias set h http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null && mc stat h/image' >/dev/null 2>&1; then
	echo "    the webserver did not create the 'image' bucket in the new minio — is a stale server holding the port?" >&2
	exit 1
fi
echo "    storage bucket ready"

log "running e2e suite"
set +e
make go-e2e-test
test_status=$?
set -e

if grep -q -- '--- FAIL' logs/go_e2e_test.jsonl 2>/dev/null; then
	test_status=1
fi

log "stopping app servers"
make stop-all >/dev/null 2>&1 || true

if [[ $test_status -ne 0 ]]; then
	log "E2E FAILED — see logs/go_e2e_test.jsonl"
	grep -E -- '--- FAIL|^FAIL' logs/go_e2e_test.jsonl | head -20 || true
	exit "$test_status"
fi

log "E2E PASSED"
grep -c -- '--- PASS' logs/go_e2e_test.jsonl || true
