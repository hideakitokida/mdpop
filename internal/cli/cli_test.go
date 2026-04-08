package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse_FilePath(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Hello"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Parse([]string{testFile})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.FilePath != testFile {
		t.Errorf("FilePath = %q, want %q", cfg.FilePath, testFile)
	}
	if cfg.ShowHelp {
		t.Error("ShowHelp should be false")
	}
	if cfg.ShowVersion {
		t.Error("ShowVersion should be false")
	}
}

func TestParse_HelpFlag(t *testing.T) {
	cfg, err := Parse([]string{"--help"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.ShowHelp {
		t.Error("ShowHelp should be true")
	}
}

func TestParse_HelpShortFlag(t *testing.T) {
	cfg, err := Parse([]string{"-h"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.ShowHelp {
		t.Error("ShowHelp should be true")
	}
}

func TestParse_VersionFlag(t *testing.T) {
	cfg, err := Parse([]string{"--version"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.ShowVersion {
		t.Error("ShowVersion should be true")
	}
}

func TestParse_VersionShortFlag(t *testing.T) {
	cfg, err := Parse([]string{"-v"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.ShowVersion {
		t.Error("ShowVersion should be true")
	}
}

func TestParse_NoArgs(t *testing.T) {
	cfg, err := Parse([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.FilePath != "" {
		t.Errorf("FilePath = %q, want empty", cfg.FilePath)
	}
}

func TestParse_NonexistentFile(t *testing.T) {
	_, err := Parse([]string{"nonexistent_file_that_does_not_exist.md"})
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
	if !strings.Contains(err.Error(), "cannot access file") {
		t.Errorf("error should mention 'cannot access file', got: %v", err)
	}
}

func TestParse_UnknownFlag(t *testing.T) {
	_, err := Parse([]string{"--unknown"})
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestParse_TooManyArgs(t *testing.T) {
	tmpDir := t.TempDir()
	fileA := filepath.Join(tmpDir, "a.md")
	fileB := filepath.Join(tmpDir, "b.md")
	os.WriteFile(fileA, []byte("a"), 0644)
	os.WriteFile(fileB, []byte("b"), 0644)

	_, err := Parse([]string{fileA, fileB})
	if err == nil {
		t.Fatal("expected error for too many arguments")
	}
	if !strings.Contains(err.Error(), "too many arguments") {
		t.Errorf("error should mention 'too many arguments', got: %v", err)
	}
}

func TestParse_Directory(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := Parse([]string{tmpDir})
	if err == nil {
		t.Fatal("expected error for directory argument")
	}
	if !strings.Contains(err.Error(), "directory") {
		t.Errorf("error should mention 'directory', got: %v", err)
	}
}

func TestHelpMessage(t *testing.T) {
	msg := HelpMessage()
	if !strings.Contains(msg, "mdpop") {
		t.Error("help message should contain 'mdpop'")
	}
	if !strings.Contains(msg, "Usage:") {
		t.Error("help message should contain 'Usage:'")
	}
	if !strings.Contains(msg, "--help") {
		t.Error("help message should contain '--help'")
	}
}

func TestVersionString(t *testing.T) {
	vs := VersionString()
	if !strings.Contains(vs, "mdpop version") {
		t.Errorf("version string = %q, should contain 'mdpop version'", vs)
	}
}
