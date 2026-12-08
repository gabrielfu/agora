### Agora - Terminal based API client

Agora is a simple and basic app that lets you build API requests on the terminal. 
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

For Windows, MacOS and Linux, you can download from [GitHub release page](https://github.com/gabrielfu/agora/releases)

#### Install from Source

```shell
go install github.com/gabrielfu/agora
```

### Usage

Run `agora` anywhere. Collections are stored under `$HOME/.agora`, in one subdirectory per workspace. `agora` with no arguments opens the default workspace:

```shell
agora
```

```text
~/.agora/workspaces/default/collections/
```

Each request keeps its recent responses in that collection's `history` directory, next to `requests`.

Pass a directory to open a separate workspace for that project. The directory only selects the workspace. Agora does not create a `.agora` directory inside it.

```shell
# workspace for the current directory
agora .

# workspace for another project
agora /another/project
```

Project workspaces are a single directory. Each `/` in the absolute path is written as `--`:

```text
~/.agora/workspaces/--home--user--code--my-api/collections/
```

`agora .` and `agora /another/project` open the same workspace when `.` is that project. Moving or renaming the project starts a fresh workspace, because the path is the workspace name. The previous directory stays under `workspaces/` and can be renamed to match the new path.

Set `AGORA_HOME` to keep every workspace somewhere other than `$HOME/.agora`:

```shell
AGORA_HOME=/tmp/agora-dev agora
AGORA_HOME=/tmp/agora-dev agora .
```

Collections saved by an older version in `~/.agora/collections`, or in a project `.agora` directory, are moved into the matching workspace the next time that workspace is opened. An empty project `.agora` directory is removed. Other files left in that directory are left in place.

### Development

Go 1.26 or newer is required. From the repository root, build a binary next to the source and run that file. This uses the code in your checkout, not a binary installed with `go install`.

```shell
go build -o agora .
./agora
```

On Windows the output file is `agora.exe`. Run `agora.exe`.

The binary uses the same data paths as a release build. `./agora` reads and writes `$HOME/.agora/workspaces/default`. Point `AGORA_HOME` at a scratch directory when you want that data kept away from your real collections:

```shell
AGORA_HOME=/tmp/agora-dev ./agora
AGORA_HOME=/tmp/agora-dev ./agora .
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
- [X] Support Linux, MacOS and Windows

#### Coming Soon

- [ ] Authentication helper (no auth, API key as a header or query parameter, basic auth, bearer token)
- [ ] Environments
- [ ] Request timeout
- [ ] File upload
- [ ] Non JSON body
