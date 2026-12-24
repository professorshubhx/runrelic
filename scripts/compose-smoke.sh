#!/usr/bin/env bash
set -euo pipefail
tool="$PWD/runrelic.exe"
cd "$(mktemp -d)"
export COMPOSE_PROJECT_NAME=runrelicci$$
trap 'docker compose down' EXIT
printf 'services:\n  db:\n    image: alpine:3.21\n    command: ["sleep","120"]\n' > compose.yaml
docker compose up -d
"$tool" init
"$tool" run -- sh -c 'test -z "$FAIL"'
docker compose stop db
FAIL=yes "$tool" run -- sh -c 'test -z "$FAIL"' && exit 1
"$tool" why --json | grep SERVICE_DOWN
