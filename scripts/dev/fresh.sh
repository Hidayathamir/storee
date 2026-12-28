#!/usr/bin/env bash
# Fresh start from wiped volumes: migrate, seed (auto-indexes products), start all.
# Every run destroys all data in this Compose project. That is the point of fresh.
set -euo pipefail

cd "$(dirname "$0")/../.."

export COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-storee}"
export COMPOSE_FILES="${COMPOSE_FILES:-docker-compose.yml -f docker-compose.dev.yml}"
export COMPOSE_PROFILES="${COMPOSE_PROFILES:---profile dev-ui}"
export APP_ENV="${APP_ENV:-development}"
export APP_PORT="${APP_PORT:-23001}"
BASE="http://127.0.0.1:${APP_PORT}"
# The reason a wrapper builds the Compose args is because make, e2e scripts, and fresh must all select the same project, files, and profiles.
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

log() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }

wait_http() {
	local url=$1 name=$2 tries=${3:-180}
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

log "wiping volumes and starting the stack"
compose down -v --remove-orphans
make docker-compose-up

log "migrating"
make migrate

log "stopping app servers while seeding"
compose stop webserver workerconsumer workerproducer workerorderexpiry workeridempotencycleaner >/dev/null 2>&1 || true

log "seeding (products are indexed into Elasticsearch)"
make seed

log "starting the full stack"
make run-all

log "waiting for the API"
wait_http "${BASE}/swagger/index.html" "webserver"

log "fresh stack ready at ${BASE}"
echo "    Login (password: password1234): rizky_pratama, siti_rahma, andi_wijaya, budi_santoso"
echo "    Search: GET /api/products/_search?q=keyboard"
