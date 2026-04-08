package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hideaki/mdpop/internal/cli"
)

func TestNewModel_WithFilePath(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Hello World"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)

	if m.filePath != testFile {
		t.Errorf("filePath = %q, want %q", m.filePath, testFile)
	}
	if m.content != "# Hello World" {
		t.Errorf("content = %q, want %q", m.content, "# Hello World")
	}
	if m.err != nil {
		t.Errorf("unexpected error: %v", m.err)
	}
}

func TestNewModel_WithoutFilePath(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)

	if m.filePath != "" {
		t.Errorf("filePath = %q, want empty", m.filePath)
	}
	if !strings.Contains(m.content, "Welcome to mdpop") {
		t.Errorf("content should contain welcome message, got: %q", m.content)
	}
}

func TestUpdate_QuitOnQ(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing q")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit)")
	}
}

func TestUpdate_QuitOnCtrlC(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)

	msg := tea.KeyMsg{Type: tea.KeyCtrlC}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing ctrl+c")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit)")
	}
}

func TestUpdate_QuitOnEsc(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)

	msg := tea.KeyMsg{Type: tea.KeyEscape}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing esc")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit)")
	}
}

func TestUpdate_WindowSizeMsg(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)

	msg := tea.WindowSizeMsg{Width: 120, Height: 40}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if model.width != 120 {
		t.Errorf("width = %d, want 120", model.width)
	}
	if model.height != 40 {
		t.Errorf("height = %d, want 40", model.height)
	}
	if cmd != nil {
		t.Error("cmd should be nil for WindowSizeMsg")
	}
}

func TestView_ContainsHeader(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)
	m.width = 80
	m.height = 24

	view := m.View()
	if !strings.Contains(view, "mdpop") {
		t.Error("view should contain 'mdpop' in header")
	}
}

func TestView_ContainsFooter(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)
	m.width = 80
	m.height = 24

	view := m.View()
	if !strings.Contains(view, "q: quit") {
		t.Error("view should contain 'q: quit' in footer")
	}
}

func TestView_ContainsFilePath(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("content"), 0644)

	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)
	m.width = 80
	m.height = 24

	view := m.View()
	if !strings.Contains(view, testFile) {
		t.Errorf("view should contain file path %q", testFile)
	}
}

func TestView_EmptyWhenQuitting(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)
	m.quitting = true

	view := m.View()
	if view != "" {
		t.Errorf("view should be empty when quitting, got: %q", view)
	}
}

func TestInit_ReturnsNil(t *testing.T) {
	cfg := &cli.Config{}
	m := NewModel(cfg)

	cmd := m.Init()
	if cmd != nil {
		t.Error("Init() should return nil in Sprint 1")
	}
}
