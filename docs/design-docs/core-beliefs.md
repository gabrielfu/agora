# Core Beliefs

1. **Agents get a map, not a manual.** `AGENTS.md` stays short; detail lives under `docs/`.
2. **Layers are enforced in code.** Import rules in markdown are backed by `tests/architecture` and lint.
3. **UI never owns persistence.** File stores and HTTP execution stay in `internal`.
4. **User data stays local.** Workspaces live under Refire home; tests use disposable homes.
5. **Prefer inspectable files.** YAML on disk over opaque caches for collections and history.
6. **Roadmap features wait for real need.** Environments, OAuth, non-JSON bodies land with plans, not drive-by stubs.
