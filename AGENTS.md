# Refire — Agent Orientation Map

> Terminal HTTP client (Bubble Tea TUI). Collections and history live under `$REFIRE_HOME` (default `$HOME/.refire`).

## Stack

| Layer | Tech |
| --- | --- |
| Language | Go 1.26+ |
| UI | Bubble Tea / Bubbles / Lip Gloss v2 (`charm.land/...`) |
| Persistence | YAML files on disk (`gopkg.in/yaml.v3`) |
| Release | GoReleaser (`.goreleaser.yaml`) |

## Architecture Layers

Dependency flows **downward only**. Never import upward.

```
main (wiring) → tui (UI) → internal (domain / HTTP / stores)
```

`internal` must not import `tui` or the root package. Details: `docs/architecture/LAYERS.md`.

## Key Conventions

- Keep domain and disk I/O in `internal`; keep Bubble Tea models in `tui`.
- Prefer message/cmd types in `tui/messages` over reaching into sibling panes.
- Use `REFIRE_HOME` scratch dirs in tests and local runs so real collections stay untouched.
- Patterns: `docs/golden-principles/`.

## Commands

```sh
go build -o refire .
REFIRE_HOME=/tmp/refire-dev ./refire
make test
make lint
make gc
```

## Documentation Map

```
ARCHITECTURE.md                 Top-level package map
docs/
├── architecture/LAYERS.md      Import rules + remediation
├── golden-principles/          DO/DON'T patterns
├── SECURITY.md                 Local secrets / auth threat model
├── STACK.md                    Go + Bubble Tea conventions
├── guides/                     Setup and testing
├── exec-plans/                 Active / completed work plans
└── design-docs/                Core beliefs + ADR index
```

## Where to Look First

| Task | Start here |
| --- | --- |
| Package map | `ARCHITECTURE.md` |
| Import rules | `docs/architecture/LAYERS.md` |
| Workspaces / storage | `internal/workspace.go`, `internal/collection_store.go` |
| HTTP + auth | `internal/requests.go`, `internal/auth.go` |
| TUI root / focus | `tui/root.go`, `tui/views`, `tui/messages` |
| Run / test locally | `docs/guides/setup.md`, `docs/guides/testing.md` |

## Constraints (Machine-Readable)

- MUST: Keep `internal` free of `tui` imports (enforced by `go test ./tests/architecture` and `make lint`).
- MUST NOT: Write collection data into the project directory; workspaces live under Refire home.
- MUST NOT: Commit real request auth secrets from a developer machine into the repo.
- PREFER: Extend existing pane/dialog patterns before adding new TUI packages.
- VERIFY: `make test && make lint && make gc` before opening a PR.
