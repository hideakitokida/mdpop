---
catalog_id: S-010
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
    summary: "PBI-1: Sprint 1で使用するデータ構造を定義。CLI Config, App Model の構造体設計。"
    pbis: [1]
---

# Data Model / Entity Design

## Overview

mdpop で使用する主要なデータ構造を定義する。
Sprint 1 では CLI 引数の解析結果と Bubbletea アプリの状態モデルが対象。

## Design Details

### cli.Config

CLI 引数の解析結果を保持する構造体。

```go
package cli

// Config はCLI引数の解析結果を保持する
type Config struct {
    FilePath    string // プレビュー対象ファイルパス ("" = 未指定)
    ShowHelp    bool   // --help が指定された
    ShowVersion bool   // --version が指定された
}
```

- `FilePath` はユーザーが指定した位置引数。未指定の場合は空文字列。
- `ShowHelp` / `ShowVersion` が true の場合、TUI は起動せず
  メッセージを stdout に出力して終了する。

### app.Model

Bubbletea アプリの状態を保持する構造体。

```go
package app

// Model はBubbleteaアプリの状態を保持する
type Model struct {
    filePath string // プレビュー対象ファイルパス
    content  string // 表示するファイル内容
    width    int    // ターミナル幅
    height   int    // ターミナル高さ
    quitting bool   // 終了処理中フラグ
    err      error  // エラー状態
}
```

**フィールドの状態遷移:**

| フィールド | 初期値 | 更新タイミング |
|---|---|---|
| `filePath` | CLI 引数の値 | 不変 (Sprint 1) |
| `content` | ファイル内容 or ウェルカムメッセージ | 不変 (Sprint 1) |
| `width` | 0 | `tea.WindowSizeMsg` 受信時 |
| `height` | 0 | `tea.WindowSizeMsg` 受信時 |
| `quitting` | `false` | `q` / `Ctrl+C` / `Esc` 押下時 → `true` |
| `err` | `nil` | ファイル読込失敗時にセット |

### 将来の Sprint で追加予定のデータ構造

- `render.Result` — レンダリング結果 (Sprint 2: Markdown, Sprint 3: コード)
- `platform.TmuxInfo` — tmux 環境情報 (Sprint 4)
- `picker.FileItem` — ファイル選択 UI の項目 (Sprint 7)

## Constraints

- 全ての構造体フィールドは unexported (小文字始まり) とし、
  必要に応じてコンストラクタ関数 (`New*`) とアクセサメソッドを提供する
- `app.Model` は `bubbletea.Model` インターフェースを満たす必要がある
  (`Init`, `Update`, `View` メソッドの実装)

## References

- [S-001 System Architecture](../system-wide/S-001-system-architecture.md)
- [S-002 Application Overview](../system-wide/S-002-application-overview.md)
