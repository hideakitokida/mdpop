---
catalog_id: S-002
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
    summary: "PBI-1: アプリケーション概要設計。CLI引数解析、エントリーポイント、Bubbleteaアプリのライフサイクル、キーバインドを定義。"
    pbis: [1]
---

# Application Overview

## Overview

**mdpop** は tmux popup 上で Markdown/コードファイルをリッチにプレビューする
CLI/TUI ツールである。Go で実装され、シングルバイナリとして配布される。

ターミナルヘビーユーザーが作業フローを中断することなく、フローティング
ウィンドウでドキュメントやソースコードを素早く確認できることを目指す。

### プロダクトの位置づけ

```
ユーザーのワークフロー:
  ターミナル作業 → mdpop でファイル確認 → q で即座に復帰 → 作業継続
```

## Design Details

### エントリーポイント (`cmd/mdpop/main.go`)

`main()` 関数は以下の責務を持つ:

1. CLI 引数を解析する (`internal/cli` パッケージを呼び出す)
2. 解析結果に基づいて Bubbletea Model を初期化する
3. `bubbletea.NewProgram()` で TUI プログラムを起動する
4. プログラム終了後のクリーンアップ処理

```go
func main() {
    cfg, err := cli.Parse(os.Args[1:])
    if err != nil {
        // エラーメッセージ表示 → 終了コード 1
    }
    if cfg.ShowHelp {
        // ヘルプメッセージ表示 → 終了コード 0
    }

    model := app.NewModel(cfg)
    p := tea.NewProgram(model, tea.WithAltScreen())
    if _, err := p.Run(); err != nil {
        // エラー表示 → 終了コード 1
    }
}
```

### CLI インターフェース (`internal/cli`)

#### コマンド書式

```
mdpop [OPTIONS] [FILE]
```

#### 引数

| 引数 | 説明 |
|---|---|
| `FILE` | プレビュー対象のファイルパス (省略可能) |

#### オプション

| オプション | 短縮形 | 説明 |
|---|---|---|
| `--help` | `-h` | ヘルプメッセージを表示して終了 |
| `--version` | `-v` | バージョン情報を表示して終了 |

#### CLI 引数解析の設計

CLI 引数解析は Go 標準ライブラリの `flag` パッケージを使用する。
外部の CLI フレームワーク (cobra, urfave/cli 等) は、Sprint 1 の
スコープでは過度な依存となるため採用しない。

```go
// internal/cli/cli.go

// Config はCLI引数の解析結果を保持する
type Config struct {
    FilePath string // プレビュー対象ファイルパス (空文字列 = 未指定)
    ShowHelp bool   // --help フラグ
    ShowVersion bool // --version フラグ
}

// Parse はコマンドライン引数を解析し Config を返す
func Parse(args []string) (*Config, error)
```

**解析ロジック:**

1. `flag.FlagSet` を作成し `--help` / `--version` フラグを登録
2. `flagSet.Parse(args)` で引数を解析
3. 残余引数 (`flagSet.Args()`) の先頭をファイルパスとして取得
4. ファイルパスが指定された場合、ファイルの存在を検証する
5. 解析結果を `Config` 構造体に格納して返す

**エラーケース:**

- 不明なフラグが指定された場合 → エラーメッセージ + 使用法を表示
- 指定されたファイルが存在しない場合 → エラーメッセージを表示
- 引数が多すぎる場合 (2個以上のパス) → エラーメッセージを表示

#### ヘルプメッセージ

```
mdpop - Rich preview for Markdown and code files in tmux popup

Usage:
  mdpop [OPTIONS] [FILE]

Arguments:
  FILE    File path to preview (optional)

Options:
  -h, --help       Show this help message
  -v, --version    Show version information

Examples:
  mdpop README.md          Preview a Markdown file
  mdpop main.go            Preview a source code file
  mdpop                    Open file selector (future feature)
```

### Bubbletea アプリケーション (`internal/app`)

#### Model 定義

```go
// internal/app/model.go

// Model はBubbleteaアプリの状態を保持する
type Model struct {
    filePath    string  // プレビュー対象ファイルパス
    content     string  // ファイル内容 (Sprint 1: プレースホルダー)
    width       int     // ターミナル幅
    height      int     // ターミナル高さ
    quitting    bool    // 終了フラグ
    err         error   // エラー状態
}
```

#### Init — 初期化

```go
func (m Model) Init() tea.Cmd {
    return nil // Sprint 1: 初期コマンドなし
}
```

Sprint 1 では、ファイル内容の読み込みは `NewModel()` 内で同期的に行う。
将来の Sprint でファイルの非同期読み込みやクリップボード確認を
`Init()` 内の `Cmd` として実装する。

#### Update — イベントハンドラ

Sprint 1 で処理するメッセージ:

| メッセージ | 処理 |
|---|---|
| `tea.KeyMsg "q"` | `quitting = true` → `tea.Quit` |
| `tea.KeyMsg "ctrl+c"` | `quitting = true` → `tea.Quit` |
| `tea.KeyMsg "esc"` | `quitting = true` → `tea.Quit` |
| `tea.WindowSizeMsg` | `width`, `height` を更新 |

#### View — 画面描画

Sprint 1 の View は最小限の情報を表示する:

```
┌─────────────────────────────────┐
│  mdpop - [ファイルパス]          │  ← ヘッダー
│                                 │
│  ファイル内容またはウェルカム     │  ← メインコンテンツ
│  メッセージ                      │
│                                 │
│  q: quit                        │  ← フッター (キーヘルプ)
└─────────────────────────────────┘
```

- **ヘッダー**: アプリ名 + ファイルパス (Lipgloss でスタイリング)
- **メインコンテンツ**: ファイルパスが指定された場合はファイルの生テキスト。
  未指定の場合はウェルカムメッセージ。
- **フッター**: 操作キーのヘルプ表示

### アプリケーションライフサイクル

```
[プロセス開始]
      │
      ▼
[CLI引数解析]
      │
      ├── --help → ヘルプ表示 → 終了(0)
      ├── --version → バージョン表示 → 終了(0)
      ├── エラー → エラー表示 → 終了(1)
      │
      ▼
[Model初期化]
      │
      ├── ファイルパスあり → ファイル読込 → Model.content に格納
      ├── ファイルパスなし → ウェルカムメッセージ設定
      │
      ▼
[tea.NewProgram起動] (AltScreen モード)
      │
      ▼
[Bubbleteaイベントループ]
      │
      ├── q / Ctrl+C / Esc → tea.Quit
      ├── WindowSizeMsg → サイズ更新 → 再描画
      │
      ▼
[プログラム終了] → クリーンアップ → 終了(0)
```

### AltScreen モード

`tea.WithAltScreen()` オプションを使用し、TUI 表示中は代替スクリーン
バッファを使用する。これにより:

- TUI 表示がターミナルの既存出力を上書きしない
- TUI 終了後にターミナルが元の状態に復帰する
- tmux popup との親和性が高い

## Constraints

- **tmux 3.2+** が popup 機能に必須 (Sprint 1 では tmux 連携は未実装だが、
  将来の統合を前提とした設計とする)
- **macOS / Linux** のみをサポート対象とする (Windows は対象外)
- **Go 標準 flag パッケージ** を使用 — Sprint 1 では外部 CLI フレームワーク
  (cobra 等) を導入しない。将来的にサブコマンドが必要になった場合に
  cobra への移行を検討する
- **シングルバイナリ** — 実行時に外部設定ファイルや追加アセットを必要としない
- **高速起動** — ターミナルワークフローを妨げないため、起動時間は
  体感的に即座 (100ms 以下を目標) であること

## References

- [S-001 System Architecture](.design/specs/system-wide/S-001-system-architecture.md)
- [要件定義書](.scrum/requirements.md)
- [Bubbletea Tutorial](https://github.com/charmbracelet/bubbletea/tree/master/tutorials)
- [Go flag パッケージ](https://pkg.go.dev/flag)
