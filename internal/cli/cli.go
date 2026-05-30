package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

// version, commit, and date are set via ldflags at build time by GoReleaser.
// The variables must be package-level (not inside a function) for ldflags injection to work.
var (
	version = "dev"     // overridden by -X github.com/hideakitokida/mdpop/internal/cli.version
	commit  = "none"    // overridden by -X github.com/hideakitokida/mdpop/internal/cli.commit
	date    = "unknown" // overridden by -X github.com/hideakitokida/mdpop/internal/cli.date
)

// Config holds the parsed CLI arguments.
type Config struct {
	FilePath       string
	ShowHelp       bool
	ShowVersion    bool
	PopupMode      bool   // true when "popup" subcommand or --popup flag is used
	SelectFileDest string // --select-file: run selector and write chosen path to this file
}

// Parse parses command-line arguments and returns a Config.
// args should be os.Args[1:].
//
// Supported subcommands:
//
//	popup [FILE]  — launch mdpop inside a tmux display-popup overlay
func Parse(args []string) (*Config, error) {
	// Handle "popup" subcommand before flag parsing so that flags registered
	// on the root FlagSet do not conflict with subcommand arguments.
	if len(args) > 0 && args[0] == "popup" {
		return parsePopupSubcommand(args[1:])
	}

	fs := flag.NewFlagSet("mdpop", flag.ContinueOnError)

	var cfg Config
	fs.BoolVar(&cfg.ShowHelp, "help", false, "Show help message")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "Show version information")
	fs.BoolVar(&cfg.PopupMode, "popup", false, "Launch preview in tmux popup overlay")
	fs.StringVar(&cfg.SelectFileDest, "select-file", "", "Run file selector and write chosen path to this file")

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

// parsePopupSubcommand parses arguments after the "popup" subcommand token.
// Only an optional FILE argument is accepted.
func parsePopupSubcommand(args []string) (*Config, error) {
	cfg := &Config{PopupMode: true}

	if len(args) > 1 {
		return nil, errors.New("too many arguments: popup subcommand accepts at most one file path")
	}

	if len(args) == 1 {
		cfg.FilePath = args[0]

		info, err := os.Stat(cfg.FilePath)
		if err != nil {
			return nil, fmt.Errorf("cannot access file %q: %w", cfg.FilePath, err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("%q is a directory, not a file", cfg.FilePath)
		}
	}

	return cfg, nil
}

// HelpMessage returns the help text for mdpop.
func HelpMessage() string {
	return `mdpop - Rich preview for Markdown and code files in tmux popup

Usage:
  mdpop [OPTIONS] [FILE]
  mdpop popup [FILE]

Arguments:
  FILE    File path to preview (optional)

Subcommands:
  popup   Launch preview as a tmux popup overlay (requires tmux 3.2+)

Options:
  -h, --help       Show this help message
  -v, --version    Show version information
      --popup      Launch preview in tmux popup overlay (same as 'popup' subcommand)

Examples:
  mdpop README.md          Preview a Markdown file
  mdpop main.go            Preview a source code file
  mdpop popup README.md    Preview in tmux popup overlay
  mdpop popup              Open file selector in popup (future feature)
  mdpop                    Open file selector (future feature)`
}

// VersionString returns the version string for mdpop.
// When built with GoReleaser, commit and date are injected via ldflags.
func VersionString() string {
	return fmt.Sprintf("mdpop %s (commit: %s, built: %s)", version, commit, date)
}
