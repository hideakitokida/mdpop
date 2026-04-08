package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// SelectorModel はファイル選択UIの状態を保持する Bubbletea サブモデル。
type SelectorModel struct {
	files    []FileEntry // 全ファイルリスト（初期スキャン結果）
	filtered []FileEntry // 絞り込み後のファイルリスト
	cursor   int         // 現在の選択インデックス (filtered 内のインデックス)
	query    string      // 検索クエリ
	width    int         // ターミナル幅
	height   int         // ターミナル高さ

	// 確定されたファイルパス。Enter キーで設定される。
	// 空文字列の場合はまだ選択されていない。
	Chosen string

	// Quitting は Esc / Ctrl+C によるキャンセルフラグ。
	Quitting bool

	// scanRoot はファイルスキャンの起点ディレクトリ。
	scanRoot string
}

// NewSelectorModel は新しい SelectorModel を作成する。
// root はスキャン対象のディレクトリ（通常は "."）。
func NewSelectorModel(root string) SelectorModel {
	return SelectorModel{
		scanRoot: root,
	}
}

// Init はファイルスキャンを非同期コマンドとして開始する。
func (m SelectorModel) Init() tea.Cmd {
	return ScanFilesCmd(m.scanRoot)
}

// Update はメッセージに応じてモデルを更新する。
func (m SelectorModel) Update(msg tea.Msg) (SelectorModel, tea.Cmd) {
	switch msg := msg.(type) {
	case FilesScannedMsg:
		m.files = msg.Files
		m.filtered = filterFiles(m.files, m.query)
		// カーソルをリセット
		m.cursor = 0
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEscape, tea.KeyCtrlC:
			m.Quitting = true
			return m, tea.Quit

		case tea.KeyEnter:
			if len(m.filtered) > 0 {
				m.Chosen = m.filtered[m.cursor].Path
				return m, tea.Quit
			}
			return m, nil

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case tea.KeyDown:
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
			return m, nil

		case tea.KeyBackspace:
			if len(m.query) > 0 {
				// Unicode対応: rune単位で削除
				runes := []rune(m.query)
				m.query = string(runes[:len(runes)-1])
				m.filtered = filterFiles(m.files, m.query)
				// カーソルがリスト範囲外になった場合はリセット
				if m.cursor >= len(m.filtered) {
					m.cursor = max(0, len(m.filtered)-1)
				}
			}
			return m, nil

		case tea.KeyRunes:
			// j/k キーでの上下移動（vi風）
			if msg.String() == "j" {
				if m.cursor < len(m.filtered)-1 {
					m.cursor++
				}
				return m, nil
			}
			if msg.String() == "k" {
				if m.cursor > 0 {
					m.cursor--
				}
				return m, nil
			}
			// 通常の文字入力 → 検索クエリに追加
			m.query += msg.String()
			m.filtered = filterFiles(m.files, m.query)
			// カーソルをリセット（新しいクエリの先頭を選択）
			m.cursor = 0
			return m, nil
		}
	}

	return m, nil
}

// View はファイル選択画面を文字列として返す。
func (m SelectorModel) View() string {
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

	selectedStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#5A5A8A")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Width(m.width)

	normalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CCCCCC"))

	promptStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#AAAAAA"))

	emptyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666"))

	// ヘッダー
	header := headerStyle.Render("mdpop")

	// 検索入力欄
	searchPrompt := promptStyle.Render("> ") + m.query + "█"

	// フッター
	footer := footerStyle.Render("↑/k: up  ↓/j: down  Enter: select  Esc: quit")

	// ファイルリストの表示行数を計算
	// header(1行) + search(1行) + footer(1行) = 3行 を除いた残り
	listHeight := m.height - 3
	if listHeight < 0 {
		listHeight = 0
	}

	var listLines []string

	if len(m.filtered) == 0 {
		if len(m.files) == 0 {
			// スキャン完了前 or ファイルがない
			listLines = append(listLines, emptyStyle.Render("  (scanning...)"))
		} else {
			listLines = append(listLines, emptyStyle.Render("  (no files found)"))
		}
	} else {
		// ウィンドウスライド方式でスクロール
		offset := 0
		if m.cursor >= listHeight && listHeight > 0 {
			offset = m.cursor - listHeight + 1
		}

		end := offset + listHeight
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := offset; i < end; i++ {
			entry := m.filtered[i]
			if i == m.cursor {
				line := selectedStyle.Render("▶ " + entry.Path)
				listLines = append(listLines, line)
			} else {
				line := normalStyle.Render("  " + entry.Path)
				listLines = append(listLines, line)
			}
		}
	}

	// 行を結合して画面を構築
	listContent := strings.Join(listLines, "\n")

	return header + "\n" + searchPrompt + "\n" + listContent + "\n" + footer
}

// filterFiles は query に基づいてファイルリストを絞り込む。
// 大文字/小文字を区別しないサブストリングマッチングを行う。
// query が空文字列の場合は全エントリを返す。
// tier の優先順位を保持したまま返す（tier1Extensions が files の先頭にある前提）。
func filterFiles(files []FileEntry, query string) []FileEntry {
	if query == "" {
		// コピーを返してオリジナルを保護
		result := make([]FileEntry, len(files))
		copy(result, files)
		return result
	}

	lower := strings.ToLower(query)
	var result []FileEntry
	for _, f := range files {
		if strings.Contains(strings.ToLower(f.Path), lower) {
			result = append(result, f)
		}
	}
	return result
}

// max は2つの整数のうち大きい方を返す。
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
