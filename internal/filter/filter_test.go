package filter

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempFile(t *testing.T, rel string, content string) string {
	t.Helper()
	fullPath := filepath.Join(t.TempDir(), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write file failed: %v", err)
	}
	return fullPath
}

func writeFileInDir(t *testing.T, dir string, rel string, content string) {
	t.Helper()
	fullPath := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write file failed: %v", err)
	}
}

func TestShouldIgnoreDefaultAndGitignore(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.log\nbuild/\n"), 0o644); err != nil {
		t.Fatalf("write .gitignore failed: %v", err)
	}

	engDefault := NewEngine(root, Options{UseGitignore: true, ShowAll: false})
	if !engDefault.ShouldIgnore(".git", ".git", true) {
		t.Error("expected .git to be ignored by default when ShowAll is false")
	}
	if !engDefault.ShouldIgnore("debug.log", "debug.log", false) {
		t.Error("expected *.log to be ignored via .gitignore")
	}
	if !engDefault.ShouldIgnore("build", "build", true) {
		t.Error("expected build/ directory to be ignored via .gitignore")
	}
	if engDefault.ShouldIgnore("main.go", "main.go", false) {
		t.Error("expected main.go not to be ignored")
	}

	engNoGitignore := NewEngine(root, Options{UseGitignore: false, ShowAll: false})
	if engNoGitignore.ShouldIgnore("debug.log", "debug.log", false) {
		t.Error("expected debug.log not to be ignored when UseGitignore is false")
	}

	engShowAll := NewEngine(root, Options{UseGitignore: true, ShowAll: true})
	if engShowAll.ShouldIgnore(".git", ".git", true) {
		t.Error("expected .git not to be ignored when ShowAll is true")
	}
}

func TestShouldIgnoreExcludePatterns(t *testing.T) {
	root := t.TempDir()
	eng := NewEngine(root, Options{
		Excludes: []string{"vendor", "*.tmp"},
	})

	if !eng.ShouldIgnore("vendor", "vendor", true) {
		t.Error("expected vendor directory to be excluded")
	}
	if !eng.ShouldIgnore("cache/temp.tmp", "temp.tmp", false) {
		t.Error("expected *.tmp file to be excluded")
	}
	if eng.ShouldIgnore("cmd/root.go", "root.go", false) {
		t.Error("expected cmd/root.go not to be excluded")
	}
}

func TestMatchesIncludePattern(t *testing.T) {
	root := t.TempDir()
	eng := NewEngine(root, Options{
		Patterns: []string{"*.go", "*.md"},
	})

	if !eng.MatchesIncludePattern("main.go", "main.go") {
		t.Error("expected main.go to match *.go")
	}
	if !eng.MatchesIncludePattern("README.md", "README.md") {
		t.Error("expected README.md to match *.md")
	}
	if eng.MatchesIncludePattern("config.json", "config.json") {
		t.Error("expected config.json not to match patterns")
	}
}

func TestIsBinaryFile(t *testing.T) {
	textFile := writeTempFile(t, "hello.txt", "halo dunia\nbaris kedua\n")
	isBin, err := IsBinaryFile(textFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isBin {
		t.Error("expected hello.txt to be detected as text")
	}

	extBinFile := writeTempFile(t, "archive.zip", "not really a zip")
	isBin, err = IsBinaryFile(extBinFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isBin {
		t.Error("expected .zip extension to be detected as binary")
	}

	nullByteFile := writeTempFile(t, "blob.dat", "abc\x00def")
	isBin, err = IsBinaryFile(nullByteFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isBin {
		t.Error("expected file with null byte to be detected as binary")
	}
}

func TestNestedGitIgnoreWithRules(t *testing.T) {
	root := t.TempDir()

	writeFileInDir(t, root, ".gitignore", "*.log\n")
	writeFileInDir(t, root, "apps/web/.gitignore", "dist/\n*.local\n")

	writeFileInDir(t, root, "app.log", "log")
	writeFileInDir(t, root, "main.go", "package main")
	writeFileInDir(t, root, "apps/web/dist/bundle.js", "js")
	writeFileInDir(t, root, "apps/web/app.local", "secret")
	writeFileInDir(t, root, "apps/web/index.html", "<h1>Hi</h1>")
	writeFileInDir(t, root, "apps/api/app.local", "api-config")
	writeFileInDir(t, root, "apps/api/server.go", "package api")

	rootRule := LoadGitIgnoreFromDir(root, ".")
	if rootRule == nil {
		t.Fatal("expected root .gitignore rule to be loaded")
	}

	webRule := LoadGitIgnoreFromDir(filepath.Join(root, "apps", "web"), "apps/web")
	if webRule == nil {
		t.Fatal("expected nested apps/web/.gitignore rule to be loaded")
	}

	eng := NewEngine(root, Options{
		ShowFiles:    true,
		UseGitignore: true,
	})

	webRules := []IgnoreRule{*rootRule, *webRule}
	apiRules := []IgnoreRule{*rootRule}

	if !eng.ShouldIgnoreWithRules("app.log", "app.log", false, []IgnoreRule{*rootRule}) {
		t.Error("expected root log to be ignored by root .gitignore")
	}
	if !eng.ShouldIgnoreWithRules("apps/web/dist", "dist", true, webRules) {
		t.Error("expected apps/web/dist to be ignored by nested .gitignore")
	}
	if !eng.ShouldIgnoreWithRules("apps/web/app.local", "app.local", false, webRules) {
		t.Error("expected apps/web/app.local to be ignored by nested .gitignore")
	}
	if eng.ShouldIgnoreWithRules("apps/web/index.html", "index.html", false, webRules) {
		t.Error("expected apps/web/index.html to be kept")
	}
	if eng.ShouldIgnoreWithRules("apps/api/app.local", "app.local", false, apiRules) {
		t.Error("expected sibling apps/api/app.local not to be affected by apps/web/.gitignore")
	}
}
