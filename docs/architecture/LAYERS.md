# Layer Rules

## Layers

| Layer | Paths | May import |
| --- | --- | --- |
| `main` | `main.go` (package `main`) | `tui`, `internal`, stdlib, third-party |
| `tui` | `tui/**` | `internal`, other `tui/...`, stdlib, third-party |
| `internal` | `internal/**` | stdlib, third-party only |

## Forbidden

| From | To | Why |
| --- | --- | --- |
| `internal` | `github.com/gabrielfu/refire/tui...` | Domain/storage must stay UI-agnostic |
| `internal` | package `main` | No upward dependency on the binary entrypoint |
| `tui` | package `main` | UI must not import the binary package |

## Remediation

If a check fails with:

```text
VIOLATION: {file}:{line} imports {target} — {from_layer} cannot import {to_layer}. See docs/architecture/LAYERS.md
```

1. Move shared types or helpers into `internal` (or a small pure helper already there).
2. Keep Bubble Tea `Msg` / `Cmd` / model code under `tui`.
3. Have `main` wire stores into `tui.NewRootModel` instead of reaching the other way.
4. Re-run `go test ./tests/architecture` and `make lint`.
5. If you fixed a listed legacy breach, remove its entry from `tests/architecture/known-violations.json` (the list may only shrink).
