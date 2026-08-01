#!/bin/sh
set -eu

target="${1:-.}"
usage="$(df -P "$target" | awk 'NR==2 {gsub(/%/,"",$5); print $5}')"
if [ "$usage" -ge 90 ]; then
  printf '%s\n' "disk usage ${usage}% is above the 90% failure threshold" >&2
  exit 1
fi
if [ "$usage" -ge 80 ]; then
  printf '%s\n' "warning: disk usage is ${usage}%" >&2
fi
