#!/usr/bin/env sh
# Launch smoke test (Day 90): checks a running site from the outside.
# It only reads pages; it creates no accounts and changes nothing.
#
#   sh scripts/smoke-test.sh https://your-domain.in
#   sh scripts/smoke-test.sh http://localhost:8000      (local production stack)
#
# Exits with status 1 if any check fails.
set -u
BASE=${1:-}
if [ -z "$BASE" ]; then
  echo "usage: sh scripts/smoke-test.sh <base-url>" >&2
  exit 2
fi
BASE=${BASE%/}
fails=0
pass() { echo "PASS  $1"; }
fail() { echo "FAIL  $1"; fails=$((fails + 1)); }

# status <path> -> HTTP status code ("000" if unreachable)
status() { curl -s -o /dev/null -w '%{http_code}' --max-time 15 "$BASE$1"; }

code=$(status /api/v1/health)
[ "$code" = 200 ] && pass "API health answers 200" || fail "API health returned $code"

body=$(curl -s --max-time 15 "$BASE/api/v1/ready" || true)
case "$body" in
  *'"status":"ok"'*) pass "API is ready (database reachable)" ;;
  *) fail "API readiness: ${body:-no answer}" ;;
esac

for page in / /login /register /privacy /terms /app/world /app/missions; do
  code=$(status "$page")
  [ "$code" = 200 ] && pass "page $page answers 200" || fail "page $page returned $code"
done

headers=$(curl -s -D - -o /dev/null --max-time 15 "$BASE/")
for h in x-content-type-options referrer-policy x-frame-options permissions-policy; do
  echo "$headers" | grep -qi "^$h:" && pass "header $h present" || fail "header $h missing"
done

case "$BASE" in
  https://*)
    plain="http://${BASE#https://}"
    code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 15 "$plain/")
    case "$code" in
      301|302|307|308) pass "plain http redirects to https ($code)" ;;
      *) fail "plain http returned $code; it should redirect to https" ;;
    esac
    ;;
  *) echo "SKIP  https checks (not an https address)" ;;
esac

# A bad sign-up must be refused politely (4xx), never crash (5xx).
code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 15 -X POST -H 'Content-Type: application/json' -d '{}' "$BASE/api/v1/auth/register")
case "$code" in
  4??) pass "empty sign-up refused with $code" ;;
  *) fail "empty sign-up returned $code (expected 4xx)" ;;
esac

# Unknown API paths answer 404 JSON, not the web app.
code=$(status /api/v1/does-not-exist)
[ "$code" = 404 ] && pass "unknown API path answers 404" || fail "unknown API path returned $code"

echo
if [ "$fails" -gt 0 ]; then
  echo "$fails check(s) failed."
  exit 1
fi
echo "All smoke checks passed."
