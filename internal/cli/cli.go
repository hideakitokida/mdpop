package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

// version is set via ldflags at build time.
var version = "dev"

// Config holds the parsed CLI arguments.
type Config struct {
	FilePath    string
	ShowHelp    bool
	ShowVersion bool
}

// Parse parses command-line arguments and returns a Config.
// args should be os.Args[1:].
func Parse(args []string) (*Config, error) {
	fs := flag.NewFlagSet("mdpop", flag.ContinueOnError)

	var cfg Config
	fs.BoolVar(&cfg.ShowHelp, "help", false, "Show help message")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "Show version information")

	// Register short flags.
	fs.BoolVar(&cfg.ShowHelp, "h", false, "Show help message")
	fs.BoolVar(&cfg.ShowVersion, "v", false, "Show version information")

	// Suppress default error output; we handle errors ourselves.
	fs.SetOutput(os.Stderr)

	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	// --help takes priority over everything.
	if cfg.ShowHelp {
		return &cfg, nil
	}
	if cfg.ShowVersion {
		return &cfg, nil
	}

	remaining := fs.Args()
	if len(remaining) > 1 {
		return nil, errors.New("too many arguments: expected at most one file path")
	}

	if len(remaining) == 1 {
		cfg.FilePath = remaining[0]

		info, err := os.Stat(cfg.FilePath)
		if err != nil {
			return nil, fmt.Errorf("cannot access file %q: %w", cfg.FilePath, err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("%q is a directory, not a file", cfg.FilePath)
		}
	}

	return &cfg, nil
}

// HelpMessage returns the help text for mdpop.
func HelpMessage() string {
	return `mdpop - Rich preview for Markdown and code files in tmux popup

Usage:
  mdpop [OPTIONS] [FILE]

Arguments:
  FILE    File path to preview (optional)

Options:
  -h, --help       Show this help message
  -v, --version    Show version information

Examples:
  mdpop README.md          Preview a Markdown file
  mdpop main.go            Preview a source code file
  mdpop                    Open file selector (future feature)`
}

// VersionString returns the version string for mdpop.
func VersionString() string {
	return fmt.Sprintf("mdpop version %s", version)
}
