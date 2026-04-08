---
catalog_id: S-001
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
    summary: "PBI-1: システムアーキテクチャの詳細設計。モジュール構成、ディレクトリ構造、依存関係、データフローを定義。"
    pbis: [1]
---

# System Architecture

## Overview

mdpop は tmux popup 上で Markdown/コードファイルをリッチにプレビューする
Go 製の CLI/TUI ツールである。シングルバイナリとして配布され、
Bubbletea (TUI フレームワーク)、Glamour (Markdown レンダリング)、
Lipgloss (スタイリング) を中核ライブラリとして採用する。

アーキテクチャは **単一プロセス・レイヤードアーキテクチャ** を採用し、
以下の層に分離する:

1. **CLI 層** — コマンドライン引数の解析とバリデーション
2. **App 層** — Bubbletea の Model/Update/View ループ (TEA アーキテクチャ)
3. **Render 層** — Markdown/コードのレンダリングエンジン
4. **Platform 層** — tmux 連携、クリップボード連携などの OS/環境依存処理

## Design Details

### モジュール構成図

```
┌─────────────────────────────────────────────┐
│                  cmd/mdpop                   │
│              (エントリーポイント)              │
│         CLI引数解析 → App初期化 → 起動        │
└──────────────────┬──────────────────────────┘
                   │
┌──────────────────▼──────────────────────────┐
│              internal/app                    │
│         (Bubbletea Model/Update/View)        │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  │
│   │  Model   │  │  Update  │  │   View   │  │
│   │(状態管理)│  │(イベント │  │(画面描画)│  │
│   │          │  │ ハンドラ)│  │          │  │
│   └──────────┘  └──────────┘  └──────────┘  │
└──────┬───────────────┬──────────────────────┘
       │               │
┌──────▼───────┐ ┌─────▼──────────────────────┐
│internal/render│ │    internal/platform       │
│(レンダリング) │ │  (OS/環境依存処理)          │
│ ・Markdown   │ │  ・tmux連携 (将来Sprint)    │
│ ・コード     │ │  ・クリップボード (将来Sprint)│
│ ・スタイル   │ │                             │
└──────────────┘ └─────────────────────────────┘
```

### ディレクトリ構造

```
mdpop/
├── cmd/
│   └── mdpop/
│       └── main.go          # エントリーポイント
├── internal/
│   ├── app/
│   │   ├── model.go         # Bubbletea Model 定義
│   │   ├── update.go        # Update (キー入力ハンドラ)
│   │   └── view.go          # View (画面描画)
│   ├── cli/
│   │   └── cli.go           # CLI引数解析・バリデーション
│   ├── render/              # (Sprint 2以降)
│   │   ├── markdown.go      # Glamour によるMarkdownレンダリング
│   │   └── code.go          # シンタックスハイライト
│   └── platform/            # (Sprint 2以降)
│       ├── tmux.go          # tmux popup連携
│       └── clipboard.go     # クリップボード連携
├── go.mod
├── go.sum
└── Makefile                 # (Sprint 9: ビルド・配布)
```

### 技術選定と依存ライブラリ

| ライブラリ | バージョン | 用途 |
|---|---|---|
| `github.com/charmbracelet/bubbletea` | v1.x | TUI フレームワーク (TEA アーキテクチャ) |
| `github.com/charmbracelet/glamour` | v0.x | Markdown レンダリング |
| `github.com/charmbracelet/lipgloss` | v1.x | TUI スタイリング・レイアウト |

**TEA (The Elm Architecture) パターン:**

Bubbletea は TEA パターンに基づいており、以下の3つの関数でアプリを構成する:

- `Init() -> Cmd` — 初期コマンド (起動時の副作用)
- `Update(msg) -> (Model, Cmd)` — メッセージに応じた状態遷移
- `View() -> string` — 現在の状態に基づく画面描画

このパターンにより、状態管理が予測可能になり、テストが容易になる。

### データフロー

```
[CLI引数] → [引数解析] → [Model初期化] → [Bubbleteaループ開始]
                                              │
                                    ┌─────────▼─────────┐
                                    │   Init()           │
                                    │   (ファイル読込等)  │
                                    └─────────┬─────────┘
                                              │
                                    ┌─────────▼─────────┐
                                    │   Update(msg)      │◄──── キー入力
                                    │   (状態更新)        │       ウィンドウリサイズ
                                    └─────────┬─────────┘       タイマー等
                                              │
                                    ┌─────────▼─────────┐
                                    │   View()           │
                                    │   (画面描画)        │───→ ターミナル出力
                                    └───────────────────┘
```

### Sprint 1 スコープ

Sprint 1 (PBI-1) では以下のモジュールのみ実装する:

- `cmd/mdpop/main.go` — エントリーポイント
- `internal/cli/cli.go` — CLI 引数解析 (`--help`, ファイルパス引数)
- `internal/app/model.go` — 最小限の Bubbletea Model
- `internal/app/update.go` — `q` / `Ctrl+C` による終了処理
- `internal/app/view.go` — ファイルパス表示のみの最小限 View

`internal/render/` および `internal/platform/` は将来の Sprint で実装する。

## Constraints

- **Go 1.21+** を対象とする (Bubbletea v1.x の要件)
- **シングルバイナリ配布** — 外部ランタイムや設定ファイルに依存しない
- **internal パッケージ** — 公開 API は `cmd/mdpop/main.go` のみ。
  全ての内部パッケージは `internal/` 配下に配置し、外部からのインポートを防ぐ
- **tmux 3.2+** が実行時に必須 (popup 機能の要件、ただし Sprint 1 では未使用)
- **macOS / Linux** をサポート対象プラットフォームとする

## References

- [要件定義書](.scrum/requirements.md)
- [Bubbletea Documentation](https://github.com/charmbracelet/bubbletea)
- [Glamour Documentation](https://github.com/charmbracelet/glamour)
- [Lipgloss Documentation](https://github.com/charmbracelet/lipgloss)
- [The Elm Architecture](https://guide.elm-lang.org/architecture/)
