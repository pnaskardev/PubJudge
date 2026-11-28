#!/usr/bin/env bash
# End-to-end check against a running local stack (`docker compose up --build -d`).
# health -> register -> login -> submit -> worker received it.
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:3000/api}"
RUN_ID="smoke-$(date +%s)-$RANDOM"
USERNAME="$RUN_ID"
PASSWORD="smoke-password"

fail() { echo "FAIL: $*" >&2; exit 1; }
step() { echo "--> $*"; }

# post PATH JSON [TOKEN] -> prints "<status>\n<body>"
post() {
  local auth=()
  [[ -n "${3:-}" ]] && auth=(-H "Authorization: Bearer $3")
  curl -sS -o /tmp/smoke-body.$$ -w '%{http_code}' -X POST "$BASE_URL$1" \
    -H 'Content-Type: application/json' "${auth[@]}" -d "$2"
  echo
  cat /tmp/smoke-body.$$
}
trap 'rm -f /tmp/smoke-body.$$' EXIT

step "health"
status=$(curl -sS -o /dev/null -w '%{http_code}' "$BASE_URL/ping") || fail "gateway not reachable at $BASE_URL"
[[ "$status" == 200 ]] || fail "health returned $status"

step "register $USERNAME"
out=$(post /auth/register "{\"firstname\":\"Smoke\",\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}")
[[ "$(head -1 <<<"$out")" == 200 ]] || fail "register: $out"

step "login"
out=$(post /auth/login "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}")
[[ "$(head -1 <<<"$out")" == 200 ]] || fail "login: $out"
token=$(tail -n +2 <<<"$out" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
[[ -n "$token" ]] || fail "login response had no token: $out"

# The queued message has no submission ID yet (#3/#4), so a unique marker in the code is
# what the worker log check matches on.
step "submit"
out=$(post /submit "{\"code\":\"print('$RUN_ID')\",\"language\":\"python\"}" "$token")
[[ "$(head -1 <<<"$out")" == 200 ]] || fail "submit: $out"

step "worker received submission"
for _ in $(seq 1 10); do
  if docker compose logs worker 2>/dev/null | grep -q "$RUN_ID"; then
    echo "PASS"
    exit 0
  fi
  sleep 1
done
fail "worker never logged $RUN_ID (check: docker compose logs worker)"
