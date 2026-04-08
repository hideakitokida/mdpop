// Package platform provides OS/environment-specific integrations for mdpop.
// It handles clipboard access, tmux integration, and other platform-dependent
// operations with graceful degradation when tools are unavailable.
package platform

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// clipboardTimeout is the maximum duration to wait for a clipboard command.
const clipboardTimeout = 1 * time.Second

// clipboardReader is the function used to retrieve clipboard content.
// It is a package-level variable so tests can substitute a mock implementation
// without requiring an actual clipboard tool on the test machine.
var clipboardReader = getClipboardContent

// GetClipboardFilePath reads the system clipboard and returns the content if
// it represents a valid path to an existing regular file. Returns an empty
// string in all other cases (tool not installed, clipboard empty, content is
// not a file path, path does not exist, path is a directory). This function
// never returns an error — clipboard failures are silent by design.
func GetClipboardFilePath() string {
	content, err := clipboardReader()
	if err != nil || content == "" {
		return ""
	}

	// Trim surrounding whitespace and newlines.
	path := strings.TrimSpace(content)
	if path == "" {
		return ""
	}

	// Reject multi-line content — a file path should be a single line.
	if strings.ContainsRune(path, '\n') {
		return ""
	}

	if isValidFilePath(path) {
		return path
	}
	return ""
}

// getClipboardContent retrieves the raw clipboard text using the appropriate
// platform command. Returns ("", nil) when the clipboard tool is not installed
// or when the clipboard is empty.
func getClipboardContent() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return getClipboardContentDarwin()
	case "linux":
		return getClipboardContentLinux()
	default:
		// Unsupported platform — silently skip.
		return "", nil
	}
}

// getClipboardContentDarwin retrieves clipboard content on macOS using pbpaste.
func getClipboardContentDarwin() (string, error) {
	return runCommand("pbpaste")
}

// getClipboardContentLinux tries Wayland (wl-paste), then X11 (xclip, xsel)
// in order, returning the first successful result. If none are installed,
// returns ("", nil).
func getClipboardContentLinux() (string, error) {
	// Try wl-paste (Wayland) first.
	if out, err := runCommand("wl-paste", "--no-newline"); err == nil && out != "" {
		return out, nil
	}

	// Try xclip (X11).
	if out, err := runCommand("xclip", "-o", "-selection", "clipboard"); err == nil && out != "" {
		return out, nil
	}

	// Try xsel (X11 fallback).
	if out, err := runCommand("xsel", "--clipboard", "--output"); err == nil && out != "" {
		return out, nil
	}

	// No clipboard tool available or clipboard is empty.
	return "", nil
}

// runCommand executes the named external command with a timeout and returns
// its combined stdout output as a string. Returns ("", nil) when:
//   - the command is not found in PATH (tool not installed)
//   - the command exits with a non-zero status
//   - the command times out
//
// Only returns a non-nil error for unexpected execution failures.
func runCommand(name string, args ...string) (string, error) {
	// Check if the command exists before running — avoids noisy error messages.
	if _, err := exec.LookPath(name); err != nil {
		return "", nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.Output()
	if err != nil {
		// Non-zero exit or timeout — treat as empty clipboard, not an error.
		return "", nil
	}

	return string(out), nil
}

// WriteToClipboard writes text to the system clipboard using the appropriate
// platform command. Returns nil on success, or if no clipboard tool is
// available (silent failure — clipboard tools are optional). This function
// never propagates tool-missing errors to the caller.
func WriteToClipboard(text string) error {
	switch runtime.GOOS {
	case "darwin":
		return writeClipboardDarwin(text)
	case "linux":
		return writeClipboardLinux(text)
	default:
		// Unsupported platform — silently skip.
		return nil
	}
}

// writeClipboardDarwin writes text to the macOS clipboard using pbcopy.
func writeClipboardDarwin(text string) error {
	return writeCommand(text, "pbcopy")
}

// writeClipboardLinux tries Wayland (wl-copy), then X11 (xclip, xsel) in
// order, returning nil on first success. If none are installed, returns nil
// (silent failure).
func writeClipboardLinux(text string) error {
	// Try wl-copy (Wayland) first.
	if err := writeCommand(text, "wl-copy"); err == nil {
		return nil
	}
	// Try xclip (X11).
	if err := writeCommand(text, "xclip", "-selection", "clipboard"); err == nil {
		return nil
	}
	// Try xsel (X11 fallback).
	if err := writeCommand(text, "xsel", "--clipboard", "--input"); err == nil {
		return nil
	}
	// No clipboard tool available — silent failure.
	return nil
}

// writeCommand pipes text to the stdin of the named external command.
// Returns an error if the command is not found in PATH (allows callers to
// fall back to the next option). Returns nil on success.
func writeCommand(text string, name string, args ...string) error {
	if _, err := exec.LookPath(name); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// isValidFilePath reports whether path refers to an existing regular file
// (not a directory or special file).
func isValidFilePath(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		// File does not exist or is inaccessible.
		return false
	}
	// Must be a regular file, not a directory or device.
	return info.Mode().IsRegular()
}
