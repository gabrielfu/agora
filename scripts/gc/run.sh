#!/usr/bin/env bash
# Garbage collection entrypoint — read-only scans.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

status=0

run() {
  local script="$1"
  if ! bash "$script"; then
    status=1
  fi
}

run "$root/scripts/gc/check_boundaries.sh"
run "$root/scripts/gc/check_doc_links.sh"
run "$root/scripts/gc/check_doc_freshness.sh"

if [[ "$status" -ne 0 ]]; then
  echo "GC found issues."
  exit 1
fi

echo "GC clean."
