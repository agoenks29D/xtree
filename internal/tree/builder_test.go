package tree
package tree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"xtree/internal/filter"
)

func createFile(t *testing.T, base string, rel string, content string) {
	t.Helper()
	full := filepath.Join(base, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
}

func TestBuilderDefaultDirsOnlyAndMaxLevel(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "main.go", "package main")
	createFile(t, root, "cmd/root.go", "package cmd")
	createFile(t, root, "cmd/sub/leaf.go", "package sub")

	bDefault := NewBuilder(root, filter.Options{ShowFiles: false})
	resDefault, err := bDefault.Build()
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if strings.Contains(resDefault.TreeText, "main.go") {
		t.Error("expected files to be hidden when ShowFiles is false")
	}
	if !strings.Contains(resDefault.TreeText, "sub/") {
		t.Error("expected nested directory sub/ to appear when MaxLevel is 0")
	}

	bLevel1 := NewBuilder(root, filter.Options{ShowFiles: true, MaxLevel: 1})
	resLevel1, err := bLevel1.Build()
	if err != nil {
		t.Fatalf("Build with MaxLevel=1 failed: %v", err)
	}
	if !strings.Contains(resLevel1.TreeText, "main.go") {
		t.Error("expected root file main.go at level 1")
	}
	if strings.Contains(resLevel1.TreeText, "root.go") {
		t.Error("expected cmd/root.go not to appear at MaxLevel 1")
	}
}

func TestBuilderPatternPrunesEmptyDirectories(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "empty_pkg/ignored.txt", "text")
	createFile(t, root, "matched_pkg/app.go", "package app")

	b := NewBuilder(root, filter.Options{
		ShowFiles: true,
		Patterns:  []string{"*.go"},
	})
	res, err := b.Build()
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if strings.Contains(res.TreeText, "empty_pkg/") {
		t.Error("expected empty_pkg/ to be pruned when no matching files exist")
	}
	if !strings.Contains(res.TreeText, "app.go") {
		t.Error("expected matched_pkg/app.go to be included")
	}
}