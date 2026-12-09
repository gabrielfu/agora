#!/usr/bin/env bash
# Ensure AGENTS.md / ARCHITECTURE.md point at files that exist.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

missing=0

check_exists() {
  local path="$1"
  if [[ ! -e "$path" ]]; then
    echo "MISSING: $path (linked from harness docs)"
    missing=1
  fi
}

echo "==> harness doc targets"

# Core harness files
check_exists "AGENTS.md"
check_exists "ARCHITECTURE.md"
check_exists "docs/architecture/LAYERS.md"
check_exists "docs/SECURITY.md"
check_exists "docs/STACK.md"
check_exists "docs/DESIGN.md"
check_exists "docs/PLANS.md"
check_exists "docs/QUALITY_SCORE.md"
check_exists "docs/guides/setup.md"
check_exists "docs/guides/testing.md"
check_exists "docs/design-docs/index.md"
check_exists "docs/design-docs/core-beliefs.md"
check_exists "docs/exec-plans/tech-debt-tracker.md"
check_exists "docs/golden-principles/IMPORTS.md"
check_exists "docs/golden-principles/PERSISTENCE.md"
check_exists "docs/golden-principles/TUI_MESSAGES.md"
check_exists "tests/architecture/boundary_test.go"
check_exists "tests/architecture/known-violations.json"
check_exists ".golangci.yml"

# Paths called out in AGENTS.md "Where to Look First"
check_exists "internal/workspace.go"
check_exists "internal/collection_store.go"
check_exists "internal/requests.go"
check_exists "internal/auth.go"
check_exists "tui/root.go"

if [[ "$missing" -ne 0 ]]; then
  echo "Doc link check failed."
  exit 1
fi

echo "Doc link check passed."
