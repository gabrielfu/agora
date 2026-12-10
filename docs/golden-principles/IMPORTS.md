# Imports

## Rule

Respect package layers: UI depends on domain, never the reverse.

## DO

```go
// tui may use internal types and stores.
import "github.com/gabrielfu/refire/internal"

func (m *RootModel) send(req internal.Request) { /* ... */ }
```

```go
// internal stays free of tui.
package internal

func (r Request) Execute(ctx context.Context) (*Response, error) { /* ... */ }
```

## DON'T

```go
// Bad: domain importing UI couples storage to Bubble Tea.
package internal

import "github.com/gabrielfu/refire/tui/messages"
```

## Exceptions

Test files under `tui` may import `internal` freely. Architecture tests under `tests/architecture` may read any path for scanning; they are not production layers.
