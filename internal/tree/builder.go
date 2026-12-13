package tree

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"xtree/internal/filter"
)

type FileItem struct {
	RelPath  string
	FullPath string
}

type Node struct {
	Name     string
	RelPath  string
	FullPath string
	IsDir    bool
	Children []*Node
}

type Result struct {
	TreeText  string
	Files     []FileItem
	DirCount  int
	FileCount int
}

type Builder struct {
	rootDir string
	opts    filter.Options
	engine  *filter.Engine
}

func NewBuilder(rootDir string, opts filter.Options) *Builder {
	return &Builder{
		rootDir: rootDir,
		opts:    opts,
		engine:  filter.NewEngine(rootDir, opts),
	}
}

func (b *Builder) Build() (*Result, error) {
	info, err := os.Stat(b.rootDir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", b.rootDir)
	}

	rootNode := &Node{
		Name:     filepath.Base(b.rootDir),
		RelPath:  ".",
		FullPath: b.rootDir,
		IsDir:    true,
	}

	var initialRules []filter.IgnoreRule
	if b.opts.UseGitignore {
		if rootRule := filter.LoadGitIgnoreFromDir(b.rootDir, "."); rootRule != nil {
			initialRules = append(initialRules, *rootRule)
		}
	}

	b.walk(rootNode, 1, initialRules)

	res := &Result{}
	var sb strings.Builder

	sb.WriteString("### Files Tree\n\n")
	sb.WriteString(rootNode.Name)
	sb.WriteString("/\n")
	b.renderNodes(rootNode.Children, "", res, &sb)

	res.TreeText = sb.String()
	return res, nil
}

func (b *Builder) walk(parent *Node, currentLevel int, parentRules []filter.IgnoreRule) bool {
	if b.opts.MaxLevel > 0 && currentLevel > b.opts.MaxLevel {
		return false
	}

	entries, err := os.ReadDir(parent.FullPath)
	if err != nil {
		return false
	}

	// Copy active rules so nested .gitignore rules do not leak into sibling branches
	activeRules := append([]filter.IgnoreRule(nil), parentRules...)
	if b.opts.UseGitignore && parent.RelPath != "." {
		if nestedRule := filter.LoadGitIgnoreFromDir(parent.FullPath, parent.RelPath); nestedRule != nil {
			activeRules = append(activeRules, *nestedRule)
		}
	}

	// Sort: directories first, then alphabetical
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	hasMatchedContent := false

	for _, entry := range entries {
		name := entry.Name()
		isDir := entry.IsDir()

		relPath := name
		if parent.RelPath != "." {
			relPath = filepath.Join(parent.RelPath, name)
		}
		fullPath := filepath.Join(parent.FullPath, name)

		if b.engine.ShouldIgnoreWithRules(relPath, name, isDir, activeRules) {
			continue
		}

		if isDir {
			dirNode := &Node{
				Name:     name,
				RelPath:  relPath,
				FullPath: fullPath,
				IsDir:    true,
			}

			childHasMatch := b.walk(dirNode, currentLevel+1, activeRules)

			// If pattern filter (-p) is active, prune directories with no matching files
			if len(b.opts.Patterns) > 0 && !childHasMatch {
				continue
			}

			parent.Children = append(parent.Children, dirNode)
			hasMatchedContent = true
		} else {
			if !b.opts.ShowFiles {
				continue
			}
			if !b.engine.MatchesIncludePattern(relPath, name) {
				continue
			}

			fileNode := &Node{
				Name:     name,
				RelPath:  relPath,
				FullPath: fullPath,
				IsDir:    false,
			}
			parent.Children = append(parent.Children, fileNode)
			hasMatchedContent = true
		}
	}

	return hasMatchedContent
}

func (b *Builder) renderNodes(nodes []*Node, prefix string, res *Result, sb *strings.Builder) {
	for i, node := range nodes {
		isLast := i == len(nodes)-1
		connector := "├── "
		nextPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			nextPrefix = prefix + "    "
		}

		if node.IsDir {
			res.DirCount++
			sb.WriteString(prefix)
			sb.WriteString(connector)
			sb.WriteString(node.Name)
			sb.WriteString("/\n")
			b.renderNodes(node.Children, nextPrefix, res, sb)
		} else {
			res.FileCount++
			sb.WriteString(prefix)
			sb.WriteString(connector)
			sb.WriteString(node.Name)
			sb.WriteString("\n")
			res.Files = append(res.Files, FileItem{
				RelPath:  filepath.ToSlash(node.RelPath),
				FullPath: node.FullPath,
			})
		}
	}
}
