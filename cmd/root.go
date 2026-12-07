package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
	"xtree/internal/filter"
	"xtree/internal/output"
	"xtree/internal/tree"
)

func Execute() error {
	var (
		showFiles   bool
		level       int
		patternRaw  string
		excludeRaw  string
		noGitignore bool
		content     bool
		copyContent bool
		showAll     bool
		maxSizeKB   int64
		showHelp    bool
	)

	fs := pflag.NewFlagSet("xtree", pflag.ExitOnError)
	fs.BoolVarP(&showFiles, "files", "f", false, "Include files in the tree (default is directories only)")
	fs.IntVarP(&level, "level", "l", 0, "Descend only level directories deep (1 = root only)")
	fs.StringVarP(&patternRaw, "pattern", "p", "", "Include only files matching comma-separated glob patterns (e.g. '*.go,*.md')")
	fs.StringVarP(&excludeRaw, "exclude", "e", "", "Exclude files/directories matching comma-separated patterns (e.g. 'dist,*.log')")
	fs.BoolVar(&noGitignore, "no-gitignore", false, "Do not ignore files listed in .gitignore")
	fs.BoolVarP(&content, "content", "c", false, "Display file contents below the directory tree")
	fs.BoolVar(&copyContent, "cc", false, "Copy directory tree and readable file contents to clipboard (skips binaries)")
	fs.BoolVarP(&showAll, "all", "a", false, "Include default ignored directories (.git, node_modules)")
	fs.Int64Var(&maxSizeKB, "max-size", 1024, "Maximum file size in KB to read when using -c or -cc")
	fs.BoolVarP(&showHelp, "help", "h", false, "Show help message")

	// Normalize single-dash "-cc" into "--cc" so pflag parses it cleanly
	args := normalizeArgs(os.Args[1:])
	if err := fs.Parse(args); err != nil {
		return err
	}

	if showHelp {
		printUsage(fs)
		return nil
	}

	targetDir := "."
	if fs.NArg() > 0 {
		targetDir = fs.Arg(0)
	}

	absRoot, err := filepath.Abs(targetDir)
	if err != nil {
		return err
	}

	patterns := splitCSV(patternRaw)

	// Automatically enable file listing when -c, -cc, or -p is used
	effectiveShowFiles := showFiles || content || copyContent || len(patterns) > 0

	opts := filter.Options{
		ShowFiles:    effectiveShowFiles,
		MaxLevel:     level,
		Patterns:     patterns,
		Excludes:     splitCSV(excludeRaw),
		UseGitignore: !noGitignore,
		ShowAll:      showAll,
		MaxFileSize:  maxSizeKB * 1024,
	}

	builder := tree.NewBuilder(absRoot, opts)
	res, err := builder.Build()
	if err != nil {
		return err
	}

	return output.Render(res, output.RenderOptions{
		ShowFiles:   effectiveShowFiles,
		ShowContent: content,
		CopyContent: copyContent,
		MaxFileSize: maxSizeKB * 1024,
	})
}

func normalizeArgs(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, arg := range raw {
		if arg == "-cc" {
			out = append(out, "--cc")
		} else {
			out = append(out, arg)
		}
	}
	return out
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var clean []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	return clean
}

func printUsage(fs *pflag.FlagSet) {
	fmt.Println("xtree - Fast directory tree & context builder")
	fmt.Println("\nUsage:")
	fmt.Println("  xtree [directory] [flags]")
	fmt.Println("\nFlags:")
	fs.PrintDefaults()
	fmt.Println("\nExamples:")
	fmt.Println("  xtree                       # Show directories only (default)")
	fmt.Println("  xtree -f                    # Show directories and files")
	fmt.Println("  xtree -f -l 2               # Show files and directories up to 2 levels deep")
	fmt.Println("  xtree -p '*.go,*.json'      # Show only matching files and their parent folders")
	fmt.Println("  xtree -e 'vendor,*.tmp'     # Exclude specific patterns")
	fmt.Println("  xtree -c                    # Display tree + file contents")
	fmt.Println("  xtree -cc                   # Copy tree + readable file contents to clipboard")
}