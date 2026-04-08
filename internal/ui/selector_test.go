package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// testFiles はテスト用のファイルエントリリスト。
var testFiles = []FileEntry{
	{Path: "README.md", Tier: 1},
	{Path: "internal/app/model.go", Tier: 1},
	{Path: "internal/cli/cli.go", Tier: 1},
	{Path: "main.go", Tier: 1},
	{Path: "notes.txt", Tier: 2},
	{Path: "data.csv", Tier: 2},
}

// newTestSelector はテスト用の初期化済み SelectorModel を返す。
func newTestSelector() SelectorModel {
	m := NewSelectorModel(".")
	// FilesScannedMsg を送ってファイルリストを設定
	m, _ = m.Update(FilesScannedMsg{Files: testFiles})
	// 画面サイズを設定
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

func TestFilterFiles_EmptyQuery(t *testing.T) {
	result := filterFiles(testFiles, "")
	if len(result) != len(testFiles) {
		t.Errorf("filterFiles with empty query should return all files, got %d want %d",
			len(result), len(testFiles))
	}
}

func TestFilterFiles_MatchesSubstring(t *testing.T) {
	result := filterFiles(testFiles, "cli")
	if len(result) != 1 {
		t.Errorf("filterFiles('cli') should return 1 result, got %d: %v", len(result), result)
	}
	if len(result) > 0 && result[0].Path != "internal/cli/cli.go" {
		t.Errorf("filterFiles('cli') result = %q, want internal/cli/cli.go", result[0].Path)
	}
}

func TestFilterFiles_CaseInsensitive(t *testing.T) {
	result1 := filterFiles(testFiles, "readme")
	result2 := filterFiles(testFiles, "README")
	result3 := filterFiles(testFiles, "ReadMe")

	if len(result1) != 1 || len(result2) != 1 || len(result3) != 1 {
		t.Errorf("filterFiles should be case-insensitive: 'readme'=%d 'README'=%d 'ReadMe'=%d",
			len(result1), len(result2), len(result3))
	}
}

func TestFilterFiles_NoMatch(t *testing.T) {
	result := filterFiles(testFiles, "xyznotexist")
	if len(result) != 0 {
		t.Errorf("filterFiles with no match should return empty slice, got %d", len(result))
	}
}

func TestFilterFiles_PreservesTierOrder(t *testing.T) {
	// "go" で絞り込むと tier1 ファイルが先に来るはず
	result := filterFiles(testFiles, "go")
	for i := 0; i < len(result)-1; i++ {
		if result[i].Tier > result[i+1].Tier {
			t.Errorf("tier order violated at index %d: %d > %d (paths: %s, %s)",
				i, result[i].Tier, result[i+1].Tier, result[i].Path, result[i+1].Path)
		}
	}
}

func TestFilterFiles_DoesNotMutateOriginal(t *testing.T) {
	original := make([]FileEntry, len(testFiles))
	copy(original, testFiles)

	_ = filterFiles(testFiles, "go")

	for i, f := range testFiles {
		if f.Path != original[i].Path || f.Tier != original[i].Tier {
			t.Errorf("filterFiles mutated original at index %d", i)
		}
	}
}

func TestSelectorModel_Init(t *testing.T) {
	m := NewSelectorModel(".")
	cmd := m.Init()
	if cmd == nil {
		t.Error("Init() should return a non-nil Cmd (file scan)")
	}
}

func TestSelectorModel_FilesScannedMsg(t *testing.T) {
	m := NewSelectorModel(".")
	files := []FileEntry{
		{Path: "test.md", Tier: 1},
		{Path: "test.go", Tier: 1},
	}

	m, _ = m.Update(FilesScannedMsg{Files: files})

	if len(m.files) != 2 {
		t.Errorf("files count = %d, want 2", len(m.files))
	}
	if len(m.filtered) != 2 {
		t.Errorf("filtered count = %d, want 2", len(m.filtered))
	}
}

func TestSelectorModel_TypeToFilter(t *testing.T) {
	m := newTestSelector()

	// "cli" とタイプして絞り込む
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})

	if m.query != "cli" {
		t.Errorf("query = %q, want cli", m.query)
	}
	if len(m.filtered) != 1 {
		t.Errorf("filtered count = %d, want 1 after query 'cli'", len(m.filtered))
	}
}

func TestSelectorModel_BackspaceDeletesQuery(t *testing.T) {
	m := newTestSelector()

	// "abc" とタイプした後 Backspace
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if m.query != "abc" {
		t.Errorf("query after typing = %q, want abc", m.query)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if m.query != "ab" {
		t.Errorf("query after backspace = %q, want ab", m.query)
	}
}

func TestSelectorModel_BackspaceOnEmptyQuery(t *testing.T) {
	m := newTestSelector()

	// 空クエリに対して Backspace はpanicしない
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if m.query != "" {
		t.Errorf("query after backspace on empty = %q, want empty", m.query)
	}
}

func TestSelectorModel_DownKeyMovesCursor(t *testing.T) {
	m := newTestSelector()

	if m.cursor != 0 {
		t.Errorf("initial cursor = %d, want 0", m.cursor)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Errorf("cursor after down = %d, want 1", m.cursor)
	}
}

func TestSelectorModel_UpKeyMovesCursor(t *testing.T) {
	m := newTestSelector()
	m.cursor = 2

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 1 {
		t.Errorf("cursor after up = %d, want 1", m.cursor)
	}
}

func TestSelectorModel_DownDoesNotExceedBound(t *testing.T) {
	m := newTestSelector()
	m.cursor = len(m.filtered) - 1 // 最後のエントリ

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != len(m.filtered)-1 {
		t.Errorf("cursor should not exceed last entry, got %d", m.cursor)
	}
}

func TestSelectorModel_UpDoesNotGoBelowZero(t *testing.T) {
	m := newTestSelector()
	m.cursor = 0

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("cursor should not go below 0, got %d", m.cursor)
	}
}

func TestSelectorModel_JKeyMovesDown(t *testing.T) {
	m := newTestSelector()

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if m.cursor != 1 {
		t.Errorf("cursor after 'j' = %d, want 1", m.cursor)
	}
}

func TestSelectorModel_KKeyMovesUp(t *testing.T) {
	m := newTestSelector()
	m.cursor = 2

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.cursor != 1 {
		t.Errorf("cursor after 'k' = %d, want 1", m.cursor)
	}
}

func TestSelectorModel_EnterSetsChosen(t *testing.T) {
	m := newTestSelector()
	m.cursor = 0

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if m.Chosen == "" {
		t.Error("Chosen should be set after Enter")
	}
	if m.Chosen != testFiles[0].Path {
		t.Errorf("Chosen = %q, want %q", m.Chosen, testFiles[0].Path)
	}
	if cmd == nil {
		t.Error("cmd should not be nil after Enter (expected tea.Quit)")
	}
}

func TestSelectorModel_EnterOnEmptyListDoesNothing(t *testing.T) {
	m := NewSelectorModel(".")
	// ファイルリストが空のまま Enter
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if m.Chosen != "" {
		t.Errorf("Chosen should be empty when no files, got %q", m.Chosen)
	}
	if cmd != nil {
		t.Error("cmd should be nil when no files to select")
	}
}

func TestSelectorModel_EscSetsQuitting(t *testing.T) {
	m := newTestSelector()

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEscape})

	if !m.Quitting {
		t.Error("Quitting should be true after Esc")
	}
	if cmd == nil {
		t.Error("cmd should not be nil after Esc (expected tea.Quit)")
	}
}

func TestSelectorModel_CtrlCSetsQuitting(t *testing.T) {
	m := newTestSelector()

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

	if !m.Quitting {
		t.Error("Quitting should be true after Ctrl+C")
	}
	if cmd == nil {
		t.Error("cmd should not be nil after Ctrl+C (expected tea.Quit)")
	}
}

func TestSelectorModel_WindowSizeMsgUpdatesSize(t *testing.T) {
	m := NewSelectorModel(".")

	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	if m.width != 120 {
		t.Errorf("width = %d, want 120", m.width)
	}
	if m.height != 40 {
		t.Errorf("height = %d, want 40", m.height)
	}
}

func TestSelectorModel_CursorResetOnQuery(t *testing.T) {
	m := newTestSelector()
	m.cursor = 3

	// クエリを入力するとカーソルが0にリセットされる
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})
	if m.cursor != 0 {
		t.Errorf("cursor should reset to 0 on new query, got %d", m.cursor)
	}
}

func TestSelectorModel_ViewContainsHeader(t *testing.T) {
	m := newTestSelector()
	view := m.View()

	if len(view) == 0 {
		t.Error("View() should return non-empty string")
	}
	// ヘッダーに "mdpop" が含まれることを確認
	found := false
	for _, line := range splitLines(view) {
		if contains(line, "mdpop") {
			found = true
			break
		}
	}
	if !found {
		t.Error("View() should contain 'mdpop' in header")
	}
}

func TestSelectorModel_ViewContainsSearchPrompt(t *testing.T) {
	m := newTestSelector()
	view := m.View()

	// 検索プロンプト ">" が含まれることを確認
	if !contains(view, ">") {
		t.Error("View() should contain '>' search prompt")
	}
}

func TestSelectorModel_ViewContainsFooter(t *testing.T) {
	m := newTestSelector()
	view := m.View()

	if !contains(view, "Enter: select") {
		t.Error("View() should contain 'Enter: select' in footer")
	}
	if !contains(view, "Esc: quit") {
		t.Error("View() should contain 'Esc: quit' in footer")
	}
}

func TestSelectorModel_ViewShowsFilenames(t *testing.T) {
	m := newTestSelector()
	view := m.View()

	// ファイル名の一部が表示されることを確認
	if !contains(view, "README.md") {
		t.Error("View() should show README.md in file list")
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{0, 0, 0},
		{1, 0, 1},
		{0, 1, 1},
		{5, 3, 5},
		{-1, 0, 0},
	}
	for _, tc := range tests {
		got := max(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("max(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// splitLines は文字列を改行で分割する。
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// contains は s が substr を含むかを確認する。
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
