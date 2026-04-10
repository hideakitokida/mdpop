package platform

import (
	"os/exec"
	"testing"
)

// --- parseTmuxVersion tests ---

func TestParseTmuxVersion(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantMajor int
		wantMinor int
		wantErr   bool
	}{
		{
			name:      "stable with letter suffix",
			input:     "tmux 3.3a",
			wantMajor: 3,
			wantMinor: 3,
		},
		{
			name:      "stable without suffix",
			input:     "tmux 3.2",
			wantMajor: 3,
			wantMinor: 2,
		},
		{
			name:      "major only",
			input:     "tmux 3",
			wantMajor: 3,
			wantMinor: 0,
		},
		{
			name:      "master branch",
			input:     "tmux master",
			wantMajor: 999,
			wantMinor: 0,
		},
		{
			name:      "older version",
			input:     "tmux 2.9",
			wantMajor: 2,
			wantMinor: 9,
		},
		{
			name:      "version 3.1b",
			input:     "tmux 3.1b",
			wantMajor: 3,
			wantMinor: 1,
		},
		{
			name:      "version 4.0",
			input:     "tmux 4.0",
			wantMajor: 4,
			wantMinor: 0,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "no version number",
			input:   "tmux abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			major, minor, err := parseTmuxVersion(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseTmuxVersion(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}
			if major != tt.wantMajor {
				t.Errorf("parseTmuxVersion(%q) major = %d, want %d", tt.input, major, tt.wantMajor)
			}
			if minor != tt.wantMinor {
				t.Errorf("parseTmuxVersion(%q) minor = %d, want %d", tt.input, minor, tt.wantMinor)
			}
		})
	}
}

// --- DefaultPopupOptions tests ---

func TestDefaultPopupOptions(t *testing.T) {
	opts := DefaultPopupOptions()

	if opts.Width != "90%" {
		t.Errorf("DefaultPopupOptions().Width = %q, want %q", opts.Width, "90%")
	}
	if opts.Height != "90%" {
		t.Errorf("DefaultPopupOptions().Height = %q, want %q", opts.Height, "90%")
	}
	if opts.X != "C" {
		t.Errorf("DefaultPopupOptions().X = %q, want %q", opts.X, "C")
	}
	if opts.Y != "C" {
		t.Errorf("DefaultPopupOptions().Y = %q, want %q", opts.Y, "C")
	}
	if opts.Border != "rounded" {
		t.Errorf("DefaultPopupOptions().Border = %q, want %q", opts.Border, "rounded")
	}
	if opts.BorderStyle != "fg=#87d7ff" {
		t.Errorf("DefaultPopupOptions().BorderStyle = %q, want %q", opts.BorderStyle, "fg=#87d7ff")
	}
}

// --- CheckPopupSupport tests ---

func TestCheckPopupSupport(t *testing.T) {
	tests := []struct {
		name    string
		env     TmuxEnv
		wantErr bool
	}{
		{
			name:    "not in tmux",
			env:     TmuxEnv{InTmux: false, Major: 3, Minor: 3},
			wantErr: true,
		},
		{
			name:    "in tmux, version 3.2 (minimum)",
			env:     TmuxEnv{InTmux: true, Major: 3, Minor: 2},
			wantErr: false,
		},
		{
			name:    "in tmux, version 3.3",
			env:     TmuxEnv{InTmux: true, Major: 3, Minor: 3},
			wantErr: false,
		},
		{
			name:    "in tmux, version 4.0",
			env:     TmuxEnv{InTmux: true, Major: 4, Minor: 0},
			wantErr: false,
		},
		{
			name:    "in tmux, version 3.1 (too old)",
			env:     TmuxEnv{InTmux: true, Major: 3, Minor: 1},
			wantErr: true,
		},
		{
			name:    "in tmux, version 2.9 (too old)",
			env:     TmuxEnv{InTmux: true, Major: 2, Minor: 9},
			wantErr: true,
		},
		{
			name:    "in tmux, master build",
			env:     TmuxEnv{InTmux: true, Major: 999, Minor: 0},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckPopupSupport(&tt.env)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPopupSupport(%+v) error = %v, wantErr %v", tt.env, err, tt.wantErr)
			}
		})
	}
}

// --- DetectTmux tests ---

func TestDetectTmux_NotInTmux(t *testing.T) {
	// Ensure $TMUX is not set so we simulate being outside a session.
	orig := tmuxEnvVar
	tmuxEnvVar = "MDPOP_TEST_TMUX_NOT_SET_12345"
	defer func() { tmuxEnvVar = orig }()

	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		// Simulate tmux -V returning "tmux 3.3a"
		return exec.Command("echo", "tmux 3.3a")
	}
	defer func() { execCommand = origExec }()

	env, err := DetectTmux()
	if err != nil {
		t.Fatalf("DetectTmux() unexpected error: %v", err)
	}
	if env.InTmux {
		t.Error("DetectTmux() InTmux = true, want false")
	}
	if env.Major != 3 {
		t.Errorf("DetectTmux() Major = %d, want 3", env.Major)
	}
	if env.Minor != 3 {
		t.Errorf("DetectTmux() Minor = %d, want 3", env.Minor)
	}
}

func TestDetectTmux_InTmux(t *testing.T) {
	// Use a dedicated env var that we set in the test environment.
	orig := tmuxEnvVar
	tmuxEnvVar = "MDPOP_TEST_TMUX_SET_12345"
	t.Setenv("MDPOP_TEST_TMUX_SET_12345", "/tmp/tmux-1000/default,12345,0")
	defer func() { tmuxEnvVar = orig }()

	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("echo", "tmux 3.2")
	}
	defer func() { execCommand = origExec }()

	env, err := DetectTmux()
	if err != nil {
		t.Fatalf("DetectTmux() unexpected error: %v", err)
	}
	if !env.InTmux {
		t.Error("DetectTmux() InTmux = false, want true")
	}
	if env.Major != 3 {
		t.Errorf("DetectTmux() Major = %d, want 3", env.Major)
	}
	if env.Minor != 2 {
		t.Errorf("DetectTmux() Minor = %d, want 2", env.Minor)
	}
}

func TestDetectTmux_TmuxNotFound(t *testing.T) {
	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		// Simulate tmux not being found by running a command that will fail.
		return exec.Command("false")
	}
	defer func() { execCommand = origExec }()

	_, err := DetectTmux()
	if err == nil {
		t.Error("DetectTmux() expected error when tmux is not found, got nil")
	}
	if err != ErrTmuxNotFound {
		t.Errorf("DetectTmux() error = %v, want ErrTmuxNotFound", err)
	}
}

// --- OpenPopup tests ---

func TestOpenPopup_CommandConstruction(t *testing.T) {
	var capturedArgs []string

	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		capturedArgs = append([]string{name}, args...)
		// Return a command that succeeds immediately.
		return exec.Command("true")
	}
	defer func() { execCommand = origExec }()

	opts := PopupOptions{
		Width:  "80%",
		Height: "80%",
		X:      "C",
		Y:      "C",
	}
	env := &TmuxEnv{InTmux: true, Major: 3, Minor: 2}

	err := OpenPopup(opts, "mdpop README.md", env)
	if err != nil {
		t.Fatalf("OpenPopup() unexpected error: %v", err)
	}

	// Verify the constructed command contains expected arguments.
	expectedParts := map[string]bool{
		"-w": false,
		"-h": false,
		"-x": false,
		"-y": false,
		"-d": false,
		"-E": false,
	}
	for _, arg := range capturedArgs {
		if _, ok := expectedParts[arg]; ok {
			expectedParts[arg] = true
		}
	}
	for flag, found := range expectedParts {
		if !found {
			t.Errorf("OpenPopup() did not pass %q flag to tmux", flag)
		}
	}

	// Verify width and height values are present.
	found80pct := 0
	for _, arg := range capturedArgs {
		if arg == "80%" {
			found80pct++
		}
	}
	if found80pct < 2 {
		t.Errorf("OpenPopup() expected at least 2 '80%%' args, got %d in %v", found80pct, capturedArgs)
	}
}

func TestOpenPopup_PassesCommand(t *testing.T) {
	var lastArg string

	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 {
			lastArg = args[len(args)-1]
		}
		return exec.Command("true")
	}
	defer func() { execCommand = origExec }()

	opts := DefaultPopupOptions()
	env := &TmuxEnv{InTmux: true, Major: 3, Minor: 3}
	err := OpenPopup(opts, "mdpop README.md", env)
	if err != nil {
		t.Fatalf("OpenPopup() unexpected error: %v", err)
	}

	if lastArg != "mdpop README.md" {
		t.Errorf("OpenPopup() last arg = %q, want %q", lastArg, "mdpop README.md")
	}
}

func TestOpenPopup_TitleAndStyleWithTmux33(t *testing.T) {
	var capturedArgs []string

	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		capturedArgs = append([]string{name}, args...)
		return exec.Command("true")
	}
	defer func() { execCommand = origExec }()

	opts := DefaultPopupOptions()
	opts.Title = " mdpop: README.md "
	env := &TmuxEnv{InTmux: true, Major: 3, Minor: 3}

	err := OpenPopup(opts, "mdpop README.md", env)
	if err != nil {
		t.Fatalf("OpenPopup() unexpected error: %v", err)
	}

	foundS := false
	foundT := false
	for i, arg := range capturedArgs {
		if arg == "-S" && i+1 < len(capturedArgs) && capturedArgs[i+1] == "fg=#87d7ff" {
			foundS = true
		}
		if arg == "-T" && i+1 < len(capturedArgs) && capturedArgs[i+1] == " mdpop: README.md " {
			foundT = true
		}
	}
	if !foundS {
		t.Errorf("OpenPopup() with tmux 3.3 should pass -S flag, args: %v", capturedArgs)
	}
	if !foundT {
		t.Errorf("OpenPopup() with tmux 3.3 should pass -T flag, args: %v", capturedArgs)
	}
}

func TestOpenPopup_NoTitleWithOldTmux(t *testing.T) {
	var capturedArgs []string

	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		capturedArgs = append([]string{name}, args...)
		return exec.Command("true")
	}
	defer func() { execCommand = origExec }()

	opts := DefaultPopupOptions()
	opts.Title = " mdpop: README.md "
	env := &TmuxEnv{InTmux: true, Major: 3, Minor: 2}

	err := OpenPopup(opts, "mdpop README.md", env)
	if err != nil {
		t.Fatalf("OpenPopup() unexpected error: %v", err)
	}

	for _, arg := range capturedArgs {
		if arg == "-S" || arg == "-T" {
			t.Errorf("OpenPopup() with tmux 3.2 should NOT pass %q flag", arg)
		}
	}
}
