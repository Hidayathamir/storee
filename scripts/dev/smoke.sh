#!/usr/bin/env bash
set -euo pipefail
[[ ${E2E_DISPOSABLE:-} == 1 && ${E2E_RUN_ID:-} =~ ^[a-f0-9]{16}$ ]]
[[ ${COMPOSE_PROJECT_NAME:-} == "e2e_${E2E_RUN_ID}" && ${DOCKER_CONTEXT:-} == default ]]
[[ ${APP_PORT:-} =~ ^[0-9]{1,5}$ ]] && (( APP_PORT > 0 && APP_PORT <= 65535 )) || exit 2
published=$(docker compose -p "$COMPOSE_PROJECT_NAME" -f docker-compose.yml -f docker-compose.e2e.yml port webserver 3000)
case "$published" in
	"0.0.0.0:$APP_PORT"|"127.0.0.1:$APP_PORT") ;;
	*) echo "BLOCKED: wrong disposable webserver port" >&2; exit 2 ;;
esac
request=$(mktemp --suffix=.http test/manual/.smoke.XXXXXXXX)
trap 'rm -f -- "$request"' EXIT
for source in test/manual/*.http; do
	grep -q '^@baseUrl = {{isolatedTestOrigin}}$' "$source"
	sed "s|^@baseUrl = {{isolatedTestOrigin}}$|@baseUrl = http://127.0.0.1:$APP_PORT|" "$source" > "$request"
	npx --no-install @vscode-restclient/cli "$request"
done
