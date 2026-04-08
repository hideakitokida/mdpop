package platform

import (
	"os"
	"testing"
)

// TestIsValidFilePath verifies that isValidFilePath correctly identifies
// existing regular files, missing files, and directories.
func TestIsValidFilePath(t *testing.T) {
	// Create a temporary regular file.
	tmpFile, err := os.CreateTemp(t.TempDir(), "mdpop-test-*.md")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()

	tmpDir := t.TempDir()

	tests := []struct {
		name string
		path string
		want bool
	}{
		{
			name: "existing regular file",
			path: tmpFile.Name(),
			want: true,
		},
		{
			name: "existing directory",
			path: tmpDir,
			want: false,
		},
		{
			name: "non-existent path",
			path: "/tmp/this-file-definitely-does-not-exist-mdpop-test",
			want: false,
		},
		{
			name: "empty string",
			path: "",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidFilePath(tt.path)
			if got != tt.want {
				t.Errorf("isValidFilePath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

// TestGetClipboardFilePath_ValidFile verifies that GetClipboardFilePath
// returns a non-empty result when the clipboard contains a valid file path.
// This test overrides getClipboardContent via a package-level variable to
// avoid depending on an actual clipboard tool.
func TestGetClipboardFilePath_ValidFile(t *testing.T) {
	// Create a temporary file to act as the "clipboard" content.
	tmpFile, err := os.CreateTemp(t.TempDir(), "mdpop-clip-*.md")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	path := tmpFile.Name()

	// Override the clipboard reader.
	orig := clipboardReader
	t.Cleanup(func() { clipboardReader = orig })
	clipboardReader = func() (string, error) { return path, nil }

	got := GetClipboardFilePath()
	if got != path {
		t.Errorf("GetClipboardFilePath() = %q, want %q", got, path)
	}
}

// TestGetClipboardFilePath_NonExistentPath verifies that a valid-looking but
// non-existent path is silently skipped.
func TestGetClipboardFilePath_NonExistentPath(t *testing.T) {
	orig := clipboardReader
	t.Cleanup(func() { clipboardReader = orig })
	clipboardReader = func() (string, error) {
		return "/tmp/does-not-exist-mdpop-1234567890", nil
	}

	got := GetClipboardFilePath()
	if got != "" {
		t.Errorf("GetClipboardFilePath() = %q, want empty string for non-existent path", got)
	}
}

// TestGetClipboardFilePath_Directory verifies that a path pointing to a
// directory is silently skipped.
func TestGetClipboardFilePath_Directory(t *testing.T) {
	tmpDir := t.TempDir()

	orig := clipboardReader
	t.Cleanup(func() { clipboardReader = orig })
	clipboardReader = func() (string, error) { return tmpDir, nil }

	got := GetClipboardFilePath()
	if got != "" {
		t.Errorf("GetClipboardFilePath() = %q, want empty string for directory path", got)
	}
}

// TestGetClipboardFilePath_NotAPath verifies that clipboard content that is
// not a file path (e.g. a URL or arbitrary text) is silently skipped.
func TestGetClipboardFilePath_NotAPath(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"url", "https://example.com/page"},
		{"plain text", "Hello, world!"},
		{"multiline", "line1\nline2\nline3"},
		{"empty", ""},
		{"whitespace only", "   \n\t  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := clipboardReader
			t.Cleanup(func() { clipboardReader = orig })
			content := tt.content
			clipboardReader = func() (string, error) { return content, nil }

			got := GetClipboardFilePath()
			if got != "" {
				t.Errorf("GetClipboardFilePath() = %q, want empty string for content %q",
					got, tt.content)
			}
		})
	}
}

// TestGetClipboardFilePath_WhitespaceTrimmed verifies that leading/trailing
// whitespace around a valid path is trimmed before checking.
func TestGetClipboardFilePath_WhitespaceTrimmed(t *testing.T) {
	tmpFile, err := os.CreateTemp(t.TempDir(), "mdpop-trim-*.md")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	path := tmpFile.Name()

	orig := clipboardReader
	t.Cleanup(func() { clipboardReader = orig })
	// Simulate clipboard content with surrounding whitespace.
	clipboardReader = func() (string, error) { return "  " + path + "\n", nil }

	got := GetClipboardFilePath()
	if got != path {
		t.Errorf("GetClipboardFilePath() = %q, want %q (with whitespace trimmed)", got, path)
	}
}

// TestRunCommand_NonExistentCommand verifies that runCommand returns ("", nil)
// when the requested command is not found in PATH.
func TestRunCommand_NonExistentCommand(t *testing.T) {
	out, err := runCommand("this-command-does-not-exist-mdpop-xyz")
	if err != nil {
		t.Errorf("runCommand returned unexpected error: %v", err)
	}
	if out != "" {
		t.Errorf("runCommand output = %q, want empty string for missing command", out)
	}
}

// TestWriteCommand_CommandNotFound verifies that writeCommand returns an error
// when the command is not found in PATH. This error is used by writeClipboardLinux
// to determine whether to fall back to the next tool.
func TestWriteCommand_CommandNotFound(t *testing.T) {
	err := writeCommand("some text", "this-command-does-not-exist-mdpop-write-xyz")
	if err == nil {
		t.Error("writeCommand should return an error when the command is not found in PATH")
	}
}

// TestWriteToClipboard_SilentFailure verifies that WriteToClipboard returns nil
// even when no clipboard tool is installed (i.e., all tools are missing).
// This test exercises the silent-failure design on the current platform.
func TestWriteToClipboard_SilentFailure(t *testing.T) {
	// WriteToClipboard should never return an error to the caller —
	// missing clipboard tools are silently ignored.
	// We can't easily mock the platform tools without process injection,
	// so we verify the invariant: WriteToClipboard always returns nil.
	err := WriteToClipboard("test content from mdpop unit test")
	if err != nil {
		t.Errorf("WriteToClipboard returned unexpected error: %v (should always return nil)", err)
	}
}

// TestWriteToClipboard_EmptyString verifies that WriteToClipboard handles
// an empty string without error.
func TestWriteToClipboard_EmptyString(t *testing.T) {
	err := WriteToClipboard("")
	if err != nil {
		t.Errorf("WriteToClipboard(\"\") returned unexpected error: %v", err)
	}
}

// TestWriteToClipboard_MultilineText verifies that WriteToClipboard handles
// multi-line text without error.
func TestWriteToClipboard_MultilineText(t *testing.T) {
	text := "# Hello World\n\nThis is a test.\n\nLine 3\n"
	err := WriteToClipboard(text)
	if err != nil {
		t.Errorf("WriteToClipboard(multiline) returned unexpected error: %v", err)
	}
}
