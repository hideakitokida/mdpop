package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hideaki/mdpop/internal/app"
	"github.com/hideaki/mdpop/internal/cli"
	"github.com/hideaki/mdpop/internal/platform"
)

func main() {
	cfg, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if cfg.ShowHelp {
		fmt.Println(cli.HelpMessage())
		os.Exit(0)
	}

	if cfg.ShowVersion {
		fmt.Println(cli.VersionString())
		os.Exit(0)
	}

	// popup subcommand/flag: launch the preview inside a tmux display-popup.
	if cfg.PopupMode {
		if err := runPopup(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// When no file path was provided via CLI arguments, check the clipboard.
	// The clipboard takes lower priority than an explicit argument — if the
	// user passed a path, we never inspect the clipboard.
	if cfg.FilePath == "" {
		if clipPath := platform.GetClipboardFilePath(); clipPath != "" {
			cfg.FilePath = clipPath
		}
	}

	model := app.NewModel(cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// runPopup validates the tmux environment and launches mdpop as a tmux
// display-popup overlay.
func runPopup(cfg *cli.Config) error {
	env, err := platform.DetectTmux()
	if err != nil {
		return err
	}

	if err := platform.CheckPopupSupport(env); err != nil {
		return err
	}

	opts := platform.DefaultPopupOptions()
	command := buildPopupCommand(cfg.FilePath)

	return platform.OpenPopup(opts, command)
}

// buildPopupCommand constructs the shell command to run inside the popup.
// It re-invokes the current mdpop binary (argv[0]) so the same version is
// used, and file paths with spaces are safely shell-quoted.
func buildPopupCommand(filePath string) string {
	self := os.Args[0]
	if filePath == "" {
		return self
	}
	return self + " " + shellQuote(filePath)
}

// shellQuote wraps a string in single quotes and escapes any embedded single
// quotes (POSIX sh safe quoting).
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
