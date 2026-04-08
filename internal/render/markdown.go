package render

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/glamour"
)

// FileType はプレビュー対象のファイル種別を表す。
type FileType int

const (
	// FileTypeMarkdown は .md 拡張子のMarkdownファイルを表す。
	FileTypeMarkdown FileType = iota
	// FileTypePlainText は未知の拡張子のファイルを表す。
	FileTypePlainText
	// FileTypeCode はシンタックスハイライト対応のソースコードファイルを表す。
	FileTypeCode
)

// DetectFileType はファイルパスの拡張子からFileTypeを判定する。
func DetectFileType(path string) FileType {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".md", ".markdown", ".mdown", ".mkd":
		return FileTypeMarkdown
	case ".go", ".py", ".js", ".ts", ".rs", ".sh", ".bash",
		".yaml", ".yml", ".json":
		return FileTypeCode
	default:
		return FileTypePlainText
	}
}

// DetectLanguage はファイルパスの拡張子からChromaの言語名を返す。
// 未知の拡張子の場合は空文字列を返す。
func DetectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return "Go"
	case ".py":
		return "Python"
	case ".js":
		return "JavaScript"
	case ".ts":
		return "TypeScript"
	case ".rs":
		return "Rust"
	case ".sh", ".bash":
		return "Bash"
	case ".yaml", ".yml":
		return "YAML"
	case ".json":
		return "JSON"
	default:
		return ""
	}
}

// Renderer はMarkdownレンダラーを表す。
// Glamourライブラリを使ってMarkdownテキストをターミナル向けのリッチテキストに変換する。
type Renderer struct {
	width int
	r     *glamour.TermRenderer
}

// NewRenderer は指定した幅でMarkdownレンダラーを作成する。
// ターミナルの背景色を自動検出してライト/ダークスタイルを切り替える。
func NewRenderer(width int) (*Renderer, error) {
	r, err := buildGlamourRenderer(width)
	if err != nil {
		return nil, err
	}
	return &Renderer{
		width: width,
		r:     r,
	}, nil
}

// buildGlamourRenderer は指定幅でGlamourレンダラーを構築する。
func buildGlamourRenderer(width int) (*glamour.TermRenderer, error) {
	return glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
}

// Render はMarkdownテキストをターミナル向けのリッチテキストに変換する。
// エラー時は元の生テキストとエラーを返す。
func (r *Renderer) Render(markdown string) (string, error) {
	out, err := r.r.Render(markdown)
	if err != nil {
		return markdown, err
	}
	return out, nil
}

// SetWidth はレンダリング幅を更新する。
// 新しい幅でレンダラーを再作成する。
func (r *Renderer) SetWidth(width int) error {
	if r.width == width {
		return nil
	}
	newR, err := buildGlamourRenderer(width)
	if err != nil {
		return err
	}
	r.r = newR
	r.width = width
	return nil
}

// Width は現在のレンダリング幅を返す。
func (r *Renderer) Width() int {
	return r.width
}
