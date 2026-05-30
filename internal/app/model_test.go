package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hideakitokida/mdpop/internal/cli"
	"github.com/hideakitokida/mdpop/internal/platform"
	"github.com/hideakitokida/mdpop/internal/render"
)

// newReadyModel はテスト用にWindowSizeMsgを送った後の状態のModelを作成する。
func newReadyModel(cfg *cli.Config, width, height int) Model {
	m := NewModel(cfg)
	msg := tea.WindowSizeMsg{Width: width, Height: height}
	updated, _ := m.Update(msg)
	return updated.(Model)
}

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

	// PBI-7: ファイルパスなしの場合は ModeSelector になる（ウェルカムメッセージは表示しない）
	if m.filePath != "" {
		t.Errorf("filePath = %q, want empty", m.filePath)
	}
	if m.mode != ModeSelector {
		t.Errorf("mode = %v, want ModeSelector (%v)", m.mode, ModeSelector)
	}
	// Selectorモードではcontentは空（コンテンツはSelectorModelが管理する）
	if m.content != "" {
		t.Errorf("content = %q, want empty in selector mode", m.content)
	}
}

func TestNewModel_MarkdownFileHasRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Hello World"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)

	if m.renderer == nil {
		t.Error("renderer should be non-nil for Markdown file")
	}
	if m.fileType != render.FileTypeMarkdown {
		t.Errorf("fileType = %v, want FileTypeMarkdown", m.fileType)
	}
}

func TestNewModel_RendersMarkdown(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := "# Hello World\n\nSome paragraph text.\n"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)

	// rendered には Glamour でレンダリングされた内容が入っている
	if m.rendered == "" {
		t.Error("rendered should be non-empty for Markdown file")
	}
	if !strings.Contains(m.rendered, "Hello World") {
		t.Errorf("rendered should contain heading text, got: %q", m.rendered)
	}
}

// newPreviewModelForTest はModePreviewのModelをテスト用に作成するヘルパー。
// PBI-7以降、引数なしではModeSelector起動になるため、テストでPreviewモードを
// 明示的に作成するためにこのヘルパーを使用する。
func newPreviewModelForTest(t *testing.T) Model {
	t.Helper()
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Test"), 0644); err != nil {
		t.Fatal(err)
	}
	return NewModel(&cli.Config{FilePath: testFile})
}

func TestUpdate_QuitOnQ(t *testing.T) {
	// ModePreviewでq押下 → quit
	m := newPreviewModelForTest(t)
	// WindowSizeMsgでModePreviewを準備
	m = newReadyModel(&cli.Config{FilePath: m.filePath}, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing q in preview mode")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit)")
	}
}

func TestUpdate_QuitOnCtrlC(t *testing.T) {
	// ModePreviewでCtrl+C → quit
	m := newPreviewModelForTest(t)
	m = newReadyModel(&cli.Config{FilePath: m.filePath}, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyCtrlC}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing ctrl+c in preview mode")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit)")
	}
}

func TestUpdate_QuitOnEsc(t *testing.T) {
	// ModePreviewでEsc → quit
	m := newPreviewModelForTest(t)
	m = newReadyModel(&cli.Config{FilePath: m.filePath}, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyEscape}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing esc in preview mode")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit)")
	}
}

// TestUpdate_QuitOnEsc_ViewportReady はviewport初期化済みの状態でもESCキーが
// viewport.Update()より前に捕捉されることを検証する（PBI-11修正の核心）。
func TestUpdate_QuitOnEsc_ViewportReady(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := "# Title\n\n" + strings.Repeat("line\n", 100) // 長いコンテンツでviewportを有効化
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{FilePath: testFile}
	// viewportがready=trueの状態でモデルを作成
	m := newReadyModel(cfg, 80, 24)

	if !m.ready {
		t.Fatal("model should be ready (viewport initialized)")
	}

	// ESCキーを送る: viewport.Update()より前に処理されてquitするはず
	msg := tea.KeyMsg{Type: tea.KeyEscape}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	if !model.quitting {
		t.Error("quitting should be true after pressing esc with viewport ready (PBI-11 regression)")
	}
	if cmd == nil {
		t.Error("cmd should not be nil (expected tea.Quit) with viewport ready")
	}
}

func TestUpdate_WindowSizeMsg(t *testing.T) {
	// PBI-7: ModePreviewでWindowSizeMsgを受け取るとreadyになる
	m := newPreviewModelForTest(t)

	msg := tea.WindowSizeMsg{Width: 120, Height: 40}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.width != 120 {
		t.Errorf("width = %d, want 120", model.width)
	}
	if model.height != 40 {
		t.Errorf("height = %d, want 40", model.height)
	}
	if !model.ready {
		t.Error("ready should be true after WindowSizeMsg in preview mode")
	}
}

func TestUpdate_WindowSizeMsgUpdatesViewport(t *testing.T) {
	// PBI-7: ModePreviewのViewportがWindowSizeMsgで正しく初期化される
	m := newPreviewModelForTest(t)

	msg := tea.WindowSizeMsg{Width: 100, Height: 30}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	expectedViewportHeight := 30 - headerHeight - footerHeight
	if model.viewport.Height != expectedViewportHeight {
		t.Errorf("viewport.Height = %d, want %d", model.viewport.Height, expectedViewportHeight)
	}
	if model.viewport.Width != 100 {
		t.Errorf("viewport.Width = %d, want 100", model.viewport.Width)
	}
}

func TestUpdate_WindowSizeMsgResize(t *testing.T) {
	// PBI-7: ModePreviewでリサイズが正しく処理される
	m := newPreviewModelForTest(t)

	// 初期サイズ
	msg1 := tea.WindowSizeMsg{Width: 80, Height: 24}
	updated1, _ := m.Update(msg1)
	m = updated1.(Model)

	// リサイズ
	msg2 := tea.WindowSizeMsg{Width: 120, Height: 40}
	updated2, _ := m.Update(msg2)
	model := updated2.(Model)

	if model.width != 120 {
		t.Errorf("width after resize = %d, want 120", model.width)
	}
	if model.viewport.Width != 120 {
		t.Errorf("viewport.Width after resize = %d, want 120", model.viewport.Width)
	}
}

func TestView_LoadingBeforeWindowSize(t *testing.T) {
	// PBI-7: ModePreviewでWindowSizeMsgの前はLoading...を表示する
	m := newPreviewModelForTest(t)

	view := m.View()
	if !strings.Contains(view, "Loading") {
		t.Errorf("preview mode view before WindowSizeMsg should show loading, got: %q", view)
	}
}

func TestView_SelectorModeShowsMdpop(t *testing.T) {
	// PBI-7: ModeSelectorのView()も"mdpop"ヘッダーを含む
	cfg := &cli.Config{}
	m := NewModel(cfg)
	// SelectorモードではWindowSizeMsgなしでもViewが動作する
	view := m.View()
	if !strings.Contains(view, "mdpop") {
		t.Errorf("selector mode view should contain 'mdpop', got: %q", view)
	}
}

func TestView_ContainsHeader(t *testing.T) {
	// ModePreviewのヘッダー確認（ファイルパス付き）
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	view := m.View()
	if !strings.Contains(view, "mdpop") {
		t.Error("preview view should contain 'mdpop' in header")
	}
}

func TestView_ContainsFooter(t *testing.T) {
	// ModePreviewのフッターにquit操作ヒントが含まれる（PBI-11: ESCキー追加後）
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	view := m.View()
	if !strings.Contains(view, "quit") {
		t.Error("preview view should contain 'quit' in footer")
	}
	// PBI-11: フッターにESCキーのヒントが含まれること
	if !strings.Contains(view, "esc") {
		t.Error("preview view should contain 'esc' hint in footer after PBI-11 fix")
	}
}

func TestView_ContainsScrollHints(t *testing.T) {
	// ModePreviewのフッターにscrollヒントが含まれる
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	view := m.View()
	if !strings.Contains(view, "scroll") {
		t.Errorf("preview view should contain scroll hint, got: %q", view)
	}
}

func TestView_ContainsFilePath(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("content"), 0644)

	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	view := m.View()
	// Header may truncate long paths with "...", so check for the filename.
	if !strings.Contains(view, filepath.Base(testFile)) {
		t.Errorf("view should contain file name %q", filepath.Base(testFile))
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

func TestInit_PreviewModeReturnsNil(t *testing.T) {
	// ModePreviewではInit()がnilを返す
	m := newPreviewModelForTest(t)
	cmd := m.Init()
	if cmd != nil {
		t.Error("Init() in preview mode should return nil")
	}
}

func TestInit_SelectorModeReturnsCmd(t *testing.T) {
	// PBI-7: ModeSelectorではInit()がファイルスキャンCmdを返す
	cfg := &cli.Config{}
	m := NewModel(cfg)
	if m.mode != ModeSelector {
		t.Fatalf("expected ModeSelector, got %v", m.mode)
	}
	cmd := m.Init()
	if cmd == nil {
		t.Error("Init() in selector mode should return a scan command (non-nil)")
	}
}

func TestModel_ViewportInitializedOnWindowSizeMsg(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("# Title\nContent\n"), 0644)

	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)

	// ready フラグが false であることを確認
	if m.ready {
		t.Error("ready should be false before WindowSizeMsg")
	}

	// WindowSizeMsg を送る
	msg := tea.WindowSizeMsg{Width: 80, Height: 24}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if !model.ready {
		t.Error("ready should be true after WindowSizeMsg")
	}
	// viewport のコンテンツが設定されていることを確認
	// (viewport の内部 content は非公開のため、View() で間接的に確認)
	view := model.View()
	if view == "Loading..." {
		t.Error("view should not be 'Loading...' after WindowSizeMsg")
	}
}

func TestModel_PlainTextFileNotRenderedWithGlamour(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	content := "plain text content"
	os.WriteFile(testFile, []byte(content), 0644)

	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)

	if m.fileType != render.FileTypePlainText {
		t.Errorf("fileType = %v, want FileTypePlainText", m.fileType)
	}
	// プレーンテキストは生テキストがそのまま rendered に入る
	if m.rendered != content {
		t.Errorf("rendered = %q, want %q for plain text", m.rendered, content)
	}
}

func TestModel_ViewportUsed(t *testing.T) {
	// ModePreviewでViewportが正しいサイズで初期化される
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	// viewport が初期化されていることを確認 (幅と高さで確認)
	if m.viewport.Width != 80 {
		t.Errorf("viewport.Width = %d, want 80", m.viewport.Width)
	}
	expectedH := 24 - headerHeight - footerHeight
	if m.viewport.Height != expectedH {
		t.Errorf("viewport.Height = %d, want %d", m.viewport.Height, expectedH)
	}
}

// ── PBI-8: スクロール操作テスト ────────────────────────────────────────────

// newLongContentModel は多数の行を持つコンテンツでReadyなModelを作る。
// スクロールテストで viewportの高さより多いコンテンツが必要なため。
func newLongContentModel(t *testing.T, width, height int) Model {
	t.Helper()
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "long.txt")
	// 100行のコンテンツを生成（viewport高さは24-2=22行なので確実にスクロール可能）
	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, strings.Repeat("line content ", 3))
	}
	content := strings.Join(lines, "\n")
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{FilePath: testFile}
	return newReadyModel(cfg, width, height)
}

func TestCountLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty string", "", 0},
		{"single line no newline", "hello", 1},
		{"single line with newline", "hello\n", 2},
		{"two lines", "hello\nworld", 2},
		{"three lines", "a\nb\nc", 3},
		{"only newline", "\n", 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := countLines(tc.input)
			if got != tc.want {
				t.Errorf("countLines(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestRenderScrollBar_Empty(t *testing.T) {
	got := renderScrollBar(0, 0.5)
	if got != "" {
		t.Errorf("renderScrollBar(0, 0.5) should return empty, got %q", got)
	}
}

func TestRenderScrollBar_ContainsBlocks(t *testing.T) {
	got := renderScrollBar(5, 0.0)
	if !strings.Contains(got, "█") {
		t.Errorf("renderScrollBar should contain '█', got %q", got)
	}
	if !strings.Contains(got, "░") {
		t.Errorf("renderScrollBar should contain '░', got %q", got)
	}
}

func TestRenderScrollBar_Height(t *testing.T) {
	height := 8
	got := renderScrollBar(height, 0.5)
	// 各行に改行があるので行数 = 改行の数
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != height {
		t.Errorf("renderScrollBar(%d, ...) line count = %d, want %d", height, len(lines), height)
	}
}

func TestScrollDown_J(t *testing.T) {
	m := newLongContentModel(t, 80, 24)
	initialOffset := m.viewport.YOffset

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset <= initialOffset {
		t.Errorf("j key: YOffset should increase, got %d (was %d)", model.viewport.YOffset, initialOffset)
	}
}

func TestScrollUp_K(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	// まず j で数行下に移動
	for i := 0; i < 5; i++ {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}
	afterDown := m.viewport.YOffset
	if afterDown == 0 {
		t.Skip("could not scroll down, content may be too short")
	}

	// k で1行上に戻る
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset >= afterDown {
		t.Errorf("k key: YOffset should decrease, got %d (was %d)", model.viewport.YOffset, afterDown)
	}
}

func TestScrollDown_Arrow(t *testing.T) {
	m := newLongContentModel(t, 80, 24)
	initialOffset := m.viewport.YOffset

	msg := tea.KeyMsg{Type: tea.KeyDown}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset <= initialOffset {
		t.Errorf("down arrow: YOffset should increase, got %d (was %d)", model.viewport.YOffset, initialOffset)
	}
}

func TestScrollUp_Arrow(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	// まず下に移動
	for i := 0; i < 5; i++ {
		msg := tea.KeyMsg{Type: tea.KeyDown}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}
	afterDown := m.viewport.YOffset
	if afterDown == 0 {
		t.Skip("could not scroll down")
	}

	msg := tea.KeyMsg{Type: tea.KeyUp}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset >= afterDown {
		t.Errorf("up arrow: YOffset should decrease, got %d (was %d)", model.viewport.YOffset, afterDown)
	}
}

func TestScrollHalfPageDown_CtrlD(t *testing.T) {
	m := newLongContentModel(t, 80, 24)
	initialOffset := m.viewport.YOffset

	msg := tea.KeyMsg{Type: tea.KeyCtrlD}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	// 半ページ分 (viewport.Height/2) 増えることを確認
	halfPage := m.viewport.Height / 2
	expected := initialOffset + halfPage
	if model.viewport.YOffset < expected {
		t.Errorf("Ctrl+d: YOffset should be at least %d, got %d", expected, model.viewport.YOffset)
	}
}

func TestScrollHalfPageUp_CtrlU(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	// まず Ctrl+d で下に移動
	msg := tea.KeyMsg{Type: tea.KeyCtrlD}
	updated, _ := m.Update(msg)
	m = updated.(Model)
	afterDown := m.viewport.YOffset
	if afterDown == 0 {
		t.Skip("could not scroll half page down")
	}

	msg = tea.KeyMsg{Type: tea.KeyCtrlU}
	updated, _ = m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset >= afterDown {
		t.Errorf("Ctrl+u: YOffset should decrease, got %d (was %d)", model.viewport.YOffset, afterDown)
	}
}

func TestScrollHalfPageDown_PgDown(t *testing.T) {
	m := newLongContentModel(t, 80, 24)
	initialOffset := m.viewport.YOffset

	msg := tea.KeyMsg{Type: tea.KeyPgDown}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset <= initialOffset {
		t.Errorf("PgDown: YOffset should increase, got %d (was %d)", model.viewport.YOffset, initialOffset)
	}
}

func TestScrollHalfPageUp_PgUp(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	// まず PgDown で下に移動
	msg := tea.KeyMsg{Type: tea.KeyPgDown}
	updated, _ := m.Update(msg)
	m = updated.(Model)
	afterDown := m.viewport.YOffset
	if afterDown == 0 {
		t.Skip("could not scroll page down")
	}

	msg = tea.KeyMsg{Type: tea.KeyPgUp}
	updated, _ = m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset >= afterDown {
		t.Errorf("PgUp: YOffset should decrease, got %d (was %d)", model.viewport.YOffset, afterDown)
	}
}

func TestScrollGotoTop_g(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	// まず下に移動してからgで先頭へ
	for i := 0; i < 10; i++ {
		msg := tea.KeyMsg{Type: tea.KeyDown}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset != 0 {
		t.Errorf("g key: YOffset should be 0 (top), got %d", model.viewport.YOffset)
	}
}

func TestScrollGotoBottom_G(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	// コンテンツが viewport より長いのでYOffset > 0になるはず
	if model.viewport.YOffset == 0 {
		t.Error("G key: YOffset should be > 0 when content is longer than viewport")
	}
}

func TestScrollGotoTop_Home(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	// 下に移動してからHomeで先頭へ
	for i := 0; i < 10; i++ {
		msg := tea.KeyMsg{Type: tea.KeyDown}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}

	msg := tea.KeyMsg{Type: tea.KeyHome}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.viewport.YOffset != 0 {
		t.Errorf("Home key: YOffset should be 0, got %d", model.viewport.YOffset)
	}
}

func TestScrollGotoBottom_End(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyEnd}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	// コンテンツが viewport より長いのでYOffset > 0になるはず
	if model.viewport.YOffset == 0 {
		t.Error("End key: YOffset should be > 0 when content is longer than viewport")
	}
}

func TestView_ScrollIndicator(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	view := m.View()
	if !strings.Contains(view, "█") && !strings.Contains(view, "░") {
		t.Errorf("view should contain scroll indicator characters '█' or '░', got view without them")
	}
}

func TestView_ScrollStatus(t *testing.T) {
	m := newLongContentModel(t, 80, 24)

	view := m.View()
	// フッターに "%数字%" 形式のパーセント表示が含まれる
	if !strings.Contains(view, "%") {
		t.Errorf("view should contain scroll percentage in footer, got: %q", view)
	}
	// フッターに "行" という文字が含まれる（行数表示）
	if !strings.Contains(view, "行") {
		t.Errorf("view should contain line count in footer (行), got without it")
	}
}

func TestScrollNotReadyBeforeWindowSize(t *testing.T) {
	// WindowSizeMsg前はスクロールキーを押しても何も起きない（panicしない）
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := NewModel(cfg)

	// ready = false の状態でスクロールキーを送る
	msg := tea.KeyMsg{Type: tea.KeyDown}
	updated, cmd := m.Update(msg)
	model := updated.(Model)

	// panicしないこと、quittingでないこと
	if model.quitting {
		t.Error("should not quit on scroll key before ready")
	}
	if cmd != nil {
		// tea.Quit以外のcmdは問題なし
	}
}

// ── PBI-12: yキークリップボードコピーテスト ───────────────────────────────

func TestUpdate_YKey_SetsCopyStatus(t *testing.T) {
	// ModePreviewでyキーを押すとcopyStatusが"Copied!"になる
	restore := platform.OverrideClipboardWriter(func(string) error { return nil })
	defer restore()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	content := "Hello, World!\nThis is the file content."
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.copyStatus != "Copied!" {
		t.Errorf("copyStatus = %q, want %q after y key press", model.copyStatus, "Copied!")
	}
	// quittingはfalseのまま（yキーは終了しない）
	if model.quitting {
		t.Error("quitting should be false after y key press (only copy, not quit)")
	}
}

func TestUpdate_YKey_CopyFailed(t *testing.T) {
	// クリップボード書き込みが失敗した場合、copyStatusが"Copy failed"になる
	restore := platform.OverrideClipboardWriter(func(string) error {
		return fmt.Errorf("clipboard unavailable")
	})
	defer restore()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
	updated, _ := m.Update(msg)
	model := updated.(Model)

	if model.copyStatus != "Copy failed" {
		t.Errorf("copyStatus = %q, want %q when clipboard fails", model.copyStatus, "Copy failed")
	}
}

func TestUpdate_YKey_ReturnsClearCmd(t *testing.T) {
	// yキー押下後にclearCopyStatusAfterコマンドが返る（nil でない）
	restore := platform.OverrideClipboardWriter(func(string) error { return nil })
	defer restore()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
	_, cmd := m.Update(msg)

	if cmd == nil {
		t.Error("cmd should not be nil after y key press (clearCopyStatusAfter should be returned)")
	}
}

func TestUpdate_ClearCopyStatusMsg_ClearsStatus(t *testing.T) {
	// clearCopyStatusMsg 受信後に copyStatus が空文字列になる
	restore := platform.OverrideClipboardWriter(func(string) error { return nil })
	defer restore()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	// まずyキーでcopyStatusを設定する
	yMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
	updated, _ := m.Update(yMsg)
	m = updated.(Model)

	if m.copyStatus != "Copied!" {
		t.Fatalf("copyStatus should be 'Copied!' before clear, got %q", m.copyStatus)
	}

	// clearCopyStatusMsgを送信
	clearMsg := clearCopyStatusMsg{}
	updated, cmd := m.Update(clearMsg)
	model := updated.(Model)

	if model.copyStatus != "" {
		t.Errorf("copyStatus = %q after clearCopyStatusMsg, want empty string", model.copyStatus)
	}
	if cmd != nil {
		t.Error("cmd should be nil after clearCopyStatusMsg")
	}
}

func TestView_FooterShowsCopyHint(t *testing.T) {
	// 通常フッターに "y" と "copy" が含まれる
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	view := m.View()
	if !strings.Contains(view, "y: copy") {
		t.Errorf("footer should contain 'y: copy', got view without it")
	}
}

func TestView_FooterShowsCopied(t *testing.T) {
	// copyStatus == "Copied!" のとき View() のフッターが "Copied!" を含む
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("content"), 0644)
	cfg := &cli.Config{FilePath: testFile}
	m := newReadyModel(cfg, 80, 24)

	// copyStatusを直接設定して確認する
	m.copyStatus = "Copied!"
	view := m.View()

	if !strings.Contains(view, "Copied!") {
		t.Errorf("footer should contain 'Copied!' when copyStatus is set, got: %q", view)
	}
	// 通常のフッターヒント（y: copy）は非表示になる
	if strings.Contains(view, "y: copy") {
		t.Error("footer should NOT show 'y: copy' when 'Copied!' status is active")
	}
}
