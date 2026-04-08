---
catalog_id: S-031
created_sprint: 1
last_updated_sprint: 3
related_pbis: [1, 11]
frozen: false
revision_history:
  - sprint: 1
    author: "scrum-master"
    date: "2026-04-07"
    summary: "Initial stub created"
    pbis: [1]
  - sprint: 1
    author: "dev-001-s1"
    date: "2026-04-07"
    summary: "PBI-1: Sprint 1で使用するUIコンポーネント(ヘッダー、フッター)のLipglossスタイルを定義。"
    pbis: [1]
  - sprint: 3
    author: "dev-001-s3"
    date: "2026-04-08"
    summary: "PBI-11: ESCキー不具合修正。updatePreview()でviewport.Update()を呼ぶ前にtea.KeyEscをtea.KeyMsgのTypeフィールドで直接チェックする設計を追加。"
    pbis: [11]
---

# UI Component Design

## Overview

mdpop の TUI を構成する再利用可能なコンポーネントを定義する。
Sprint 1 ではヘッダーとフッターの2つの Lipgloss スタイルを定義する。
将来の Sprint でビューポート、ファイルリスト、検索入力等を追加する。

## Design Details

### Sprint 1 コンポーネント

#### ヘッダー

アプリ名とファイルパスを表示する1行のバー。

**スタイル:**
- 背景色: Lipgloss の subtle な色 (例: `#383838`)
- テキスト色: 白
- 幅: ターミナル幅いっぱい
- パディング: 左右に1文字分のスペース

```go
headerStyle := lipgloss.NewStyle().
    Background(lipgloss.Color("#383838")).
    Foreground(lipgloss.Color("#FFFFFF")).
    Padding(0, 1).
    Width(m.width)
```

#### フッター

操作可能なキーバインドを表示する1行のバー。

**スタイル:**
- ヘッダーと同じ背景色で視覚的統一
- キー名を強調表示 (例: `q` 部分をボールドに)

```go
footerStyle := lipgloss.NewStyle().
    Background(lipgloss.Color("#383838")).
    Foreground(lipgloss.Color("#888888")).
    Padding(0, 1).
    Width(m.width)
```

#### メインコンテンツエリア

ファイル内容を表示する領域。Sprint 1 では生テキストをそのまま表示する。

**スタイル:**
- デフォルトのターミナル背景色・テキスト色
- パディング: 左に2文字分のスペース

### 将来の Sprint で追加予定のコンポーネント

| コンポーネント | Sprint | 説明 |
|---|---|---|
| Viewport (スクロール) | 8 | bubbletea/viewport を使用したスクロール可能領域 |
| ファイルリスト | 7 | ファジーファインダーのファイル一覧 |
| 検索入力フィールド | 7 | インクリメンタル検索の入力欄 |
| スクロールインジケーター | 8 | 位置バー表示 |

---

## Sprint 3 / PBI-11: ESCキー不具合修正

### 問題の概要

`mdpop <file>` でプレビュー画面（ModePreview）を起動し、ESCキーを押しても
アプリが終了しない。qキーやCtrl+Cでは正常に終了できる。

### 根本原因

`internal/app/model.go` の `updatePreview()` において、キーイベントの判定に
`msg.String()` による文字列比較を使用している。この方法は通常は機能するが、
`viewport.Model` が内部でキーイベントを処理するため、ESCキーが viewport に
先に渡されてしまう場合がある。

具体的には、`viewport.Update(msg)` を呼び出す前に ESC を検出しようとしているが、
Bubbleteaの `msg.String()` ベースのスイッチでは `tea.KeyMsg` の `Type` フィールドを
直接参照していないため、ターミナルによってはエスケープシーケンスとして処理される
場合がある。

### 修正設計

`updatePreview()` の `tea.KeyMsg` ハンドラを `msg.String()` ベースから
`msg.Type` フィールドの直接比較に変更する。

**修正前（問題のあるコード）:**

```go
case tea.KeyMsg:
    switch msg.String() {
    case "q", "esc", "ctrl+c":
        m.quitting = true
        return m, tea.Quit
    }
// viewport に委譲（ESCが検出できない場合、ここに到達してしまう）
if m.ready {
    m.viewport, cmd = m.viewport.Update(msg)
    cmds = append(cmds, cmd)
}
```

**修正後（正しい実装）:**

```go
case tea.KeyMsg:
    switch msg.Type {
    case tea.KeyEsc:
        // viewport.Update() を呼ぶ前に ESC を確実にキャプチャする
        m.quitting = true
        return m, tea.Quit
    case tea.KeyCtrlC:
        m.quitting = true
        return m, tea.Quit
    case tea.KeyRunes:
        if string(msg.Runes) == "q" {
            m.quitting = true
            return m, tea.Quit
        }
    }
// ESCが処理済みの場合、ここには到達しない
if m.ready {
    m.viewport, cmd = m.viewport.Update(msg)
    cmds = append(cmds, cmd)
}
```

### 重要な設計原則

**viewport.Update() を呼ぶ前に終了キーをチェックする**

Bubbleteaにおいて、コンポーネントの `Update()` メソッドはメッセージを受け取り
状態を変更する。`viewport.Model.Update()` もキーイベントを処理するため、
呼び出し前にアプリケーションレベルの終了キーを優先的にチェックすることが必要。

`tea.KeyMsg.Type` フィールドを直接使用することで、ターミナルの差異や
文字列フォーマットの変動に依存しない、堅牢なキーハンドリングが実現できる。

### SelectorModel のESCハンドリング

`internal/ui/selector.go` の `SelectorModel.Update()` はすでに
`tea.KeyEscape` と `tea.KeyCtrlC` を `msg.Type` で判定しており、正しい実装になっている:

```go
case tea.KeyEscape, tea.KeyCtrlC:
    m.Quitting = true
    return m, tea.Quit
```

ModeSelector の ESCキーハンドリングは `updateSelector()` から `selector.Update()` に
委譲されており、`SelectorModel` 内で適切に処理される。このため `updateSelector()` 側の
修正は不要。

### テスト要件

以下のテストが追加または修正されること:

| テスト名 | 確認内容 |
|---|---|
| `TestUpdate_QuitOnEsc` | ModePreviewでESC → `quitting=true`, `tea.Quit` コマンド返却 |
| `TestUpdate_QuitOnEsc_ViewportReady` | viewport初期化後でもESC → `quitting=true` |
| `TestUpdate_QuitOnQ` | qキー → `quitting=true`（既存動作維持） |
| `TestUpdate_QuitOnCtrlC` | Ctrl+C → `quitting=true`（既存動作維持） |
| `TestSelectorModel_QuitOnEsc` | ModeSelector でESC → `Quitting=true`（既存確認） |

## Constraints

- Lipgloss のスタイルはターミナルのカラーサポート (True Color, 256色,
  16色) に応じて自動的にダウングレードされる
- Bubbletea のフレームワーク制約: View() は string を返す必要がある
- コンポーネントは現時点では関数として実装し、将来必要に応じて
  Bubbletea の Sub-Model パターンに移行する

## References

- [S-030 Screen / Page Design](S-030-screen-page-design.md)
- [Lipgloss Documentation](https://github.com/charmbracelet/lipgloss)
- [Bubbletea Components](https://github.com/charmbracelet/bubbletea#components)
