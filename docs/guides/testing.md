# Testing Guide

## Unit / package tests

```sh
make test
# or
go test ./...
```

Coverage:

```sh
make test-cov
```

## Architecture boundaries

```sh
go test ./tests/architecture
```

Failures point at `docs/architecture/LAYERS.md`. The known-violation list in `tests/architecture/known-violations.json` is a ratchet: entries may only be removed.

## Isolation

Prefer setting `REFIRE_HOME` to a temp directory in tests that touch workspaces so developer collections are never used.

## Lint

```sh
make lint
```

Requires `golangci-lint` on `PATH` (CI installs it). Rules live in `.golangci.yml`.
