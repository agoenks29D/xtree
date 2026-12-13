# Changelog

All notable changes to **xtree** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.0] - 2026-12-13

### Added
- **Nested `.gitignore` Support:** Loads `.gitignore` files per directory during tree traversal and evaluates patterns relative to each rule's directory while isolating sibling branches.
- **Nested `.gitignore` Unit Tests:** Added test coverage in `internal/filter` and `internal/tree` for multi-level and sibling-isolated `.gitignore` rules.

## [1.0.1] - 2026-12-13

### Changed
- **String Builder Optimization:** Avoided intermediate string concatenation inside `strings.Builder.WriteString` during tree rendering.

### Added
- **Baseline Unit Tests & CI/CD Workflows:** Added unit tests for `filter` and `tree` packages along with automated GitHub Actions CI and multi-platform release asset builds.

## [1.0.0] - 2026-12-08

### Added
- **Directories-First Tree View:** Displays directory hierarchy by default, with `-f` (`--files`) to include files in the output.
- **Depth Limiting (`-l`, `--level`):** Restrict directory traversal to a specified depth level.
- **Glob Pattern Inclusion (`-p`, `--pattern`):** Filter output by comma-separated file patterns (e.g., `*.go,*.md`) while automatically pruning empty parent directories.
- **Flexible Exclusion Rules (`-e`, `--exclude` & `.gitignore`):** Automatically excludes paths matching `.gitignore` rules and default noise folders (`.git`, `node_modules`, `.DS_Store`, `Thumbs.db`), with `--no-gitignore` and `-a` (`--all`) overrides.
- **Markdown Content Bundling (`-c`, `--content`):** Outputs readable file contents in fenced Markdown code blocks directly beneath the directory tree.
- **One-Command Clipboard Copy (`-cc`):** Copies the generated directory tree and readable file contents directly to the system clipboard.
- **Binary & File Size Safeguards (`--max-size`):** Automatically skips binary files (via extension heuristics and null-byte detection) and files exceeding the size threshold (default `1024 KB`).
- **Cross-Platform Static Binaries:** Zero-CGO build support for Windows, Linux, and macOS (`amd64` and `arm64`).