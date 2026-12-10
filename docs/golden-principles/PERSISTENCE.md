# Persistence

## Rule

All durable collection data goes under Refire home workspaces, never into the caller's project tree as the primary store.

## DO

```go
home, err := RefireHome() // honors REFIRE_HOME, else $HOME/.refire
store, err := OpenWorkspace(project) // project only names the workspace
```

```sh
# Local/dev isolation
REFIRE_HOME=/tmp/refire-dev ./refire .
```

## DON'T

```go
// Bad: writing collections next to the user's source tree as the main store.
os.WriteFile(filepath.Join(project, "collections", name), data, 0o644)
```

## Exceptions

Legacy migration may *read* an old project `.refire` or home-level `collections` folder and relocate into the workspace layout (`internal/workspace.go`). Do not add new write paths outside the workspace root.
