#!/usr/bin/env bash
# Runs database tests against throwaway PostgreSQL containers. They're
# the Chapter 7 tests, unless CHAPTER says otherwise (CHAPTER=ch12).
# fsync=off is fast, and only for data that you can throw away.
# Usage (inside WSL or Linux): bash ch07/run-tests.sh [versions...]
# Default PostgreSQL versions: 17 18. Extra arguments for go test can be
# given in TEST_ARGS.
set -uo pipefail

cd "$(dirname "$0")/.."
command -v go >/dev/null || export PATH="$PATH:/usr/local/go/bin"
[ $# -eq 0 ] && set -- 17 18
chapter=${CHAPTER:-ch07}

check() { # check VERSION PORT
  local name="rewrite-$chapter-pg$1" result
  docker rm -f "$name" >/dev/null 2>&1
  docker run -d --rm --name "$name" -p "127.0.0.1:$2:5432" \
    -e POSTGRES_PASSWORD=throwaway-test-only "postgres:$1" -c fsync=off >/dev/null || return 1
  for _ in $(seq 1 60); do
    docker exec "$name" pg_isready -q -U postgres -h 127.0.0.1 && break
    sleep 1
  done
  export DATABASE_URL="postgres://postgres:throwaway-test-only@127.0.0.1:$2/postgres?sslmode=disable"
  # shellcheck disable=SC2086
  go test -race -count=1 ${TEST_ARGS:-} "./$chapter/..."
  result=$?
  docker rm -f "$name" >/dev/null
  echo "PostgreSQL $1, $(go version | cut -d' ' -f3): exit $result"
  return $result
}

port=$((55000 + ${chapter#ch} * 10 + 400)) failures=0 jobs=()
for v in "$@"; do
  check "$v" "$port" &
  jobs+=($!)
  port=$((port + 1))
done
for j in "${jobs[@]}"; do wait "$j" || failures=$((failures + 1)); done
exit "$failures"
