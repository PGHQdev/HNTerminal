#!/bin/sh
set -eu

BASE_URL="${BASE_URL:-http://localhost:8080}"
curl_args=""
if [ "${CURL_INSECURE:-0}" = "1" ] || printf '%s' "$BASE_URL" | grep -q '^https://'; then
	curl_args="-k"
fi
curl $curl_args -fsS "$BASE_URL/healthz" >/dev/null
curl $curl_args -fsS "$BASE_URL/api/section/top" | grep -q '"id"'
curl $curl_args -fsS "$BASE_URL/api/section/ask" >/dev/null
curl $curl_args -fsS "$BASE_URL/api/section/jobs" >/dev/null
(cd "$(dirname "$0")/../web" && BASE_URL="$BASE_URL" HTTPS_SMOKE_URL="${HTTPS_SMOKE_URL:-}" bunx playwright test)
printf '%s\n' "HNTerminal smoke checks passed at $BASE_URL"
