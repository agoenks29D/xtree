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

	b.walk(rootNode, 1)

	res := &Result{}
	var sb strings.Builder

	if b.opts.FilesOnly {
		b.collectFilesFlat(rootNode, res, &sb)
	} else {
		sb.WriteString(rootNode.Name + "/\n")
		b.renderNodes(rootNode.Children, "", res, &sb)
	}

	res.TreeText = sb.String()
	return res, nil
}

func (b *Builder) walk(parent *Node, currentLevel int) bool {
	if b.opts.MaxLevel > 0 && currentLevel > b.opts.MaxLevel {
		return false
	}

	entries, err := os.ReadDir(parent.FullPath)
	if err != nil {
		return false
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

		if b.engine.ShouldIgnore(relPath, name, isDir) {
			continue
		}

		if isDir {
			dirNode := &Node{
				Name:     name,
				RelPath:  relPath,
				FullPath: fullPath,
				IsDir:    true,
			}

			childHasMatch := b.walk(dirNode, currentLevel+1)

			// If pattern filter (-p) is active, prune directories with no matching files
			if len(b.opts.Patterns) > 0 && !childHasMatch {
				continue
			}

			parent.Children = append(parent.Children, dirNode)
			hasMatchedContent = true
		} else {
			if b.opts.DirsOnly {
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
			sb.WriteString(prefix + connector + node.Name + "/\n")
			b.renderNodes(node.Children, nextPrefix, res, sb)
		} else {
			res.FileCount++
			sb.WriteString(prefix + connector + node.Name + "\n")
			res.Files = append(res.Files, FileItem{
				RelPath:  filepath.ToSlash(node.RelPath),
				FullPath: node.FullPath,
			})
		}
	}
}

func (b *Builder) collectFilesFlat(node *Node, res *Result, sb *strings.Builder) {
	for _, child := range node.Children {
		if child.IsDir {
			b.collectFilesFlat(child, res, sb)
		} else {
			res.FileCount++
			slashRel := filepath.ToSlash(child.RelPath)
			sb.WriteString(slashRel + "\n")
			res.Files = append(res.Files, FileItem{
				RelPath:  slashRel,
				FullPath: child.FullPath,
			})
		}
	}
}