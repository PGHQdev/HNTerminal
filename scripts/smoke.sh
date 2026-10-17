#!/bin/sh
set -eu

: "${BASE_URL:?set BASE_URL to the deployed HTTPS origin}"
curl_args=""
if [ "${CURL_INSECURE:-0}" = "1" ]; then
	curl_args="-k"
fi
curl $curl_args -fsS "$BASE_URL/healthz" >/dev/null
curl $curl_args -fsS "$BASE_URL/readyz" >/dev/null
curl $curl_args -fsS "$BASE_URL/" >/dev/null
curl $curl_args -fsS "$BASE_URL/api/section/top" | grep -q '"id"'
curl $curl_args -fsS "$BASE_URL/api/section/ask" >/dev/null
curl $curl_args -fsS "$BASE_URL/api/section/jobs" >/dev/null
# Browser behavior is checked manually; frontend test suites are intentionally absent.
printf '%s\n' "HNTerminal smoke checks passed at $BASE_URL"
