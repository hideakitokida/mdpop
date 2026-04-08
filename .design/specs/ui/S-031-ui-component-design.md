---
catalog_id: S-031
created_sprint: 1
last_updated_sprint: 1
related_pbis: [1]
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
