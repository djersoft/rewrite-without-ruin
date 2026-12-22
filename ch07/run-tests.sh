#!/usr/bin/env bash
# Runs the Chapter 7 tests against throwaway PostgreSQL containers.
# Usage (inside WSL or Linux): bash ch07/run-tests.sh [versions...]
# Default PostgreSQL versions: 17 18. Extra arguments for go test can be
# given in TEST_ARGS.
set -uo pipefail

cd "$(dirname "$0")/.."
command -v go >/dev/null || export PATH="$PATH:/usr/local/go/bin"
[ $# -eq 0 ] && set -- 17 18

check() { # check VERSION PORT
  local name="rewrite-ch07-pg$1" result
  docker rm -f "$name" >/dev/null 2>&1
  docker run -d --rm --name "$name" -p "127.0.0.1:$2:5432" \
    -e POSTGRES_PASSWORD=throwaway-test-only "postgres:$1" >/dev/null || return 1
  for _ in $(seq 1 60); do
    docker exec "$name" pg_isready -q -U postgres -h 127.0.0.1 && break
    sleep 1
  done
  export DATABASE_URL="postgres://postgres:throwaway-test-only@127.0.0.1:$2/postgres?sslmode=disable"
  # shellcheck disable=SC2086
  go test -race -count=1 ${TEST_ARGS:-} ./ch07/...
  result=$?
  docker rm -f "$name" >/dev/null
  echo "PostgreSQL $1, $(go version | cut -d' ' -f3): exit $result"
  return $result
}

port=55470 failures=0 jobs=()
for v in "$@"; do
  check "$v" "$port" &
  jobs+=($!)
  port=$((port + 1))
done
for j in "${jobs[@]}"; do wait "$j" || failures=$((failures + 1)); done
exit "$failures"
