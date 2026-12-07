package filter

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	ignore "github.com/sabhiram/go-gitignore"
)

type Options struct {
	DirsOnly     bool
	FilesOnly    bool
	MaxLevel     int
	Patterns     []string
	Excludes     []string
	UseGitignore bool
	ShowAll      bool
	MaxFileSize  int64
}

type Engine struct {
	opts      Options
	rootDir   string
	gitIgnore *ignore.GitIgnore
}

var defaultExcludes = map[string]bool{
	".git":         true,
	"node_modules": true,
	".DS_Store":    true,
	"Thumbs.db":    true,
}

var binaryExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".ico": true, ".bmp": true, ".tiff": true, ".svg": false,
	".exe": true, ".dll": true, ".so": true, ".dylib": true, ".bin": true,
	".zip": true, ".tar": true, ".gz": true, ".7z": true, ".rar": true,
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".mp3": true, ".mp4": true, ".avi": true, ".mov": true, ".wav": true,
	".woff": true, ".woff2": true, ".ttf": true, ".eot": true,
	".sqlite": true, ".db": true,
}

func NewEngine(rootDir string, opts Options) *Engine {
	e := &Engine{
		opts:    opts,
		rootDir: rootDir,
	}

	if opts.UseGitignore {
		gitignorePath := filepath.Join(rootDir, ".gitignore")
		if _, err := os.Stat(gitignorePath); err == nil {
			if gi, err := ignore.CompileIgnoreFile(gitignorePath); err == nil {
				e.gitIgnore = gi
			}
		}
	}

	return e
}

// ShouldIgnore evaluates whether a file or directory must be excluded.
func (e *Engine) ShouldIgnore(relPath string, name string, isDir bool) bool {
	if !e.opts.ShowAll && defaultExcludes[name] {
		return true
	}

	slashPath := filepath.ToSlash(relPath)

	// Check -e (exclude) patterns
	for _, pattern := range e.opts.Excludes {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		if matched, _ := doublestar.Match(pattern, name); matched {
			return true
		}
		if matched, _ := doublestar.Match(pattern, slashPath); matched {
			return true
		}
		if isDir && strings.TrimSuffix(pattern, "/") == name {
			return true
		}
	}

	// Check .gitignore rules
	if e.gitIgnore != nil {
		checkPath := slashPath
		if isDir && !strings.HasSuffix(checkPath, "/") {
			checkPath += "/"
		}
		if e.gitIgnore.MatchesPath(checkPath) {
			return true
		}
	}

	return false
}

// MatchesIncludePattern checks whether a file matches the -p inclusion filter.
func (e *Engine) MatchesIncludePattern(relPath string, name string) bool {
	if len(e.opts.Patterns) == 0 {
		return true
	}

	slashPath := filepath.ToSlash(relPath)
	for _, pattern := range e.opts.Patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		if matched, _ := doublestar.Match(pattern, name); matched {
			return true
		}
		if matched, _ := doublestar.Match(pattern, slashPath); matched {
			return true
		}
	}

	return false
}

// IsBinaryFile checks extension heuristics and scans the first 512 bytes for null bytes.
func IsBinaryFile(fullPath string) (bool, error) {
	ext := strings.ToLower(filepath.Ext(fullPath))
	if isBin, exists := binaryExtensions[ext]; exists && isBin {
		return true, nil
	}

	f, err := os.Open(fullPath)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return false, err
	}

	if n == 0 {
		return false, nil
	}

	// Null byte detection reliably catches compiled binaries and media files
	if bytes.IndexByte(buf[:n], 0) != -1 {
		return true, nil
	}

	return false, nil
}