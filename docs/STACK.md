# Stack Conventions

## Go

- Module: `github.com/gabrielfu/refire`
- Minimum version: Go **1.26** (see `go.mod` and CI).
- Tests: standard `testing` package; run with `make test` / `go test ./...`.
- Formatting: `gofmt` (and `go vet` via `make lint` / golangci).

## TUI

- Framework: Bubble Tea v2 (`charm.land/bubbletea/v2`).
- Widgets/styles: Bubbles + Lip Gloss v2.
- Composition root: `tui.RootModel` in `tui/root.go`.
- Focus ids: `tui/views`. Message types: `tui/messages`.

## Persistence

- On-disk format: YAML request and history files.
- IDs: `matoous/go-nanoid` via helpers in `internal`.
- Pretty JSON responses: `tidwall/pretty`.

## Release

- Binaries: GoReleaser (`.goreleaser.yaml`).
- Makefile targets: `dry-release`, `release` (tagged).
