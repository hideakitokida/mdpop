package app

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hideaki/mdpop/internal/cli"
)

// Model is the Bubbletea application model.
type Model struct {
	filePath string
	content  string
	width    int
	height   int
	quitting bool
	err      error
}

// NewModel creates a new Model from CLI config.
func NewModel(cfg *cli.Config) Model {
	m := Model{
		filePath: cfg.FilePath,
	}

	if cfg.FilePath != "" {
		data, err := os.ReadFile(cfg.FilePath)
		if err != nil {
			m.err = fmt.Errorf("could not read file %q: %w", cfg.FilePath, err)
		} else {
			m.content = string(data)
		}
	} else {
		m.content = welcomeMessage
	}

	return m
}

const welcomeMessage = `  Welcome to mdpop!

  Usage: mdpop <filepath>

  Press q to quit.`

// Init returns the initial command.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

// View renders the current model state.
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	headerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#383838")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1).
		Width(m.width)

	footerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#383838")).
		Foreground(lipgloss.Color("#888888")).
		Padding(0, 1).
		Width(m.width)

	contentStyle := lipgloss.NewStyle().
		Padding(0, 2)

	// Header
	headerText := "mdpop"
	if m.filePath != "" {
		headerText += "  " + m.filePath
	}
	header := headerStyle.Render(headerText)

	// Footer
	footer := footerStyle.Render("q: quit  esc: quit")

	// Content
	var body string
	if m.err != nil {
		body = fmt.Sprintf("  Error: %v\n\n  Press q to quit.", m.err)
	} else {
		body = m.content
	}

	content := contentStyle.Render(body)

	// Compute available height for content
	contentHeight := m.height - 2 // header + footer
	if contentHeight < 0 {
		contentHeight = 0
	}

	contentAreaStyle := lipgloss.NewStyle().
		Height(contentHeight)

	return header + "\n" + contentAreaStyle.Render(content) + "\n" + footer
}
