---
catalog_id: S-050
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
    summary: "PBI-1: テスト戦略を定義。CLI引数解析のユニットテスト、Bubbleteaモデルのテスト方針を策定。"
    pbis: [1]
---

# Test Strategy

## Overview

mdpop のテスト戦略を定義する。Go 標準の `testing` パッケージを使用し、
ユニットテストを中心にテストカバレッジを確保する。

## Design Details

### テストレベル

| レベル | ツール | 対象 | Sprint |
|---|---|---|---|
| ユニットテスト | `go test` | 各パッケージの関数単位 | 1〜 |
| 統合テスト | `go test` (ビルドタグ) | パッケージ間連携 | 2〜 |
| E2E テスト | 手動 / スクリプト | tmux popup 上での動作 | 4〜 |

### Sprint 1 テスト計画

#### internal/cli パッケージのテスト

`internal/cli/cli_test.go`:

| テストケース | 入力 | 期待結果 |
|---|---|---|
| ファイルパス指定 | `["test.md"]` (存在するファイル) | `Config.FilePath = "test.md"` |
| --help フラグ | `["--help"]` | `Config.ShowHelp = true` |
| -h 短縮フラグ | `["-h"]` | `Config.ShowHelp = true` |
| --version フラグ | `["--version"]` | `Config.ShowVersion = true` |
| -v 短縮フラグ | `["-v"]` | `Config.ShowVersion = true` |
| 引数なし | `[]` | `Config.FilePath = ""`, エラーなし |
| 存在しないファイル | `["nonexistent.md"]` | error を返す |
| 不明なフラグ | `["--unknown"]` | error を返す |
| 複数引数 | `["a.md", "b.md"]` | error を返す |

テスト用ファイルは `t.TempDir()` を使用して作成し、テスト終了後に
自動クリーンアップする。

#### internal/app パッケージのテスト

`internal/app/model_test.go`:

| テストケース | 内容 |
|---|---|
| NewModel でファイルパスあり | content にファイル内容がセットされる |
| NewModel でファイルパスなし | content にウェルカムメッセージがセットされる |
| Update で q キー | quitting = true, tea.Quit が返る |
| Update で Ctrl+C | quitting = true, tea.Quit が返る |
| Update で Esc | quitting = true, tea.Quit が返る |
| Update で WindowSizeMsg | width/height が更新される |
| View の出力にヘッダーが含まれる | "mdpop" が含まれる |
| View の出力にフッターが含まれる | "q: quit" が含まれる |

Bubbletea のテストは `tea.KeyMsg` や `tea.WindowSizeMsg` を直接
Model の `Update` メソッドに渡すことで行う (Bubbletea プログラム
自体の起動は不要)。

### テスト実行

```bash
# 全テスト実行
go test ./...

# カバレッジ付き
go test -cover ./...

# 特定パッケージ
go test ./internal/cli/
go test ./internal/app/
```

### テスト方針

- テーブル駆動テスト (`t.Run` + サブテスト) を使用する
- テスト用の一時ファイルは `t.TempDir()` で管理する
- モックは使用しない (Sprint 1 の範囲では外部依存がないため)
- テストファイルは対象パッケージと同じディレクトリに配置する

## Constraints

- tmux が必要なテスト (E2E) は Sprint 4 以降で対応する。
  CI 環境では tmux なしで実行可能なユニットテストのみを実行する
- Bubbletea のプログラム起動を伴うテスト (`tea.NewProgram`) は
  ターミナルが必要なため、ユニットテストでは Model の メソッドを
  直接呼び出す方式を採用する

## References

- [Go Testing Documentation](https://pkg.go.dev/testing)
- [Bubbletea Testing](https://github.com/charmbracelet/bubbletea#testing)
- [S-002 Application Overview](../system-wide/S-002-application-overview.md)
