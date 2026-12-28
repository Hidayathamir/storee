#!/usr/bin/env bash
# Starts a host-side agent tool against the published development ports.
# It reads the same variables and defaults as docker-compose.dev.yml:
#   scripts/dev/mcp.sh dbhub   # DB_HOST_PORT
#   scripts/dev/mcp.sh kafka   # KAFKA_HOST_PORT
set -euo pipefail
cd "$(dirname "$0")/../.."

case "${1:-}" in
dbhub)
	port="${DB_HOST_PORT:-25432}"
	config="${TMPDIR:-/tmp}/dbhub-$(id -u)-${port}.toml"
	umask 077
	sed -E "s#(@[^:/]+):[0-9]+/#\1:${port}/#" settings/dbhub.toml > "$config"
	exec npx -y @bytebase/dbhub@latest --transport stdio --config "$config"
	;;
kafka)
	export KAFKA_BROKERS="localhost:${KAFKA_HOST_PORT:-29093}"
	exec npx -y @infoinlet/mcp-kafka
	;;
*)
	echo "usage: scripts/dev/mcp.sh dbhub|kafka" >&2
	exit 2
	;;
esac
