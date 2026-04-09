// Package platform provides OS/environment-specific integrations for mdpop.
// It handles clipboard access, tmux integration, and other platform-dependent
// operations with graceful degradation when tools are unavailable.
package platform

import (
	"context"
	"encoding/base64"
	"fmt"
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

// clipboardWriter is the function used to write content to the clipboard.
// Package-level variable so tests can substitute a mock implementation.
var clipboardWriter = writeToClipboardImpl

// OverrideClipboardWriter replaces the clipboard write function and returns
// a restore function. Intended for use in tests from other packages.
func OverrideClipboardWriter(fn func(string) error) func() {
	orig := clipboardWriter
	clipboardWriter = fn
	return func() { clipboardWriter = orig }
}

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

// WriteToClipboard writes text to the system clipboard. It tries platform-
// native tools first (pbcopy, xclip, etc.), then OSC 52 escape sequences
// (works through SSH/tmux), then the tmux paste buffer as a last resort.
// Returns an error only when all methods fail.
func WriteToClipboard(text string) error {
	return clipboardWriter(text)
}

// writeToClipboardImpl is the default clipboard write implementation.
func writeToClipboardImpl(text string) error {
	// 1. Try platform-native clipboard tools.
	var nativeErr error
	switch runtime.GOOS {
	case "darwin":
		nativeErr = writeClipboardDarwin(text)
	case "linux":
		nativeErr = writeClipboardLinux(text)
	default:
		nativeErr = fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
	if nativeErr == nil {
		return nil
	}

	// 2. Try OSC 52 escape sequence (works through SSH/tmux).
	osc52Err := writeOSC52(text)

	// 3. Also set tmux paste buffer if in tmux (for prefix+] paste).
	if os.Getenv("TMUX") != "" {
		_ = writeTmuxBuffer(text) // best effort
	}

	if osc52Err == nil {
		return nil
	}

	return fmt.Errorf("all clipboard methods failed (native: %v, osc52: %v)", nativeErr, osc52Err)
}

// writeClipboardDarwin writes text to the macOS clipboard using pbcopy.
func writeClipboardDarwin(text string) error {
	return writeCommand(text, "pbcopy")
}

// writeClipboardLinux tries Wayland (wl-copy), then X11 (xclip, xsel) in
// order, returning nil on first success. Returns an error when all tools fail.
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
	return fmt.Errorf("no native clipboard tool available (tried wl-copy, xclip, xsel)")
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

// writeOSC52 writes text to the clipboard using the OSC 52 terminal escape
// sequence. This works through SSH connections and modern terminal emulators.
//
// When running inside tmux, writes to the tmux client's actual terminal
// (#{client_tty}) instead of /dev/tty. This is necessary because tmux popups
// do not forward OSC 52 sequences from the popup pty to the outer terminal.
func writeOSC52(text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	seq := "\033]52;c;" + encoded + "\a"

	// When inside tmux, bypass the popup pty by writing directly to the
	// tmux client's terminal device.
	if os.Getenv("TMUX") != "" {
		out, err := exec.Command("tmux", "display-message", "-p", "#{client_tty}").Output()
		if err == nil {
			clientTTY := strings.TrimSpace(string(out))
			if clientTTY != "" {
				if tty, err := os.OpenFile(clientTTY, os.O_WRONLY, 0); err == nil {
					defer tty.Close()
					_, writeErr := tty.WriteString(seq)
					return writeErr
				}
			}
		}
	}

	// Fallback: write to /dev/tty (works outside tmux).
	tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("cannot open /dev/tty: %w", err)
	}
	defer tty.Close()
	_, err = tty.WriteString(seq)
	return err
}

// writeTmuxBuffer writes text to the tmux paste buffer using load-buffer.
// This always works inside tmux regardless of DISPLAY/WAYLAND_DISPLAY.
// When tmux's set-clipboard option is on, tmux also propagates the buffer
// to the system clipboard via OSC 52.
func writeTmuxBuffer(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "tmux", "load-buffer", "-")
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
