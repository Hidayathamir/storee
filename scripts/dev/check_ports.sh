#!/bin/sh
set -eu
awk '
FILENAME=="Makefile" && /^ifeq \(\$\(DEV_INFRA\),1\)/ {opt=1}
FILENAME=="Makefile" && /^endif/ {opt=0}
FILENAME=="Makefile" && /^(COMPOSE_FILES|COMPOSE_PROFILES) / {
    if (opt && /docker-compose.dev.yml|--profile dev-ui/) dev++
    if (!opt && $0 !~ /^COMPOSE_FILES \?= docker-compose.yml$/ && $0 !~ /^COMPOSE_PROFILES \?=$/) bad++
}
FILENAME~/yml$/ && /^    ports:$/ {ports=1;next}
FILENAME~/yml$/ && !/^      - / {ports=0}
ports && FILENAME=="docker-compose.yml" {base++; if ($0 !~ /APP_PORT.*:3000"/) bad++}
ports && FILENAME=="docker-compose.dev.yml" {mapped++; if ($0 !~ /- "127\.0\.0\.1:/) bad++}
END {
    print "base mappings:",base,"loopback checks:",mapped,"invalid:",bad+0
    exit (bad || dev!=2 || base!=1 || mapped==0)
}' Makefile docker-compose.yml docker-compose.dev.yml
