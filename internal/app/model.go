package app

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hideakitokida/mdpop/internal/cli"
	"github.com/hideakitokida/mdpop/internal/platform"
	"github.com/hideakitokida/mdpop/internal/render"
	"github.com/hideakitokida/mdpop/internal/ui"
)

// AppMode はアプリケーションの表示モードを表す。
type AppMode int

const (
	// ModeSelector はファイル選択画面を表す。
	ModeSelector AppMode = iota
	// ModePreview はファイルプレビュー画面を表す。
	ModePreview
	// ModeDiff はGit diff横並び表示画面を表す。
	ModeDiff
)

// Model is the Bubbletea application model.
type Model struct {
	// モード
	mode AppMode

	// プレビュー用フィールド (ModePreview)
	filePath     string
	content      string               // 元のファイル内容
	rendered     string               // レンダリング済みコンテンツ
	fileType     render.FileType      // ファイル種別
	viewport     viewport.Model       // スクロール可能なビューポート
	renderer     *render.Renderer     // Markdownレンダラー
	codeRenderer *render.CodeRenderer // ソースコードレンダラー
	ready        bool                 // WindowSizeMsgを受け取ったか
	renderErr    error                // レンダリングエラー (表示継続のため別管理)

	// ファイル選択用フィールド (ModeSelector)
	selector ui.SelectorModel

	// コピーフィードバック (ModePreview/ModeDiff)
	copyStatus string // "Copied!" または "" — フッターに一時表示するメッセージ

	// Git diff (ModeDiff)
	diffContent    string // side-by-side レンダリング済み
	diffLines      []render.DiffLine
	diffAvailable  bool // git diff が利用可能
	previewYOffset int  // プレビューに戻るときの復元用

	// 共通フィールド
	width    int
	height   int
	quitting bool
	err      error
}

// clearCopyStatusMsg はcopyStatusを消去するタイマーメッセージ。
// clearCopyStatusAfter によって2秒後に送信される。
type clearCopyStatusMsg struct{}

// clearCopyStatusAfter は指定時間後に clearCopyStatusMsg を送るコマンドを返す。
func clearCopyStatusAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return clearCopyStatusMsg{}
	})
}

// headerHeight と footerHeight は固定の行数。
const (
	headerHeight = 1
	footerHeight = 1
)

// NewModel creates a new Model from CLI config.
// cfg.FilePath が空の場合はファイル選択UI (ModeSelector) を起動する。
// cfg.FilePath が指定されている場合はプレビュー画面 (ModePreview) を起動する。
func NewModel(cfg *cli.Config) Model {
	if cfg.FilePath == "" {
		// ファイル選択モード
		return Model{
			mode:     ModeSelector,
			selector: ui.NewSelectorModel("."),
		}
	}

	// プレビューモード
	m := Model{
		mode:     ModePreview,
		filePath: cfg.FilePath,
	}

	data, err := os.ReadFile(cfg.FilePath)
	if err != nil {
		m.err = fmt.Errorf("could not read file %q: %w", cfg.FilePath, err)
		m.content = ""
	} else {
		m.content = string(data)
		m.fileType = render.DetectFileType(cfg.FilePath)
	}

	// レンダラーを初期化（初期幅は0、WindowSizeMsgで更新される）
	if m.err == nil {
		r, err := render.NewRenderer(80)
		if err != nil {
			m.renderErr = fmt.Errorf("renderer initialization failed: %w", err)
		} else {
			m.renderer = r
		}
		// コードレンダラーを初期化
		m.codeRenderer = render.NewCodeRenderer(80)
		// 初期レンダリング（幅確定前のプレースホルダーとして）
		m.rendered = m.renderContent()
	}

	// Git diff の可否を事前チェック
	if m.err == nil && platform.IsGitTracked(m.filePath) && platform.GitFileChanged(m.filePath) {
		m.diffAvailable = true
	}

	return m
}

// newPreviewModel は選択されたファイルパスからプレビューモデルを作成する内部関数。
func newPreviewModel(filePath string, width, height int) Model {
	cfg := &cli.Config{FilePath: filePath}
	m := NewModel(cfg)
	m.width = width
	m.height = height
	// WindowSizeMsgを模倣してviewportを初期化する
	if width > 0 && height > 0 {
		vpHeight := height - headerHeight - footerHeight
		if vpHeight < 0 {
			vpHeight = 0
		}
		m.viewport = viewport.New(width, vpHeight)
		m.viewport.YPosition = headerHeight
		if m.renderer != nil {
			if err := m.renderer.SetWidth(width); err != nil {
				m.renderErr = err
			} else {
				m.rendered = m.renderContent()
			}
		}
		m.viewport.SetContent(m.rendered)
		m.ready = true
	}
	return m
}

// renderContent は現在の状態に応じてコンテンツをレンダリングする。
// Markdownファイルは Glamour でレンダリングし、コードファイルは Chroma でハイライトし、
// それ以外は生テキストを返す。
func (m *Model) renderContent() string {
	if m.content == "" {
		return ""
	}
	switch m.fileType {
	case render.FileTypeMarkdown:
		if m.renderer == nil {
			return m.content
		}
		out, err := m.renderer.Render(m.content)
		if err != nil {
			m.renderErr = fmt.Errorf("render failed: %w", err)
			return m.content // エラー時は生テキストにフォールバック
		}
		m.renderErr = nil
		return out
	case render.FileTypeCode:
		if m.codeRenderer == nil {
			return m.content
		}
		lang := render.DetectLanguage(m.filePath)
		out, err := m.codeRenderer.RenderWithLineNumbers(m.content, lang)
		if err != nil {
			m.renderErr = fmt.Errorf("code render failed: %w", err)
			return m.content // エラー時は生テキストにフォールバック
		}
		m.renderErr = nil
		return out
	default:
		return m.content
	}
}

// countLines はレンダリング済みコンテンツの行数を数える。
func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// renderScrollBar はviewportの高さとスクロール位置に応じた
// 縦スクロールバー文字列を返す。
// '█' (U+2588) = 現在位置ブロック
// '░' (U+2591) = 非現在位置ブロック
func renderScrollBar(height int, percent float64) string {
	if height <= 0 {
		return ""
	}
	activeRow := int(percent * float64(height-1))
	var sb strings.Builder
	for i := 0; i < height; i++ {
		if i == activeRow {
			sb.WriteString("█\n")
		} else {
			sb.WriteString("░\n")
		}
	}
	return sb.String()
}

// Init returns the initial command.
func (m Model) Init() tea.Cmd {
	if m.mode == ModeSelector {
		return m.selector.Init()
	}
	return nil
}

// Update handles messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case ModeSelector:
		return m.updateSelector(msg)
	case ModeDiff:
		return m.updateDiff(msg)
	default:
		return m.updatePreview(msg)
	}
}

// updateSelector はModeSelector時のUpdate処理を行う。
func (m Model) updateSelector(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.selector, cmd = m.selector.Update(msg)

	// セレクターがキャンセルされた
	if m.selector.Quitting {
		m.quitting = true
		return m, tea.Quit
	}

	// ファイルが選択された → プレビューモードに遷移
	if m.selector.Chosen != "" {
		// 現在の画面サイズを使ってプレビューモデルを構築
		preview := newPreviewModel(m.selector.Chosen, m.width, m.height)
		return preview, nil
	}

	// WindowSizeMsgはメインモデルでも受け取っておく
	if wm, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = wm.Width
		m.height = wm.Height
	}

	return m, cmd
}

// updatePreview はModePreview時のUpdate処理を行う。
// スクロールキーはすべて明示的に処理し、viewport.Update()への委譲は行わない。
// これにより viewport のデフォルトキーバインドとの競合を防ぐ。
func (m Model) updatePreview(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case clearCopyStatusMsg:
		// コピーフィードバックを消去する
		m.copyStatus = ""
		return m, nil

	case tea.KeyMsg:
		// 終了キーを最初に処理する。
		// msg.Type による判定はターミナル差異に影響されない。
		// ESCキーは viewport が先に消費する可能性があるため、ここで優先的に処理する。
		switch msg.Type {
		case tea.KeyEsc:
			m.quitting = true
			return m, tea.Quit
		case tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit
		case tea.KeyRunes:
			switch string(msg.Runes) {
			case "q":
				m.quitting = true
				return m, tea.Quit
			case "y":
				// ファイル全体の生テキストをクリップボードにコピーする。
				if err := platform.WriteToClipboard(m.content); err != nil {
					m.copyStatus = "Copy failed"
				} else {
					m.copyStatus = "Copied!"
				}
				return m, clearCopyStatusAfter(2 * time.Second)
			case "d":
				// Git diff モードに切り替え
				if m.diffAvailable {
					return m.switchToDiff()
				}
			}
		}

		// スクロールキーの処理（readyな場合のみ）
		if m.ready {
			switch msg.Type {
			case tea.KeyUp:
				m.viewport.LineUp(1)
			case tea.KeyDown:
				m.viewport.LineDown(1)
			case tea.KeyPgUp:
				m.viewport.HalfViewUp()
			case tea.KeyPgDown:
				m.viewport.HalfViewDown()
			case tea.KeyHome:
				m.viewport.GotoTop()
			case tea.KeyEnd:
				m.viewport.GotoBottom()
			case tea.KeyCtrlU:
				m.viewport.HalfViewUp()
			case tea.KeyCtrlD:
				m.viewport.HalfViewDown()
			case tea.KeyRunes:
				switch string(msg.Runes) {
				case "k":
					m.viewport.LineUp(1)
				case "j":
					m.viewport.LineDown(1)
				case "g":
					m.viewport.GotoTop()
				case "G":
					m.viewport.GotoBottom()
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		viewportHeight := msg.Height - headerHeight - footerHeight
		if viewportHeight < 0 {
			viewportHeight = 0
		}

		if !m.ready {
			// 初回のWindowSizeMsgでviewportを初期化する
			m.viewport = viewport.New(msg.Width, viewportHeight)
			m.viewport.YPosition = headerHeight
			// レンダラーの幅をターミナル幅に合わせて再作成
			if m.renderer != nil {
				if err := m.renderer.SetWidth(msg.Width); err != nil {
					m.renderErr = err
				} else {
					m.rendered = m.renderContent()
				}
			}
			m.viewport.SetContent(m.rendered)
			m.ready = true
		} else {
			// リサイズ時はviewportサイズを更新し、必要なら再レンダリング
			oldWidth := m.viewport.Width
			m.viewport.Width = msg.Width
			m.viewport.Height = viewportHeight
			// 幅が変わった場合のみ再レンダリング
			if m.renderer != nil && oldWidth != msg.Width {
				if err := m.renderer.SetWidth(msg.Width); err != nil {
					m.renderErr = err
				} else {
					m.rendered = m.renderContent()
					m.viewport.SetContent(m.rendered)
				}
			}
		}

	}

	return m, nil
}

// switchToDiff はプレビューモードからDiffモードに切り替える。
func (m Model) switchToDiff() (tea.Model, tea.Cmd) {
	if m.diffContent == "" {
		diffOutput, err := platform.GitDiffUnified(m.filePath)
		if err != nil || diffOutput == "" {
			m.diffAvailable = false
			return m, nil
		}
		rawLines := render.ParseUnifiedDiff(diffOutput)
		m.diffLines = render.AlignDiffLines(rawLines)
		m.diffContent = render.RenderSideBySide(m.diffLines, m.width)
	}
	m.previewYOffset = m.viewport.YOffset
	m.mode = ModeDiff
	m.viewport.SetContent(m.diffContent)
	m.viewport.GotoTop()
	return m, nil
}

// updateDiff はModeDiff時のUpdate処理を行う。
func (m Model) updateDiff(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case clearCopyStatusMsg:
		m.copyStatus = ""
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			// プレビューに戻る
			m.mode = ModePreview
			m.viewport.SetContent(m.rendered)
			m.viewport.YOffset = m.previewYOffset
			return m, nil
		case tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit
		case tea.KeyRunes:
			switch string(msg.Runes) {
			case "d", "q":
				m.mode = ModePreview
				m.viewport.SetContent(m.rendered)
				m.viewport.YOffset = m.previewYOffset
				return m, nil
			case "y":
				if err := platform.WriteToClipboard(m.content); err != nil {
					m.copyStatus = "Copy failed"
				} else {
					m.copyStatus = "Copied!"
				}
				return m, clearCopyStatusAfter(2 * time.Second)
			}
		}

		// スクロールキー（プレビューと同じ）
		if m.ready {
			switch msg.Type {
			case tea.KeyUp:
				m.viewport.LineUp(1)
			case tea.KeyDown:
				m.viewport.LineDown(1)
			case tea.KeyPgUp:
				m.viewport.HalfViewUp()
			case tea.KeyPgDown:
				m.viewport.HalfViewDown()
			case tea.KeyHome:
				m.viewport.GotoTop()
			case tea.KeyEnd:
				m.viewport.GotoBottom()
			case tea.KeyCtrlU:
				m.viewport.HalfViewUp()
			case tea.KeyCtrlD:
				m.viewport.HalfViewDown()
			case tea.KeyRunes:
				switch string(msg.Runes) {
				case "k":
					m.viewport.LineUp(1)
				case "j":
					m.viewport.LineDown(1)
				case "g":
					m.viewport.GotoTop()
				case "G":
					m.viewport.GotoBottom()
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		viewportHeight := msg.Height - headerHeight - footerHeight
		if viewportHeight < 0 {
			viewportHeight = 0
		}
		m.viewport.Width = msg.Width
		m.viewport.Height = viewportHeight
		// Diff を新しい幅で再レンダリング
		if len(m.diffLines) > 0 {
			m.diffContent = render.RenderSideBySide(m.diffLines, msg.Width)
			m.viewport.SetContent(m.diffContent)
		}
	}

	return m, nil
}

// View renders the current model state.
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	// ModeSelector の場合はセレクターのViewを返す
	if m.mode == ModeSelector {
		return m.selector.View()
	}

	// ModePreview / ModeDiff の処理
	if !m.ready {
		return "Loading..."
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

	// Header
	headerText := "mdpop"
	if m.filePath != "" {
		pathDisplay := m.filePath
		// "mdpop  " (7) + padding (2) = 9 chars overhead; preserve filename with "..."
		maxPathLen := m.width - 9
		if maxPathLen > 0 && len(pathDisplay) > maxPathLen && maxPathLen > 3 {
			pathDisplay = "..." + pathDisplay[len(pathDisplay)-(maxPathLen-3):]
		}
		headerText += "  " + pathDisplay
	}
	if m.mode == ModeDiff {
		headerText += "  [DIFF]"
	}
	if m.renderErr != nil && m.mode != ModeDiff {
		headerText += "  [render error: " + m.renderErr.Error() + "]"
	}
	header := headerStyle.Render(headerText)

	// Error content
	if m.err != nil {
		errContent := fmt.Sprintf("  Error: %v\n\n  Press q to quit.", m.err)
		errStyle := lipgloss.NewStyle().Height(m.viewport.Height)
		footer := footerStyle.Render("q/esc: quit")
		return header + "\n" + errStyle.Render(errContent) + "\n" + footer
	}

	// スクロール位置情報
	var currentContent string
	if m.mode == ModeDiff {
		currentContent = m.diffContent
	} else {
		currentContent = m.rendered
	}
	totalLines := countLines(currentContent)
	percent := m.viewport.ScrollPercent()
	currentLine := m.viewport.YOffset + m.viewport.Height
	if currentLine > totalLines {
		currentLine = totalLines
	}

	// フッター
	scrollInfo := fmt.Sprintf("  %d%%  (%d/%d行)", int(percent*100), currentLine, totalLines)
	var footerText string
	if m.mode == ModeDiff {
		footerText = "d/esc: back  ↑↓jk: scroll  y: copy" + scrollInfo
	} else {
		diffHint := ""
		if m.diffAvailable {
			diffHint = "  d: diff"
		}
		footerText = "q/esc: quit  ↑↓jk: scroll  g/G: top/end  y: copy" + diffHint + scrollInfo
	}
	if m.copyStatus != "" {
		footerText = m.copyStatus
	}
	footer := footerStyle.Render(footerText)

	// スクロールバー
	scrollBar := renderScrollBar(m.viewport.Height, percent)
	scrollBarStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))

	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.viewport.View(),
		scrollBarStyle.Render(scrollBar),
	)

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		content,
		footer,
	)
}
