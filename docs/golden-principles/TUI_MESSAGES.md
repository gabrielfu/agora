# TUI Messages

## Rule

Cross-pane actions flow through `tui/messages` cmds/msgs (and root `Update`), not by calling sibling pane methods.

## DO

```go
return m, messages.ExecuteRequestCmd
// or
return m, messages.UpdateRequestCmd(func(r *internal.Request) { r.Method = "POST" })
```

## DON'T

```go
// Bad: pane reaching into another pane's unexported state.
m.requestPane.secretField = "..."
```

## Exceptions

`tui/root.go` owns wiring (stores, focus, exec generation) and may coordinate panes directly as the composition root.
