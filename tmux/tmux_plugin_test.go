package tmux_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// projectRoot returns the repository root by navigating two levels up from
// this test file's directory (tmux/ → repo root).
func projectRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file path via runtime.Caller")
	}
	// filename is .../tmux/tmux_plugin_test.go
	// one Dir() → .../tmux
	// one more Dir() → repo root
	return filepath.Dir(filepath.Dir(filename))
}

// TestPluginEntrypointExists checks that tmux/mdpop.tmux exists and is executable.
func TestPluginEntrypointExists(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "mdpop.tmux")

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("tmux/mdpop.tmux does not exist: %v", err)
	}

	// Must be a regular file.
	if !info.Mode().IsRegular() {
		t.Errorf("tmux/mdpop.tmux is not a regular file")
	}

	// Must be executable by the owner (mode bit 0100).
	if info.Mode()&0100 == 0 {
		t.Errorf("tmux/mdpop.tmux is not executable (mode = %v)", info.Mode())
	}
}

// TestPopupScriptExists checks that tmux/scripts/mdpop_popup.sh exists and is executable.
func TestPopupScriptExists(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "scripts", "mdpop_popup.sh")

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("tmux/scripts/mdpop_popup.sh does not exist: %v", err)
	}

	// Must be a regular file.
	if !info.Mode().IsRegular() {
		t.Errorf("tmux/scripts/mdpop_popup.sh is not a regular file")
	}

	// Must be executable by the owner.
	if info.Mode()&0100 == 0 {
		t.Errorf("tmux/scripts/mdpop_popup.sh is not executable (mode = %v)", info.Mode())
	}
}

// TestPluginEntrypointShebang checks that mdpop.tmux starts with a bash shebang.
func TestPluginEntrypointShebang(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "mdpop.tmux")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/mdpop.tmux: %v", err)
	}

	if !strings.HasPrefix(string(content), "#!/usr/bin/env bash") {
		t.Errorf("tmux/mdpop.tmux does not start with '#!/usr/bin/env bash', got: %q",
			string(content[:min(len(content), 30)]))
	}
}

// TestPopupScriptShebang checks that mdpop_popup.sh starts with a bash shebang.
func TestPopupScriptShebang(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "scripts", "mdpop_popup.sh")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/scripts/mdpop_popup.sh: %v", err)
	}

	if !strings.HasPrefix(string(content), "#!/usr/bin/env bash") {
		t.Errorf("tmux/scripts/mdpop_popup.sh does not start with '#!/usr/bin/env bash', got: %q",
			string(content[:min(len(content), 30)]))
	}
}

// TestPluginEntrypointBindKey checks that mdpop.tmux contains the tmux bind-key command.
func TestPluginEntrypointBindKey(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "mdpop.tmux")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/mdpop.tmux: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "tmux bind-key") {
		t.Error("tmux/mdpop.tmux does not contain 'tmux bind-key'")
	}
}

// TestPluginEntrypointReadsMdpopKey checks that mdpop.tmux reads the @mdpop-key option.
func TestPluginEntrypointReadsMdpopKey(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "mdpop.tmux")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/mdpop.tmux: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "@mdpop-key") {
		t.Error("tmux/mdpop.tmux does not reference '@mdpop-key' option")
	}
}

// TestPluginEntrypointDefaultKey checks that mdpop.tmux falls back to 'm' as default key.
func TestPluginEntrypointDefaultKey(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "mdpop.tmux")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/mdpop.tmux: %v", err)
	}

	contentStr := string(content)
	// The default key 'm' should appear as a fallback value.
	if !strings.Contains(contentStr, `MDPOP_KEY="m"`) {
		t.Error("tmux/mdpop.tmux does not set default key to 'm'")
	}
}

// TestPopupScriptCallsMdpopPopup checks that mdpop_popup.sh calls 'mdpop popup'.
func TestPopupScriptCallsMdpopPopup(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "scripts", "mdpop_popup.sh")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/scripts/mdpop_popup.sh: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "mdpop popup") {
		t.Error("tmux/scripts/mdpop_popup.sh does not call 'mdpop popup'")
	}
}

// TestPluginEntrypointUsesCurrentDir checks that mdpop.tmux uses CURRENT_DIR for portability.
func TestPluginEntrypointUsesCurrentDir(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "tmux", "mdpop.tmux")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read tmux/mdpop.tmux: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "CURRENT_DIR") {
		t.Error("tmux/mdpop.tmux does not use CURRENT_DIR for path resolution")
	}
	if !strings.Contains(contentStr, "${BASH_SOURCE[0]}") {
		t.Error("tmux/mdpop.tmux does not use BASH_SOURCE[0] for self-detection")
	}
}

// TestREADMEExists checks that README.md exists and contains tmux keybinding docs.
func TestREADMEExists(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "README.md")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("README.md does not exist: %v", err)
	}

	contentStr := string(content)

	// Should mention tmux keybinding setup.
	if !strings.Contains(contentStr, "tmux") {
		t.Error("README.md does not mention 'tmux'")
	}

	// Should mention @mdpop-key for TPM customization.
	if !strings.Contains(contentStr, "@mdpop-key") {
		t.Error("README.md does not mention '@mdpop-key' customization option")
	}

	// Should provide .tmux.conf sample.
	if !strings.Contains(contentStr, ".tmux.conf") {
		t.Error("README.md does not mention '.tmux.conf' configuration")
	}

	// Should document TPM plugin installation.
	if !strings.Contains(contentStr, "@plugin") {
		t.Error("README.md does not document TPM '@plugin' configuration")
	}

	// Should document direct (non-TPM) configuration.
	if !strings.Contains(contentStr, "bind-key m run-shell") {
		t.Error("README.md does not document direct 'bind-key m run-shell' configuration")
	}
}

// TestTmuxDirectoryStructure validates the complete plugin directory layout.
func TestTmuxDirectoryStructure(t *testing.T) {
	root := projectRoot(t)

	expectedFiles := []string{
		filepath.Join("tmux", "mdpop.tmux"),
		filepath.Join("tmux", "scripts", "mdpop_popup.sh"),
	}

	for _, relPath := range expectedFiles {
		fullPath := filepath.Join(root, relPath)
		if _, err := os.Stat(fullPath); err != nil {
			t.Errorf("expected file %s does not exist: %v", relPath, err)
		}
	}
}

// min returns the smaller of a and b (Go 1.21 min builtin not guaranteed available
// in all environments, so define it explicitly for older toolchains).
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
