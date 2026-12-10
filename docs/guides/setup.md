# Setup Guide

## Prerequisites

- Go 1.26 or newer
- A terminal that supports the Bubble Tea UI

## Build from this checkout

```sh
go build -o refire .
```

On Windows, build `refire.exe` and run that file.

## Run without touching real collections

```sh
REFIRE_HOME=/tmp/refire-dev ./refire
REFIRE_HOME=/tmp/refire-dev ./refire .
```

`refire` with no arguments opens the default workspace. A directory argument only selects the workspace name; data still lives under Refire home.

## Agent / harness checks

```sh
make test
make lint
make gc
```

See `docs/guides/testing.md` for test details.
