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
	ShowFiles   bool
	ShowContent bool
	CopyContent bool
	MaxFileSize int64
}

func Render(res *tree.Result, opts RenderOptions) error {
	summary := formatSummary(res, opts.ShowFiles)
	treeOutput := res.TreeText + summary

	var fullContentOutput string
	if opts.ShowContent || opts.CopyContent {
		fullContentOutput = buildContentSection(res, opts)
	}

	// Print to terminal
	if opts.ShowContent {
		fmt.Print(fullContentOutput)
	} else {
		fmt.Print(treeOutput)
	}

	// Copy to clipboard when -cc is passed
	if opts.CopyContent {
		if err := clipboard.WriteAll(fullContentOutput); err != nil {
			return fmt.Errorf("failed to copy to clipboard: %w", err)
		}
		fmt.Println("✔  Copied tree and readable file contents to clipboard.")
	}

	return nil
}

func formatSummary(res *tree.Result, showFiles bool) string {
	if showFiles {
		return fmt.Sprintf("\n%d directories, %d files\n", res.DirCount, res.FileCount)
	}
	return fmt.Sprintf("\n%d directories\n", res.DirCount)
}

func buildContentSection(res *tree.Result, opts RenderOptions) string {
	var sb strings.Builder
	sb.WriteString(res.TreeText)
	sb.WriteString(formatSummary(res, opts.ShowFiles))

	if len(res.Files) == 0 {
		return sb.String()
	}

	sb.WriteString("\n---\n")

	for _, file := range res.Files {
		// 1 blank line between file title and file content
		sb.WriteString(fmt.Sprintf("\n### %s\n\n", file.RelPath))

		info, err := os.Stat(file.FullPath)
		if err != nil {
			sb.WriteString("> [Error reading file metadata]\n")
			continue
		}

		if opts.MaxFileSize > 0 && info.Size() > opts.MaxFileSize {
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