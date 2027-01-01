#!/usr/bin/env bash
set -euo pipefail

if [[ ${E2E_DISPOSABLE:-} != 1 ]]; then
	echo "BLOCKED: isolated tests require E2E_DISPOSABLE=1" >&2
	exit 2
fi
if [[ -n ${DOCKER_HOST:-} || -n ${DOCKER_CONTEXT:-} ]]; then
	echo "BLOCKED: disposable tests require the local default Docker context" >&2
	exit 2
fi
cd "$(dirname "$0")/../.."
# The reason the input moves to another number is because the Docker commands below would read it, and "serve" needs it to know when to stop.
exec 3<&0 </dev/null

printf -v E2E_RUN_ID '%04x%04x%04x%04x' "$RANDOM" "$RANDOM" "$RANDOM" "$RANDOM"
export E2E_RUN_ID DOCKER_CONTEXT=default
printf -v AUTH_JWT_SECRET '%04x' "$RANDOM" "$RANDOM" "$RANDOM" "$RANDOM" "$RANDOM" "$RANDOM" "$RANDOM" "$RANDOM"
export AUTH_JWT_SECRET AUTH_JWT_ISSUER="e2e_${E2E_RUN_ID}"
export COMPOSE_PROJECT_NAME="e2e_${E2E_RUN_ID}"
export COMPOSE_FILES="docker-compose.yml -f docker-compose.e2e.yml"
export COMPOSE_PROFILES=""
export APP_PORT=33001 KAFKA_HOST_PORT=39093 RATELIMIT_ENABLED=false
export AWS_EXTERNAL_ENDPOINT="http://127.0.0.1:${APP_PORT}"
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
BASE="http://127.0.0.1:${APP_PORT}"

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

log "starting isolated project ${COMPOSE_PROJECT_NAME}"
volumes=$(docker volume ls --filter "label=com.docker.compose.project=${COMPOSE_PROJECT_NAME}" -q)
if [[ -n $volumes ]]; then
	echo "BLOCKED: existing project volumes" >&2
	exit 2
fi
trap 'compose down --volumes' EXIT
# The reason the topics exist before the workers start is because consumers find late topics only at their next metadata refresh, while cleanup waits for every group.
compose up -d --wait kafka
mapfile -t topics < <(awk -F'"' '/Topic\{Primary: "/ {print $2; print $2 ".retry"}' pkg/constant/topic/topic.go)
(( ${#topics[@]} > 0 ))
compose exec -T kafka bash -ec '
	for topic do
		kafka-topics --bootstrap-server localhost:29092 --create --if-not-exists --partitions 1 --replication-factor 1 --topic "$topic"
	done
' bash "${topics[@]}"

make run-all COMPOSE_PROJECT_NAME="$COMPOSE_PROJECT_NAME" COMPOSE_FILES="$COMPOSE_FILES" COMPOSE_PROFILES= APP_PORT=33001 KAFKA_HOST_PORT=39093
compose exec -T redis redis-cli -a "$E2E_RUN_ID" SET e2e:owner "$COMPOSE_PROJECT_NAME"

# The reason we create empty topics is because cleanup checks consumer progress before the first test publishes anything.
mapfile -t topics < <(awk -F'"' '/Topic\{Primary: "/ {print $2; print $2 ".retry"}' pkg/constant/topic/topic.go)
(( ${#topics[@]} > 0 ))
compose exec -T kafka bash -ec '
	for topic do
		kafka-topics --bootstrap-server localhost:29092 --create --if-not-exists --partitions 1 --replication-factor 1 --topic "$topic"
	done
' bash "${topics[@]}"

log "waiting for the API"
wait_http "${BASE}/swagger/index.html" "webserver" 300

# The reason we check running workers here is because telemetry is optional and the suite checks consumer progress separately.
running=$(compose ps --status running --services)
for service in webserver workerconsumer workerproducer workeridempotencycleaner workerorderexpiry; do
	if ! grep -Fxq "$service" <<< "$running"; then
		echo "BLOCKED: $service is not running" >&2
		exit 1
	fi
done

# A webserver left over from an older run keeps its own copy of the config (and
# its own JWT secret), and it would answer on the same port with a stale secret,
# which the suite reports as "token signature is invalid" much further down.
if ! compose exec -T minio sh -c 'mc alias set h http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null && mc stat h/image' >/dev/null 2>&1; then
	echo "    the webserver did not create the 'image' bucket in the new minio — is a stale server holding the port?" >&2
	exit 1
fi
echo "    storage bucket ready"

if [[ ${1:-} == serve ]]; then
	compose run --rm seed
	echo "STACK READY at ${BASE}. Close the input (Ctrl+D) to remove it."
	cat <&3 >/dev/null
	exit
fi

if [[ ${1:-} == smoke ]]; then
	bash scripts/dev/smoke.sh
	exit
fi

log "running e2e suite"
mkdir -p logs
# The reason the live-store tests always run is because every store here is disposable, and a skipped test looks like a passed one.
export PROBE_PG=1 PROBE_S3=1
go test -count=1 -run '^TestRunDedupeTx_RealPostgresRollbackInvisibility$' ./internal/usecase/idempotencyusecase
go test -count=1 -run 'Postgres$' ./internal/outbound/repository ./internal/usecase/userusecase ./test/integration
go test -count=1 -run '^TestLoginBackend.*Redis$' ./internal/inbound/http/middleware
go test -count=1 -run '^TestDisposableKafkaReset$' ./internal/provider
go test -count=1 -run '^TestS3' ./internal/outbound/storage
set +e
# The reason E2E_RUN exists is because one test must be checkable without the 15 minutes of the full suite.
go test -count=1 -timeout 30m -v -run "${E2E_RUN:-.}" ./test/e2etest/... > logs/go_e2e_test.jsonl 2>&1
test_status=$?
set -e

if grep -q -- '--- FAIL' logs/go_e2e_test.jsonl 2>/dev/null; then
	test_status=1
fi

if [[ $test_status -ne 0 ]]; then
	log "E2E FAILED — see logs/go_e2e_test.jsonl"
	grep -E -- '--- FAIL|^FAIL' logs/go_e2e_test.jsonl | head -20 || true
	exit "$test_status"
fi

log "checking the request limits"
# The reason the limits get their own server and their own test is because the suite sends more requests than they allow.
RATELIMIT_ENABLED=true compose up -d --no-deps webserver
wait_http "${BASE}/swagger/index.html" "webserver with limits" 120
go test -count=1 ./test/limittest

log "E2E PASSED"
grep -c -- '--- PASS' logs/go_e2e_test.jsonl || true
