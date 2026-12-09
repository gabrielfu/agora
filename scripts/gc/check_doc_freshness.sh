#!/usr/bin/env bash
# Warn when docs/ is stale relative to recent code changes (report-only soft signal).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

echo "==> doc freshness (informational)"

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "Not a git checkout; skipping freshness check."
  exit 0
fi

# Compare latest commit touching docs vs latest commit touching Go sources.
docs_touch="$(git log -1 --format=%ct -- docs AGENTS.md ARCHITECTURE.md 2>/dev/null || true)"
code_touch="$(git log -1 --format=%ct -- '*.go' go.mod 2>/dev/null || true)"

if [[ -z "${docs_touch}" || -z "${code_touch}" ]]; then
  echo "Insufficient git history for freshness comparison."
  exit 0
fi

# 30 days in seconds
window=$((30 * 24 * 60 * 60))
now="$(date +%s)"

if (( code_touch > docs_touch && (now - docs_touch) > window && (code_touch - docs_touch) > window )); then
  echo "WARN: Go sources changed more recently than harness docs, and docs are >30 days behind."
  echo "      Consider updating docs/architecture or golden-principles if behavior drifted."
  # Soft signal: do not fail GC solely on freshness.
fi

echo "Freshness check complete."
