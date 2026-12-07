package output

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"xtree/internal/filter"
	"xtree/internal/tree"
)

type RenderOptions struct {
	ShowContent bool
	CopyContent bool
	MaxFileSize int64
}

func Render(res *tree.Result, opts RenderOptions) error {
	summary := fmt.Sprintf("\n%d directories, %d files\n", res.DirCount, res.FileCount)
	treeOutput := res.TreeText + summary

	var fullContentOutput string
	if opts.ShowContent || opts.CopyContent {
		fullContentOutput = buildContentSection(res, opts.MaxFileSize)
	}

	// Print to terminal
	if opts.ShowContent {
		fmt.Print(fullContentOutput)
	} else {
		fmt.Print(treeOutput)
	}

	// Copy to clipboard when -cc is passed
	if opts.CopyContent {
		target := fullContentOutput
		if err := clipboard.WriteAll(target); err != nil {
			return fmt.Errorf("failed to copy to clipboard: %w", err)
		}
		fmt.Println("✔ Copied tree and readable file contents to clipboard.")
	}

	return nil
}

func buildContentSection(res *tree.Result, maxSize int64) string {
	var sb strings.Builder
	sb.WriteString(res.TreeText)
	sb.WriteString(fmt.Sprintf("\n%d directories, %d files\n", res.DirCount, res.FileCount))

	if len(res.Files) == 0 {
		return sb.String()
	}

	sb.WriteString("\n---\n")

	for _, file := range res.Files {
		sb.WriteString(fmt.Sprintf("\n### %s\n", file.RelPath))

		info, err := os.Stat(file.FullPath)
		if err != nil {
			sb.WriteString("> [Error reading file metadata]\n")
			continue
		}

		if maxSize > 0 && info.Size() > maxSize {
			sb.WriteString(fmt.Sprintf("> [Skipped: file size %d bytes exceeds limit]\n", info.Size()))
			continue
		}

		isBin, err := filter.IsBinaryFile(file.FullPath)
		if err != nil {
			sb.WriteString("> [Error inspecting file]\n")
			continue
		}
		if isBin {
			sb.WriteString("> [Binary file skipped]\n")
			continue
		}

		data, err := os.ReadFile(file.FullPath)
		if err != nil {
			sb.WriteString("> [Error reading file content]\n")
			continue
		}

		ext := strings.TrimPrefix(filepath.Ext(file.RelPath), ".")
		sb.WriteString(fmt.Sprintf("```%s\n%s\n```\n", ext, strings.TrimRight(string(data), "\r\n")))
	}

	return sb.String()
}