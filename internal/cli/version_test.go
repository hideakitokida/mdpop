package cli

import (
	"strings"
	"testing"
)

// TestVersionVariables verifies that the package-level version variables
// used for ldflags injection are present and have expected default values
// in non-release (dev) builds.
func TestVersionVariables_Defaults(t *testing.T) {
	// These defaults must match the values in cli.go so that ldflags can
	// override them: -X github.com/hideakitokida/mdpop/internal/cli.version=...
	if version != "dev" {
		t.Errorf("default version = %q, want %q", version, "dev")
	}
	if commit != "none" {
		t.Errorf("default commit = %q, want %q", commit, "none")
	}
	if date != "unknown" {
		t.Errorf("default date = %q, want %q", date, "unknown")
	}
}

// TestVersionString_Format verifies the exact format expected by users.
func TestVersionString_Format(t *testing.T) {
	// Save and restore originals so this test is self-contained.
	origVersion, origCommit, origDate := version, commit, date
	defer func() {
		version, commit, date = origVersion, origCommit, origDate
	}()

	version = "1.2.3"
	commit = "abc1234"
	date = "2026-04-08"

	vs := VersionString()
	want := "mdpop 1.2.3 (commit: abc1234, built: 2026-04-08)"
	if vs != want {
		t.Errorf("VersionString() = %q, want %q", vs, want)
	}
}

// TestVersionString_ContainsProjectName verifies the binary name is always present.
func TestVersionString_ContainsProjectName(t *testing.T) {
	vs := VersionString()
	if !strings.Contains(vs, "mdpop") {
		t.Errorf("VersionString() = %q, must contain project name 'mdpop'", vs)
	}
}
