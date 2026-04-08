package render

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// CodeRenderer はソースコードのシンタックスハイライトを担当する。
// Chroma v2 ライブラリを使って、ターミナル向けのカラーコード付き出力を生成する。
type CodeRenderer struct {
	width int
}

// NewCodeRenderer は指定した幅でCodeRendererを作成する。
func NewCodeRenderer(width int) *CodeRenderer {
	return &CodeRenderer{width: width}
}

// highlight は src を language でシンタックスハイライトして返す内部関数。
// language が空の場合は lexers.Analyse() で自動判定を試みる。
// 判定不能な場合は Fallback lexer (プレーンテキスト) を使用する。
func (r *CodeRenderer) highlight(src, language string) (string, error) {
	var lexer chroma.Lexer

	if language != "" {
		lexer = lexers.Get(language)
	}
	if lexer == nil && language != "" {
		// 言語名が指定されているが lexer が見つからない場合はテキストとして扱う
		lexer = lexers.Fallback
	}
	if lexer == nil {
		// 言語名が空の場合はファイル内容から自動判定
		lexer = lexers.Analyse(src)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	style := styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}

	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}

	iterator, err := lexer.Tokenise(nil, src)
	if err != nil {
		return src, fmt.Errorf("tokenise failed: %w", err)
	}

	var buf bytes.Buffer
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return src, fmt.Errorf("format failed: %w", err)
	}

	return buf.String(), nil
}

// Render はソースコードをシンタックスハイライトして文字列を返す。
// language は Chroma の言語名 (例: "Go", "Python")。
// 空文字の場合は lexers.Analyse() で自動判定を試みる。
// 判定不能な場合は Fallback lexer (プレーンテキスト) を使用する。
func (r *CodeRenderer) Render(src, language string) (string, error) {
	return r.highlight(src, language)
}

// RenderWithLineNumbers はシンタックスハイライトに行番号を付与して返す。
// 行番号は "   1 │ " 形式で各行の先頭に付与する。
func (r *CodeRenderer) RenderWithLineNumbers(src, language string) (string, error) {
	highlighted, err := r.highlight(src, language)
	if err != nil {
		return src, err
	}

	lines := strings.Split(highlighted, "\n")

	// 末尾が改行で終わる場合、最後の空要素を除去して処理する
	trimTrailing := len(lines) > 0 && lines[len(lines)-1] == ""
	if trimTrailing {
		lines = lines[:len(lines)-1]
	}

	numbered := make([]string, len(lines))
	for i, line := range lines {
		numbered[i] = fmt.Sprintf("%4d \u2502 %s", i+1, line)
	}

	result := strings.Join(numbered, "\n")
	if trimTrailing {
		result += "\n"
	}
	return result, nil
}
