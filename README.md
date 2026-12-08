### Refire - Terminal based API client

Refire is a simple and basic app that lets you build API requests on the terminal.
Inspired by [lazygit](https://github.com/jesseduffield/lazygit) and [Postman](https://www.postman.com).
Powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea).

This tool is intended for backend developers who are prototyping API servers and want to
quickly and repeatedly test out their endpoints, without ever leaving their terminal or IDE.

If you need a more robust and full feature API client, you may want to use
something like Postman or Bruno.

All data are saved locally in your machine.

https://github.com/user-attachments/assets/a70e0878-d1b4-4977-8043-249830afb623

### Installation

#### Binary Release

For Windows, MacOS and Linux, you can download from [GitHub release page](https://github.com/gabrielfu/refire/releases)

#### Install from Source

```shell
go install github.com/gabrielfu/refire@latest
```

### Usage

Run `refire` anywhere. Collections are stored under `$HOME/.refire`, in one subdirectory per workspace. `refire` with no arguments opens the default workspace:

```shell
refire
```

```text
~/.refire/workspaces/default/collections/
```

Each request keeps its recent responses in that collection's `history` directory, next to `requests`.

Pass a directory to open a separate workspace for that project. The directory only selects the workspace. Refire does not create a directory inside it.

```shell
# workspace for the current directory
refire .

# workspace for another project
refire /another/project
```

Project workspaces are a single directory. Each `/` in the absolute path is written as `--`:

```text
~/.refire/workspaces/--home--user--code--my-api/collections/
```

`refire .` and `refire /another/project` open the same workspace when `.` is that project. Moving or renaming the project starts a fresh workspace, because the path is the workspace name. The previous directory stays under `workspaces/` and can be renamed to match the new path.

Set `REFIRE_HOME` to keep every workspace somewhere other than `$HOME/.refire`:

```shell
REFIRE_HOME=/tmp/refire-dev refire
REFIRE_HOME=/tmp/refire-dev refire .
```

Collections saved by an older version directly in that home directory's `collections` folder, or in a project `.refire` directory, are moved into the matching workspace the next time that workspace is opened. An empty project `.refire` directory is removed. Other files left in that directory are left in place.

### Development

Go 1.26 or newer is required. From the repository root, build a binary next to the source and run that file. This uses the code in your checkout, not a binary installed with `go install`.

```shell
go build -o refire .
./refire
```

On Windows the output file is `refire.exe`. Run `refire.exe`.

The binary uses the same data paths as a release build. `./refire` reads and writes `$HOME/.refire/workspaces/default`. Point `REFIRE_HOME` at a scratch directory when you want that data kept away from your real collections:

```shell
REFIRE_HOME=/tmp/refire-dev ./refire
REFIRE_HOME=/tmp/refire-dev ./refire .
```

Run the test suite with:

```shell
make test
```

### Features

- [X] Send HTTP requests (only JSON body supported)
- [X] Multiple collections
- [X] All data saved locally
- [X] Response history
- [X] Authentication helper
    - No auth
    - API key as a header or query parameter
    - Basic auth
    - Bearer token
- [X] Support Linux, MacOS and Windows

#### Coming Soon

- [ ] Environments
- [ ] Request timeout
- [ ] File upload
- [ ] Non JSON body
- [ ] Authentication helper
    - OAuth 2.0
