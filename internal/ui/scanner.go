// Package ui provides Bubbletea UI components for mdpop.
package ui

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// tier1Extensions は優先表示対象のファイル拡張子セット。
var tier1Extensions = map[string]bool{
	".md":   true,
	".go":   true,
	".py":   true,
	".js":   true,
	".ts":   true,
	".rs":   true,
	".sh":   true,
	".yaml": true,
	".yml":  true,
	".json": true,
}

// binaryExtensions はバイナリとみなして除外する拡張子セット。
var binaryExtensions = map[string]bool{
	".exe":   true,
	".bin":   true,
	".so":    true,
	".dylib": true,
	".dll":   true,
	".a":     true,
	".o":     true,
	".obj":   true,
	".png":   true,
	".jpg":   true,
	".jpeg":  true,
	".gif":   true,
	".bmp":   true,
	".ico":   true,
	".webp":  true,
	".svg":   true,
	".mp4":   true,
	".mp3":   true,
	".mov":   true,
	".avi":   true,
	".wav":   true,
	".zip":   true,
	".tar":   true,
	".gz":    true,
	".bz2":   true,
	".xz":    true,
	".pdf":   true,
}

// FileEntry はファイルリストの1エントリを表す。
type FileEntry struct {
	Path string // カレントディレクトリからの相対パス
	Tier int    // 1 = 優先表示対象 (tier1Extensions), 2 = その他テキストファイル
}

// FilesScannedMsg はファイルスキャン完了時に Init コマンドから送信される。
type FilesScannedMsg struct {
	Files []FileEntry
}

// ScanFiles は root ディレクトリを再帰的にスキャンし、
// 優先度順にソートされた FileEntry スライスを返す。
//
// - ドットディレクトリ配下のファイルは除外する
// - バイナリ拡張子のファイルは除外する
// - tier 1 拡張子のファイルを先に、tier 2 をその後に返す
// - 各 tier 内はパスのアルファベット順
func ScanFiles(root string) ([]FileEntry, error) {
	var tier1 []FileEntry
	var tier2 []FileEntry

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// アクセスできないエントリはスキップ
			return nil
		}

		// ディレクトリの処理
		if d.IsDir() {
			// ルートディレクトリ自身はスキップしない
			if path == root {
				return nil
			}
			// ドットディレクトリはスキップ
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		// ファイルの処理: 相対パスを計算
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}

		// ドットファイルはスキップ
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))

		// バイナリ拡張子はスキップ
		if binaryExtensions[ext] {
			return nil
		}

		entry := FileEntry{Path: rel}

		if tier1Extensions[ext] {
			entry.Tier = 1
			tier1 = append(tier1, entry)
		} else {
			entry.Tier = 2
			tier2 = append(tier2, entry)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 各 tier 内でアルファベット順にソート
	sort.Slice(tier1, func(i, j int) bool {
		return tier1[i].Path < tier1[j].Path
	})
	sort.Slice(tier2, func(i, j int) bool {
		return tier2[i].Path < tier2[j].Path
	})

	return append(tier1, tier2...), nil
}

// ScanFilesCmd は ScanFiles を非同期 tea.Cmd として返す。
// スキャン完了時に FilesScannedMsg を送信する。
func ScanFilesCmd(root string) tea.Cmd {
	return func() tea.Msg {
		files, _ := ScanFiles(root)
		return FilesScannedMsg{Files: files}
	}
}
