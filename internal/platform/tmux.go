package platform

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// TmuxEnv holds the result of tmux environment detection.
type TmuxEnv struct {
	InTmux  bool   // whether we are inside a tmux session
	Version string // raw version string e.g. "tmux 3.3a"
	Major   int    // major version number
	Minor   int    // minor version number
}

// PopupOptions configures the tmux display-popup invocation.
type PopupOptions struct {
	Width       string // e.g. "90%"
	Height      string // e.g. "90%"
	X           string // X position, "C" = center
	Y           string // Y position, "C" = center
	Border      string // border style: "rounded", "heavy", "double", "single", ""
	BorderStyle string // tmux style for border, e.g. "fg=#87d7ff" (tmux 3.3+)
	Title       string // title displayed in the border (tmux 3.3+)
}

// DefaultPopupOptions returns options that open a popup at 90% of terminal
// size, centered on the screen, with rounded borders.
func DefaultPopupOptions() PopupOptions {
	return PopupOptions{
		Width:       "90%",
		Height:      "90%",
		X:           "C",
		Y:           "C",
		Border:      "rounded",
		BorderStyle: "fg=#87d7ff",
	}
}

// ErrNotInTmux is returned when the process is not running inside a tmux
// session.
var ErrNotInTmux = fmt.Errorf("not in a tmux session. mdpop popup requires tmux.\nRun 'mdpop <file>' to preview without popup")

// ErrTmuxTooOld is returned when the installed tmux version is older than
// 3.2, which is required for display-popup support.
var ErrTmuxTooOld = fmt.Errorf("tmux 3.2 or later is required for popup support.\nPlease upgrade tmux: https://github.com/tmux/tmux/releases")

// ErrTmuxNotFound is returned when the tmux binary cannot be found or executed.
var ErrTmuxNotFound = fmt.Errorf("tmux not found or not executable.\nPlease install tmux 3.2 or later")

// execCommand is a variable so tests can replace it.
var execCommand = exec.Command

// tmuxEnvVar is the environment variable checked to detect a tmux session.
// Exported as a variable so tests can override it.
var tmuxEnvVar = "TMUX"

// DetectTmux detects the tmux environment: whether we are inside a tmux
// session and what version is installed.
// Returns an error only when the tmux binary itself cannot be found or run.
func DetectTmux() (*TmuxEnv, error) {
	inTmux := os.Getenv(tmuxEnvVar) != ""

	out, err := execCommand("tmux", "-V").Output()
	if err != nil {
		return &TmuxEnv{InTmux: inTmux}, ErrTmuxNotFound
	}

	versionStr := strings.TrimSpace(string(out))
	major, minor, parseErr := parseTmuxVersion(versionStr)
	if parseErr != nil {
		// If we cannot parse the version we still know tmux exists;
		// treat it as an unknown version (major=0).
		return &TmuxEnv{
			InTmux:  inTmux,
			Version: versionStr,
			Major:   0,
			Minor:   0,
		}, nil
	}

	return &TmuxEnv{
		InTmux:  inTmux,
		Version: versionStr,
		Major:   major,
		Minor:   minor,
	}, nil
}

// CheckPopupSupport verifies that the tmux environment supports the
// display-popup command (requires tmux >= 3.2 inside a tmux session).
func CheckPopupSupport(env *TmuxEnv) error {
	if !env.InTmux {
		return ErrNotInTmux
	}
	// tmux master builds are treated as 999.0 which always satisfies the check.
	if env.Major > 3 || (env.Major == 3 && env.Minor >= 2) {
		return nil
	}
	if env.Major == 999 {
		return nil
	}
	return fmt.Errorf("tmux 3.2 or later is required for popup support (found: %s).\nPlease upgrade tmux: https://github.com/tmux/tmux/releases", env.Version)
}

// OpenPopup launches a tmux display-popup that runs the given shell command.
// The popup is sized and positioned according to opts.
// env is used to determine which options the installed tmux version supports.
func OpenPopup(opts PopupOptions, command string, env *TmuxEnv) error {
	args := []string{
		"display-popup",
		"-w", opts.Width,
		"-h", opts.Height,
		"-x", opts.X,
		"-y", opts.Y,
		"-d", "#{pane_current_path}",
	}
	if opts.Border != "" {
		args = append(args, "-b", opts.Border)
	}
	// -S (border style) and -T (title) require tmux >= 3.3.
	supportsStyle := env.Major > 3 || (env.Major == 3 && env.Minor >= 3) || env.Major == 999
	if supportsStyle {
		if opts.BorderStyle != "" {
			args = append(args, "-S", opts.BorderStyle)
		}
		if opts.Title != "" {
			args = append(args, "-T", opts.Title)
		}
	}
	args = append(args, "-E", command)

	cmd := execCommand("tmux", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tmux display-popup failed: %w", err)
	}
	return nil
}

// parseTmuxVersion parses a tmux version string such as "tmux 3.3a" or
// "tmux 3.2" into (major, minor).
// Special case: "tmux master" → (999, 0).
func parseTmuxVersion(raw string) (major, minor int, err error) {
	// Strip leading "tmux " prefix.
	s := strings.TrimPrefix(raw, "tmux ")
	s = strings.TrimSpace(s)

	if s == "master" {
		return 999, 0, nil
	}

	// Strip any trailing non-digit suffix (e.g. "a", "b", "-rc1").
	trimmed := strings.TrimRightFunc(s, func(r rune) bool {
		return (r < '0' || r > '9') && r != '.'
	})

	parts := strings.SplitN(trimmed, ".", 2)
	major, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("cannot parse tmux major version from %q: %w", raw, err)
	}

	if len(parts) == 2 {
		minor, err = strconv.Atoi(parts[1])
		if err != nil {
			// Minor might be empty for versions like "tmux 3" — treat as 0.
			minor = 0
		}
	}

	return major, minor, nil
}
