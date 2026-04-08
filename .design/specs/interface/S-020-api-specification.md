---
catalog_id: S-020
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
    summary: "PBI-1: 内部パッケージ間のインターフェース仕様を定義。cli.Parse, app.NewModel の公開関数シグネチャ。"
    pbis: [1]
---

# API Specification

## Overview

mdpop の内部パッケージ間のインターフェース仕様を定義する。
mdpop は CLI ツールであり、外部向け API (HTTP 等) は存在しない。
ここでは Go パッケージ間の公開関数・型を「内部 API」として定義する。

## Design Details

### internal/cli パッケージ

#### `func Parse(args []string) (*Config, error)`

コマンドライン引数を解析し、Config を返す。

**パラメータ:**
- `args` — `os.Args[1:]` に相当するコマンドライン引数のスライス

**戻り値:**
- `*Config` — 解析結果。`ShowHelp` が `true` の場合でも Config は返る
- `error` — 不正な引数が指定された場合のエラー

**振る舞い:**
- `--help` / `-h` → `Config.ShowHelp = true`
- `--version` / `-v` → `Config.ShowVersion = true`
- 位置引数 → `Config.FilePath` にセット (存在チェック済み)
- 不明なフラグ → `error` を返す
- ファイルが存在しない → `error` を返す

#### `func HelpMessage() string`

ヘルプメッセージ文字列を返す。

#### `func VersionString() string`

バージョン情報文字列を返す。`ldflags` でビルド時に埋め込まれた
バージョン文字列を使用する。

### internal/app パッケージ

#### `func NewModel(cfg *cli.Config) Model`

CLI 設定に基づいて Bubbletea Model を初期化する。

**パラメータ:**
- `cfg` — CLI 引数の解析結果

**戻り値:**
- `Model` — 初期化された Bubbletea Model

**振る舞い:**
- `cfg.FilePath` が空でない場合、ファイルを読み込み `content` にセット
- `cfg.FilePath` が空の場合、ウェルカムメッセージを `content` にセット
- ファイル読み込みに失敗した場合、`err` フィールドにエラーをセット

#### `func (m Model) Init() tea.Cmd`

Bubbletea Model の初期化コマンドを返す。Sprint 1 では `nil` を返す。

#### `func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)`

メッセージに応じてモデルの状態を更新する。

#### `func (m Model) View() string`

現在のモデル状態に基づいて画面文字列を返す。

### パッケージ間の依存関係

```
cmd/mdpop/main.go
    ├── imports internal/cli
    └── imports internal/app
            └── imports internal/cli (Config 型のみ)
```

依存方向は単方向で、循環依存は存在しない。

## Constraints

- `internal/` パッケージは外部からインポートできない (Go の仕様)
- パッケージ間の依存は単方向を維持する
- `app` パッケージは `cli.Config` を受け取るが、`cli` パッケージの
  内部実装には依存しない

## References

- [S-001 System Architecture](../system-wide/S-001-system-architecture.md)
- [S-002 Application Overview](../system-wide/S-002-application-overview.md)
- [S-010 Data Model](../data/S-010-data-model-entity-design.md)
