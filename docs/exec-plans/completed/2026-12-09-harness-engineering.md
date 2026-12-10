# ExecPlan: Harness engineering bootstrap

**Status:** completed  
**Date:** 2026-12-09

## Goal

Make the repository agent-ready with OpenAI-style harness engineering: short `AGENTS.md`, `docs/` system of record, mechanical layer enforcement, lint/CI, and report-only GC.

## Done when

- [x] `AGENTS.md` + `ARCHITECTURE.md` + `docs/architecture/LAYERS.md`
- [x] Golden principles, security, guides, design/plan scaffolds
- [x] Architecture boundary test with known-violations ratchet
- [x] golangci depguard + Makefile/CI/GC wiring

## Decisions

- Layer model kept to three packages (`main` / `tui` / `internal`) matching actual imports.
- Skipped pre-commit hooks; CI remains the authoritative gate.
