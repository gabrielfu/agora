# Architecture

Refire is a single Go module: a terminal UI that edits local request collections and executes HTTP calls.

## Domains

| Package | Responsibility |
| --- | --- |
| `.` (`main`) | CLI args, open workspace stores, construct `tui.RootModel`, run Bubble Tea |
| `internal` | Workspaces, collections, request/history file stores, HTTP execution, auth shaping, status helpers |
| `tui` | Root model, focus/navigation, panes, dialogs, styles, view ids, request/dialog state |

## Dependency Direction

```
main → tui → internal → (stdlib + third-party)
         ↘─────────────→ internal
```

- `main` may import `tui` and `internal`.
- `tui` and its subpackages may import `internal` and other `tui/...` packages.
- `internal` may import only the standard library and third-party modules — never `tui` or `main`.

Enforcement: `docs/architecture/LAYERS.md`, `tests/architecture`, `.golangci.yml`.

## Runtime Data

Collections are not stored in the git checkout. They live under `$REFIRE_HOME/workspaces/<name>/collections/` (default home `$HOME/.refire`). A directory argument only *names* the workspace; Refire does not create a project-local data directory for normal use.
