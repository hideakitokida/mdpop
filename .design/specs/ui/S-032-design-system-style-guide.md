---
catalog_id: S-032
created_sprint: "2"
last_updated_sprint: "3"
related_pbis: [2, 3, 8, 10]
frozen: false
revision_history:
  - sprint: "2"
    author: "scrum-master"
    date: "2026-04-08"
    summary: "Initial stub created"
    pbis: [2, 3, 8]
  - sprint: "2"
    author: "dev-001-s2"
    date: "2026-04-08"
    summary: "PBI-2: Markdownリッチレンダリングエンジンの設計。Glamour統合、レンダラーパッケージ設計、スタイル定義、Viewport統合方針を定義。"
    pbis: [2, 3, 8]
  - sprint: "3"
    author: "dev-003-s3"
    date: "2026-04-08"
    summary: "PBI-8: スクロール操作の詳細設計。vimライクなキーバインド完全実装（j/k/PageDown/PageUp/g/G/Ctrl+d/Ctrl+u）、スクロールインジケーター（位置バー）設計、ステータスラインへの現在位置/全体行数表示方針を定義。既存のESCキー処理との競合回避方針も記載。"
    pbis: [8]
  - sprint: "3"
    author: "dev-004-s3"
    date: "2026-04-08"
    summary: "PBI-10: コードファイルシンタックスハイライト完全実装。CodeRendererの設計（Chroma v2使用）、DetectFileTypeのFileTypeCode追加、DetectLanguage関数の設計、internal/app/model.goのCodeRenderer統合方針、code_test.goのテスト設計を定義。"
    pbis: [10]
---

# Design System / Style Guide

## Overview

mdpop のデザインシステムとスタイルガイドを定義する。このドキュメントは
PBI-2 (Markdownリッチレンダリングエンジン)、PBI-3 (コードシンタックスハイライト)、
PBI-8 (スクロール操作) に関わるレンダリング基盤の設計を規定する。

Sprint 2 (PBI-2) の中心的な設計方針:

1. **Glamour** による Markdown レンダリング (`internal/render/markdown.go`)
2. **bubbletea/viewport** によるスクロール可能なコンテンツ表示
3. ターミナル幅に応じた動的レンダリング幅調整
4. ダーク・ライトターミナル両対応のカラーテーマ

## Design Details

### パッケージ構成 (`internal/render`)

Sprint 2 では `internal/render/` パッケージを新設する。

```
internal/render/
├── markdown.go    # Glamour による Markdown レンダリング (PBI-2)
└── code.go        # シンタックスハイライト (PBI-3)
```

#### `internal/render/markdown.go`

Glamour ライブラリを使って Markdown テキストをターミナル向けのリッチテキストに
変換するモジュール。

```go
package render

import "github.com/charmbracelet/glamour"

// Renderer はMarkdownレンダラーを表す。
type Renderer struct {
    width int
}

// NewRenderer は指定した幅でレンダラーを作成する。
func NewRenderer(width int) (*Renderer, error)

// Render はMarkdownテキストをリッチテキストに変換する。
func (r *Renderer) Render(markdown string) (string, error)

// SetWidth はレンダリング幅を更新する。
func (r *Renderer) SetWidth(width int) error
```

**実装ポイント:**

- `glamour.NewTermRenderer()` を使用してレンダラーを初期化する
- スタイルオプション: `glamour.WithAutoStyle()` でライト/ダークターミナルを自動判定
- 幅オプション: `glamour.WithWordWrap(width)` でターミナル幅に合わせた折り返し
- レンダリングは純粋関数として実装し、副作用を持たない

#### `internal/app/model.go` の更新

PBI-2 実装に伴い、`Model` 構造体と関連メソッドを拡張する:

```go
type Model struct {
    filePath   string
    content    string          // 元のファイル内容
    rendered   string          // Glamourでレンダリング済みのコンテンツ
    viewport   viewport.Model  // bubbletea/viewport でスクロール管理
    renderer   *render.Renderer // Markdownレンダラー
    width      int
    height     int
    quitting   bool
    err        error
}
```

**初期化フロー:**

```
NewModel(cfg)
  │
  ├── ファイル読み込み (os.ReadFile)
  │
  ├── ファイル種別判定 (.md → Markdown, その他 → プレーンテキスト)
  │
  ├── render.NewRenderer(initialWidth) でレンダラー初期化
  │
  ├── renderer.Render(content) でレンダリング実行
  │
  └── viewport.New(0, 0) で初期 Viewport 作成
       └── viewport.SetContent(rendered)
```

**WindowSizeMsg の処理:**

```go
case tea.WindowSizeMsg:
    m.width = msg.Width
    m.height = msg.Height
    // ヘッダー(1行) + フッター(1行) を除いた高さ
    viewportHeight := msg.Height - 2
    m.viewport.Width = msg.Width
    m.viewport.Height = viewportHeight
    // 幅が変わったらレンダリングしなおす
    if err := m.renderer.SetWidth(msg.Width); err == nil {
        if rendered, err := m.renderer.Render(m.content); err == nil {
            m.rendered = rendered
            m.viewport.SetContent(rendered)
        }
    }
```

### Glamour スタイル設定

Glamour には複数の組み込みスタイルがあるが、mdpop では以下の方針を取る:

| スタイルオプション | 採用 | 理由 |
|---|---|---|
| `WithAutoStyle()` | 採用 | ターミナルの背景色を自動検出してライト/ダーク切替 |
| `WithWordWrap(width)` | 採用 | ターミナル幅に合わせた折り返しで可読性向上 |
| `WithEnvironmentConfig()` | 採用 | `GLAMOUR_STYLE` 環境変数でのスタイル上書きを許可 |

**Glamour が描画する要素と期待する視覚:**

| Markdown要素 | 表示スタイル |
|---|---|
| h1 | 大文字・太字・色付き（マゼンタ/シアン系） |
| h2〜h6 | レベルに応じてインデント・サイズを調整 |
| コードブロック | 背景色付きボックス、シンタックスハイライト |
| インラインコード | バッククォートスタイル |
| テーブル | 枠線付きグリッド形式 |
| リンク | URL をアンダーライン / 色付きで表示 |
| 箇条書き | • プレフィックスでインデント表示 |
| 番号付きリスト | 1. 2. 3. 番号でインデント表示 |
| 太字 | **ボールド** |
| 斜体 | *イタリック* |
| 引用 | │ プレフィックスで視覚的に区別 |
| 水平線 | 横線として表示 |

### bubbletea/viewport によるスクロール統合

PBI-2 (Sprint 2) では `github.com/charmbracelet/bubbles/viewport` を
導入してスクロール可能なコンテンツ表示を実現する。

**viewport の初期化:**

```go
import "github.com/charmbracelet/bubbles/viewport"

vp := viewport.New(width, height)
vp.SetContent(renderedMarkdown)
```

**viewport のキー操作 (PBI-8 で完全実装、PBI-2 で基本を導入):**

| キー | 動作 |
|---|---|
| ↑ / k | 1行上 |
| ↓ / j | 1行下 |
| PageUp / b | 1ページ上 |
| PageDown / Space | 1ページ下 |
| Home / g | 先頭へ |
| End / G | 末尾へ |

PBI-2 では `viewport.Model` の `Update()` をデフォルトキーバインドで呼び出す
ことで上記操作を自動的に有効にする。

### View の構成 (Sprint 2 更新版)

```
┌──────────────────────────────────────────────────┐
│  mdpop  README.md                                │ ← ヘッダー (1行)
├──────────────────────────────────────────────────┤
│                                                  │
│  # Welcome to mdpop           ← h1              │
│                                                  │
│  This is a **rich** preview   ← 太字             │
│  tool for Markdown files.                        │
│                                                  │
│  ## Features                  ← h2              │ ← viewport.View()
│                                                  │   (高さ: 全体 - 2行)
│  • Syntax highlighted code    ← リスト           │
│  • Table rendering            ← リスト           │
│                                                  │
│  ```go                        ← コードブロック   │
│  fmt.Println("hello")                            │
│  ```                                             │
│                                                  │
├──────────────────────────────────────────────────┤
│  q: quit  ↑↓: scroll  PgUp/PgDn: page           │ ← フッター (1行)
└──────────────────────────────────────────────────┘
```

**フッターのキーヘルプ更新:**

PBI-2 実装に伴いフッターに `↑↓: scroll  PgUp/PgDn: page` を追加する。

### ファイル種別の判定

`internal/render` パッケージが将来の PBI-3 でも再利用できるよう、
ファイル種別の判定ロジックを設計する:

```go
// FileType はプレビュー対象のファイル種別を表す。
type FileType int

const (
    FileTypeMarkdown FileType = iota // .md
    FileTypePlainText                // 未知の拡張子
    // FileTypeCode は PBI-3 で追加
)

// DetectFileType はファイルパスの拡張子からFileTypeを判定する。
func DetectFileType(path string) FileType
```

### 依存ライブラリの追加

PBI-2 では以下のライブラリを go.mod に追加する:

```
github.com/charmbracelet/glamour
github.com/charmbracelet/bubbles
```

`go get` コマンドで追加する:

```bash
go get github.com/charmbracelet/glamour@latest
go get github.com/charmbracelet/bubbles@latest
```

### テーブル駆動テスト設計

`internal/render/markdown_test.go`:

| テストケース | 入力 | 検証内容 |
|---|---|---|
| `TestNewRenderer` | 幅80 | エラーなし、レンダラーが非nil |
| `TestRenderHeadings` | h1〜h6を含むMD | 出力に見出し文字列が含まれる |
| `TestRenderCodeBlock` | コードブロック含むMD | 出力にコード内容が含まれる |
| `TestRenderTable` | テーブル含むMD | 出力にテーブルが含まれる |
| `TestRenderList` | リスト含むMD | 出力にリスト項目が含まれる |
| `TestRenderEmphasis` | **bold** *italic* 含むMD | エラーなし |
| `TestRenderBlockquote` | 引用ブロック含むMD | 出力に引用内容が含まれる |
| `TestSetWidth` | 幅80→120に変更 | エラーなし |
| `TestRenderEmpty` | 空文字列 | エラーなし |
| `TestDetectFileType` | .md / .go / .py / .txt | 正しいFileTypeが返る |

`internal/app/model_test.go` (追加テスト):

| テストケース | 内容 |
|---|---|
| `TestNewModelRendersMarkdown` | .mdファイル読込でrenderedが非空になる |
| `TestWindowSizeMsgUpdatesViewport` | WindowSizeMsgでviewport幅高さが更新される |

---

## PBI-8: スクロール操作 詳細設計 (Sprint 3)

### 設計方針

PBI-2 (Sprint 2) で導入した `viewport.Model` を拡張し、vimライクなキー操作を
`updatePreview()` メソッドに明示的に実装する。あわせてスクロールインジケーターと
ステータスラインを `View()` メソッドに追加する。

PBI-11 (ESCキー修正) と並行実装されるため、ESC キーの処理はすでに `updatePreview()` 
の `q/esc/ctrl+c` ケースで管理されている。PBI-8 のスクロールキー実装ではその
ケースを上書きしない。

### キーバインド設計

`updatePreview()` の `tea.KeyMsg` ハンドラを以下の構成で実装する。
既存の `viewport.Model.Update()` への委譲を **廃止し**、全キーを明示的に処理する。
これにより viewport のデフォルトキーバインドと独自キーバインドの競合を排除できる。

```go
case tea.KeyMsg:
    // 終了キーを最初に処理（PBI-11と競合しないよう先頭で処理）
    switch msg.String() {
    case "q", "esc", "ctrl+c":
        m.quitting = true
        return m, tea.Quit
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
        }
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
```

**重要**: `viewport.Model.Update()` への委譲は削除する。上記の明示的なキーハンドリング
に切り替えることで、viewportデフォルトのスペースキー・bキー等との干渉を防ぐ。
`WindowSizeMsg` の処理は引き続きそのままとする（viewportのサイズ更新に必要）。

### キーバインド一覧

| キー | tea.KeyMsg.Type / Runes | 動作 |
|---|---|---|
| `j` / `↓` | `Runes: "j"` / `tea.KeyDown` | 1行下にスクロール |
| `k` / `↑` | `Runes: "k"` / `tea.KeyUp` | 1行上にスクロール |
| `Page Down` / `Ctrl+d` | `tea.KeyPgDown` / `tea.KeyCtrlD` | 半ページ下にスクロール |
| `Page Up` / `Ctrl+u` | `tea.KeyPgUp` / `tea.KeyCtrlU` | 半ページ上にスクロール |
| `g` / `Home` | `Runes: "g"` / `tea.KeyHome` | 先頭へジャンプ |
| `G` / `End` | `Runes: "G"` / `tea.KeyEnd` | 末尾へジャンプ |
| `q` / `Esc` / `Ctrl+C` | 既存処理 | 終了 |

### スクロールインジケーター設計

`View()` メソッドの `ModePreview` ブロックを更新して、スクロールインジケーターと
位置情報ステータスラインを追加する。

#### 総行数の算出

```go
// countLines はレンダリング済みコンテンツの行数を数える。
func countLines(s string) int {
    if s == "" {
        return 0
    }
    return strings.Count(s, "\n") + 1
}
```

#### スクロールバー（右端位置バー）

```go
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
```

#### ステータスライン（フッターへの統合）

現在位置と全体行数をフッターに組み込む。

```go
func (m Model) View() string {
    // ...既存のヘッダー処理...

    // スクロール位置情報を計算
    totalLines := countLines(m.rendered)
    percent := m.viewport.ScrollPercent()
    currentLine := m.viewport.YOffset + m.viewport.Height
    if currentLine > totalLines {
        currentLine = totalLines
    }

    // フッターに位置情報を追加
    scrollInfo := fmt.Sprintf("  %d%%  (%d/%d行)",
        int(percent*100),
        currentLine,
        totalLines,
    )
    footerText := "q: quit  ↑↓jk: scroll  PgUp/PgDn Ctrl+u/d: page  g/G: top/end" + scrollInfo
    footer := footerStyle.Render(footerText)

    // スクロールバーをviewport右端に配置
    scrollBar := renderScrollBar(m.viewport.Height, percent)
    scrollBarStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))

    // viewportコンテンツとスクロールバーを横に並べる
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
```

#### 画面レイアウト (PBI-8 更新版)

```
┌──────────────────────────────────────────────────────────┐
│  mdpop  README.md                                        │ ← ヘッダー (1行)
├──────────────────────────────────────────────────────────┤
│  # Welcome to mdpop                          ← h1       █ ← スクロールバー
│                                                          ░
│  This is a **rich** preview                             ░
│  tool for Markdown files.                               ░
│                                                          ░
│  ## Features                                 ← h2       ░ ← viewport (残り全高さ-1)
│                                                          ░
│  • Syntax highlighted code    ← リスト                   ░
│  • Table rendering            ← リスト                   ░
│                                                          ░
│  ```go                        ← コードブロック            ░
│  fmt.Println("hello")                                    ░
│  ```                                                     ░
├──────────────────────────────────────────────────────────┤
│  q: quit  ↑↓jk: scroll  PgUp/Ctrl+u/d: page  0%  (16/  │ ← フッター(位置情報付き)
└──────────────────────────────────────────────────────────┘
```

### `countLines` / `renderScrollBar` 関数の配置

両関数は `internal/app/model.go` に private 関数として追加する。
シンプルな純粋関数であり、別パッケージへの分割は不要。

### テスト設計 (PBI-8)

`internal/app/model_test.go` に以下のテストケースを追加する:

| テストケース | 内容 | 検証方法 |
|---|---|---|
| `TestScrollDown_J` | `j` キーを押すとYOffsetが増える | Update後のviewport.YOffsetを確認 |
| `TestScrollUp_K` | `k` キーを押すとYOffsetが減る | 先にjで下げてからkでYOffsetを確認 |
| `TestScrollDown_Arrow` | `↓` キーでスクロール | KeyDown送信後のYOffset確認 |
| `TestScrollUp_Arrow` | `↑` キーでスクロール | KeyUp送信後のYOffset確認 |
| `TestScrollHalfPageDown_CtrlD` | `Ctrl+d` で半ページ下 | YOffsetがHeight/2増える |
| `TestScrollHalfPageUp_CtrlU` | `Ctrl+u` で半ページ上 | YOffsetがHeight/2減る |
| `TestScrollGotoTop_g` | `g` で先頭へ移動 | YOffset == 0 |
| `TestScrollGotoBottom_G` | `G` で末尾へ移動 | YOffset > 0 (コンテンツが長い場合) |
| `TestScrollGotoTop_Home` | `Home` で先頭へ移動 | YOffset == 0 |
| `TestScrollGotoBottom_End` | `End` で末尾へ移動 | コンテンツの最終行付近 |
| `TestView_ScrollIndicator` | View()にスクロールインジケーター文字が含まれる | "█"または"░"を確認 |
| `TestView_ScrollStatus` | フッターに位置情報が含まれる | "%" と "行" の文字列を確認 |
| `TestCountLines` | countLines関数の動作 | 各種入力に対して正しい行数を返す |

### ESCキーとの競合回避

PBI-11 (ESCキー修正、dev-001-s3 が実装) と同じ `updatePreview()` を修正するため、
以下の方針でコンフリクトを回避する:

1. PBI-11 が修正するのは `case "q", "esc", "ctrl+c":` のケース
2. PBI-8 が追加するのは `tea.KeyUp/Down` 等のスクロールキー
3. 両方の変更が同一ファイルに当たるが、異なるキーを処理するため
   論理的な競合は発生しない
4. 実装時に最新の `model.go` を読んでから変更を加える

---

## PBI-10: コードファイルシンタックスハイライト実装 (Sprint 3)

### 概要

`internal/render/code.go` を実装し、Chroma v2 ライブラリを使ったシンタックスハイライトを
提供する。`DetectFileType` に `FileTypeCode` を追加し、`internal/app/model.go` で
ファイル種別に応じてレンダラーを切り替える。

### `FileTypeCode` の追加

`internal/render/markdown.go` の `FileType` 定数に `FileTypeCode` を追加する:

```go
const (
    FileTypeMarkdown  FileType = iota // .md
    FileTypePlainText                 // 未知の拡張子
    FileTypeCode                      // .go/.py/.js/.ts/.rs/.sh/.yaml/.json 等
)
```

`DetectFileType` 関数を拡張して、コード拡張子を `FileTypeCode` として判定する:

```go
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
```

### `DetectLanguage` 関数の追加

`internal/render/markdown.go` に `DetectLanguage` 関数を追加し、
ファイルパスから Chroma の言語名を返す:

```go
// DetectLanguage はファイルパスの拡張子からChroma言語名を返す。
// 未知の拡張子の場合は空文字を返す。
func DetectLanguage(path string) string {
    ext := strings.ToLower(filepath.Ext(path))
    switch ext {
    case ".go":              return "Go"
    case ".py":              return "Python"
    case ".js":              return "JavaScript"
    case ".ts":              return "TypeScript"
    case ".rs":              return "Rust"
    case ".sh", ".bash":     return "Bash"
    case ".yaml", ".yml":    return "YAML"
    case ".json":            return "JSON"
    default:                 return ""
    }
}
```

### `internal/render/code.go` の設計

`CodeRenderer` 構造体と主要メソッドを以下のように設計する:

```go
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
type CodeRenderer struct {
    width int
}

// NewCodeRenderer は指定した幅でCodeRendererを作成する。
func NewCodeRenderer(width int) *CodeRenderer

// Render はソースコードをシンタックスハイライトして文字列を返す。
// language は Chroma の言語名 (例: "Go", "Python")。
// 空文字の場合は lexers.Analyse() で自動判定を試みる。
// 判定不能な場合は Fallback lexer (プレーンテキスト) を使用する。
func (r *CodeRenderer) Render(src, language string) (string, error)

// RenderWithLineNumbers はシンタックスハイライトに行番号を付与して返す。
// 行番号は "   1 │ " 形式で各行の先頭に付与する。
func (r *CodeRenderer) RenderWithLineNumbers(src, language string) (string, error)
```

**実装方針:**

- Chroma v2 の `lexers.Get(language)` で言語を取得する。`nil` の場合は `lexers.Fallback` を使用する
- スタイルは `styles.Get("monokai")` を使用し、`nil` の場合は `styles.Fallback` を使用する
- フォーマッタは `formatters.Get("terminal256")` を使用し、`nil` の場合は `formatters.Fallback` を使用する
- 行番号は `RenderWithLineNumbers` でカスタム付与する（`fmt.Sprintf("%4d │ %s", i+1, line)` 形式）
- `Chroma.Coalesce(lexer)` でトークンを結合して処理品質を向上させる

### `internal/app/model.go` の CodeRenderer 統合

`Model` 構造体に `codeRenderer` フィールドを追加する:

```go
type Model struct {
    // ... 既存フィールド
    renderer     *render.Renderer      // Markdownレンダラー
    codeRenderer *render.CodeRenderer  // コードレンダラー (PBI-10追加)
    // ...
}
```

`renderContent()` メソッドをファイル種別に応じて分岐させる:

```go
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
            return m.content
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
            return m.content
        }
        m.renderErr = nil
        return out
    default:
        return m.content
    }
}
```

`NewModel` で `codeRenderer` を初期化する:

```go
m.codeRenderer = render.NewCodeRenderer(80)
```

### 依存ライブラリ

`github.com/alecthomas/chroma/v2` は既に go.mod に `indirect` 依存として含まれている。
PBI-10 では `direct` 依存に昇格させる必要がある:

```bash
go get github.com/alecthomas/chroma/v2
```

### テスト設計 (`internal/render/code_test.go`)

| テストケース | 内容 | 検証内容 |
|---|---|---|
| `TestNewCodeRenderer` | `NewCodeRenderer(80)` | 非nilが返る、エラーなし |
| `TestRenderGo` | Go コードをハイライト | 出力にコード内容が含まれる、エラーなし |
| `TestRenderWithLineNumbers` | Go コードに行番号付与 | 出力に "1 │" 形式の行番号が含まれる |
| `TestDetectLanguageGo` | `.go` 拡張子 | "Go" が返る |
| `TestDetectLanguagePy` | `.py` 拡張子 | "Python" が返る |
| `TestDetectLanguageJs` | `.js` 拡張子 | "JavaScript" が返る |
| `TestDetectLanguageTs` | `.ts` 拡張子 | "TypeScript" が返る |
| `TestDetectLanguageRs` | `.rs` 拡張子 | "Rust" が返る |
| `TestDetectLanguageSh` | `.sh` 拡張子 | "Bash" が返る |
| `TestDetectLanguageYaml` | `.yaml` / `.yml` 拡張子 | "YAML" が返る |
| `TestDetectLanguageJson` | `.json` 拡張子 | "JSON" が返る |
| `TestDetectLanguageUnknown` | `.txt` / 未知拡張子 | "" が返る |
| `TestDetectFileTypeCode` | `.go`/`.py`等 | `FileTypeCode` が返る |
| `TestRenderUnknownLanguage` | 言語="" でのRender | エラーなし、内容が出力に含まれる |

`internal/render/markdown_test.go` の `TestDetectFileType` テストを更新して
`.go`/`.py` 等が `FileTypeCode` を返すようにする。

---

## Constraints

- **Glamour v0.6+** を使用する。`glamour.WithAutoStyle()` は v0.6 以降で安定動作
- **Viewport の初期サイズ**: `WindowSizeMsg` が届く前は width=0, height=0 で初期化する。
  View では `m.width == 0` の場合はローディング表示を返し、
  サイズ確定後に正常表示に切り替える
- **レンダリングのキャッシュ**: ファイル内容が変わらない限り再レンダリングしない。
  `WindowSizeMsg` で幅が変わった場合のみ再レンダリングを実行する
- **エラー処理**: Glamour のレンダリングエラー時は元の生テキストを表示し、
  エラーメッセージをヘッダーに表示する
- **ターミナル幅の上限**: レンダリング幅は `min(termWidth, 120)` を目安とする。
  極端に広いターミナルでも可読性を維持する

## References

- [要件定義書](.scrum/requirements.md) — FR-005: Markdownリッチレンダリング, FR-006: コードファイルのシンタックスハイライト
- [S-001 System Architecture](../system-wide/S-001-system-architecture.md)
- [S-030 Screen / Page Design](S-030-screen-page-design.md)
- [S-031 UI Component Design](S-031-ui-component-design.md)
- [Glamour Documentation](https://github.com/charmbracelet/glamour)
- [Bubbletea viewport](https://github.com/charmbracelet/bubbles/tree/master/viewport)
- [Chroma v2 Documentation](https://github.com/alecthomas/chroma)
