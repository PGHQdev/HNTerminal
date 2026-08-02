#!/usr/bin/env bash
# Run through the GitHub push trigger. Verification, builds, smoke checks, and
# deployment all execute in the VPS checkout.
set -Eeuo pipefail

sha="${1:?usage: deploy-host.sh COMMIT_SHA}"
if ! [[ "$sha" =~ ^[0-9a-f]{40}$ ]]; then
  printf 'invalid commit SHA: %s\n' "$sha" >&2
  exit 2
fi

project_dir="$(cd "$(dirname "$0")/.." && pwd)"
static_root="${HNTERMINAL_STATIC_ROOT:-/srv/hnterminal}"
release_dir="$static_root/releases/$sha"
compose=(docker compose -p hnterminal -f "$project_dir/docker-compose.yml")

cd "$project_dir"
# This file is host-managed and contains no GitHub-supplied values.
if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi
: "${HNTERMINAL_PUBLIC_URL:?set HNTERMINAL_PUBLIC_URL in the host .env}"

git fetch --quiet origin main
git cat-file -e "$sha^{commit}"
git merge-base --is-ancestor "$sha" origin/main
git checkout --detach --quiet "$sha"

# The VPS is the complete CI runner for this project.
make verify
"${compose[@]}" build backend
"${compose[@]}" up -d --remove-orphans

# Do not publish the frontend until the matching backend is ready.
for _ in $(seq 1 90); do
  if "${compose[@]}" exec -T backend /hnterminal healthcheck; then
    break
  fi
  sleep 1
done
"${compose[@]}" exec -T backend /hnterminal healthcheck

# Readiness requires a successful all-section poll. Check through the edge so
# this also verifies its network route before publishing the matching SPA.
# The window must exceed a cold full-depth poll: measured 107s on the
# 2026-08-02 deploy (plus embed-model load and container start), so 90s was
# insufficient; 300s covers it with margin.
for _ in $(seq 1 300); do
  if curl --fail --silent --show-error "$HNTERMINAL_PUBLIC_URL/readyz" >/dev/null; then
    break
  fi
  sleep 1
done
curl --fail --silent --show-error "$HNTERMINAL_PUBLIC_URL/readyz" >/dev/null

# Publish the Vite output atomically after the backend is healthy and ready.
mkdir -p "$static_root/releases"
tmp_dir="$(mktemp -d "$static_root/.release.XXXXXXXX")"
trap 'rm -rf "$tmp_dir"' EXIT
cp -a web/dist/. "$tmp_dir/"
test -f "$tmp_dir/index.html"
rm -rf "$release_dir"
mv "$tmp_dir" "$release_dir"
trap - EXIT
ln -s "releases/$sha" "$static_root/.current-$sha"
mv -Tf "$static_root/.current-$sha" "$static_root/current"

# Exercise the public deployment, including the Playwright browser smoke test.
BASE_URL="$HNTERMINAL_PUBLIC_URL" HTTPS_SMOKE_URL="$HNTERMINAL_PUBLIC_URL" make smoke

printf 'deployed %s\n' "$sha"
