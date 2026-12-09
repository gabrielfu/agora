# Design Philosophy

Refire optimizes for fast local API prototyping inside a terminal.

- **Local-first:** Collections and history stay on the developer's machine.
- **Thin UI over clear domain types:** HTTP and storage logic belong in `internal`; Bubble Tea stays in `tui`.
- **Boring persistence:** YAML files and directories beat a hidden database for inspectability.
- **Small surface:** Prefer completing JSON request/response flows well over matching full Postman feature depth.

Non-negotiables for agents: `docs/design-docs/core-beliefs.md`.
