#!/bin/sh
set -eu

: "${BASE_URL:?set BASE_URL to the deployed HTTPS origin}"
curl_args=""
if [ "${CURL_INSECURE:-0}" = "1" ]; then
	curl_args="-k"
fi
curl $curl_args -fsS "$BASE_URL/healthz" >/dev/null
curl $curl_args -fsS "$BASE_URL/api/section/top" | grep -q '"id"'
curl $curl_args -fsS "$BASE_URL/api/section/ask" >/dev/null
curl $curl_args -fsS "$BASE_URL/api/section/jobs" >/dev/null
# Only production-safe checks run against the deployed origin: the fixture-based
# suites rely on page.route mocks, which the production service worker bypasses —
# they see real data and fail on fixture expectations. Fixture suites stay local.
(cd "$(dirname "$0")/../web" && BASE_URL="$BASE_URL" HTTPS_SMOKE_URL="${HTTPS_SMOKE_URL:-}" bunx playwright test tests/smoke-production.spec.ts)
printf '%s\n' "HNTerminal smoke checks passed at $BASE_URL"
