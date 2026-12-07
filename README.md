# xtree

**xtree** is a fast, cross-platform command-line utility written in Go that generates clean directory trees and bundles readable source file contents for documentation or LLM/AI context sharing.

## Features

- **Directories-First by Default:** Displays the directory hierarchy cleanly out of the box, with `-f` (`--files`) to include files.
- **Structured Markdown Output:** Formats directory trees and bundled file contents cleanly for easy pasting into documentation or AI prompts.
- **Depth Limiting:** Restrict directory traversal to a specific depth (`-l`).
- **Flexible Filtering:** Include files using glob patterns (`-p`), exclude paths (`-e`), and automatically respect `.gitignore` rules.
- **Content Bundling:** Output readable file contents in Markdown code blocks directly below the directory tree (`-c`).
- **One-Command Clipboard Copy:** Copy the directory tree and readable file contents straight to your system clipboard (`-cc`) while automatically skipping binary files (images, executables, archives, etc.) and oversized files.
- **Zero-Dependency Static Binary:** Compiles to a single standalone executable for Windows, Linux, and macOS.

## Installation & Build

### Prerequisites

- Go 1.22 or higher

### Build from Source

Clone the repository and download the dependencies:

```bash
go mod tidy
```

Build for your current operating system:

```bash
# Windows
go build -ldflags="-s -w" -o xtree.exe .

# Linux / macOS
go build -ldflags="-s -w" -o xtree .
```

### Cross-Compilation (`CGO_ENABLED=0`)

```bash
# Windows (64-bit)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/xtree-windows-amd64.exe .

# Linux (64-bit)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/xtree-linux-amd64 .

# macOS (Intel & Apple Silicon)
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/xtree-darwin-amd64 .
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/xtree-darwin-arm64 .
```

> **Linux Clipboard Note:** To use the `-cc` flag on Linux, `xclip` or `xsel` typically needs to be installed on your system.

## Usage

```bash
xtree [directory] [flags]
```

If `[directory]` is omitted, `xtree` runs in the current working directory (`.`).

### Flags

| Flag | Long Flag | Default | Description |
| :--- | :--- | :--- | :--- |
| `-f` | `--files` | `false` | Include files in the tree (default displays directories only). Automatically enabled when using `-c`, `-cc`, or `-p`. |
| `-l <int>` | `--level <int>` | `0` (unlimited) | Descend only `<int>` directories deep (`-l 1` shows root entries only). |
| `-p <glob>` | `--pattern <glob>` | `""` | Include only files matching comma-separated glob patterns (e.g., `"*.go,*.md"`). Empty parent folders are automatically pruned. |
| `-e <glob>` | `--exclude <glob>` | `""` | Exclude files or directories matching comma-separated patterns (e.g., `"dist,*.log"`). |
| | `--no-gitignore` | `false` | Disable automatic exclusion of paths listed in `.gitignore`. |
| `-c` | `--content` | `false` | Print readable file contents in Markdown code blocks below the tree. |
| `-cc` | `--cc` | `false` | Copy the directory tree and readable file contents to the system clipboard. |
| `-a` | `--all` | `false` | Include default ignored entries (`.git`, `node_modules`, `.DS_Store`, `Thumbs.db`). |
| | `--max-size <KB>` | `1024` | Maximum file size in KB to read when `-c` or `-cc` is active. |
| `-h` | `--help` | `false` | Display help information. |

## Examples

**Display directories only (default):**
```bash
xtree
```

**Display both directories and files:**
```bash
xtree -f
```

**Limit depth to 2 levels with files included:**
```bash
xtree -f -l 2
```

**Filter by specific file extensions:**
```bash
xtree -p "*.go,go.mod"
```

**Exclude specific directories and file patterns:**
```bash
xtree -f -e "dist,vendor,*.tmp"
```

**Print the directory tree along with file contents:**
```bash
xtree -c
```

**Copy the directory tree and file contents to the clipboard:**
```bash
xtree -cc
```

## Example Output (`xtree -c`)

```markdown
### Files Tree

xtree/
├── cmd/
│   └── root.go
├── internal/
│   ├── filter/
│   │   └── filter.go
│   ├── output/
│   │   └── formatter.go
│   └── tree/
│       └── builder.go
├── go.mod
└── main.go

4 directories, 6 files

---

### main.go

```go
package main

import (
	"fmt"
	"os"

	"xtree/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

## Binary & Size Safeguards

When using `-c` or `-cc`, `xtree` protects your terminal and clipboard from unreadable output:
- **Binary Detection:** Common binary extensions (images, executables, archives, documents, media, fonts, databases) and files containing null bytes (`0x00`) in their first 512 bytes are skipped with `> [Binary file skipped]`.
- **Size Threshold:** Files larger than `--max-size` (default `1024 KB`) are skipped with a size notice.