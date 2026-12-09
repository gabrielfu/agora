#!/usr/bin/env bash
# Report-only architecture boundary scan (also covered by go test).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

echo "==> architecture boundaries"
go test ./tests/architecture
