# Rummage

A powerful, feature-rich command-line file manager written in Go.

## Features

- **File Operations**: Create, delete, copy, move, and rename files and folders.
- **Tree Visualization**: View directory structure with the `tree` command.
- **Content Search**: Search for files by name or search *inside* file contents.
- **Interactive Mode**: Navigate your filesystem with a terminal UI (TUI).
- **File Hashing**: Calculate MD5, SHA1, and SHA256 checksums.
- **Compression**: Compress and extract files (zip).

## Installation

You need [Go](https://go.dev/dl/).

```bash
go install github.com/ooizhenyi/rummage@latest
```

Or build it from source:

```bash
git clone https://github.com/ooizhenyi/rummage.git
cd rummage
go build -o rummage .
```

## Usage

Run the tool using `rummage` or `go run main.go`.

### Basic Commands

| Command | Usage | Description |
|---------|-------|-------------|
| `cf` | `cf [name]` | Create a folder |
| `dlt` | `dlt [name]` | Delete a file or folder |
| `copyfile` | `copyfile [src] [dst]` | Copy a file |
| `mv` | `mv [src] [dst]` | Move a file or folder |
| `rename` | `rename [old] [new]` | Rename a file or folder |
| `ls` | `ls [folder]` | List files in a folder (current one by default) |
| `ppt` | `ppt [folder]` | View folder properties |

### Advanced Features

#### Tree View
Visualize the directory structure recursively.
```bash
rummage tree .
rummage tree . --depth 2
```

#### Search
Search for files by name or content.
```bash
# Search by filename
rummage search "config"

# Search by content
rummage search "TODO" --content
```

#### Interactive Mode
Launch the Terminal User Interface (TUI) to browse files.
```bash
rummage interactive
```
Use arrow keys to navigate, Enter to open folders, and Backspace to go up.

#### File Hashing
Verify file integrity.
```bash
rummage hash myfile.zip
rummage hash myfile.zip --algo md5
```

## Development

Run tests:
```bash
go test ./...
```