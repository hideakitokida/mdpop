---
catalog_id: S-040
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
    summary: "PBI-1: Sprint 1のビジネスロジックを定義。CLI引数の優先順位、ファイルパス検証、終了処理のルール。"
    pbis: [1]
---

# Business Rule / Domain Logic

## Overview

mdpop のコアとなるビジネスルールとドメインロジックを定義する。
Sprint 1 では CLI 引数解析、ファイルパス解決、アプリケーションの
起動・終了に関するルールが対象。

## Design Details

### BR-001: ファイルパス解決の優先順位

ファイルパスの決定は以下の優先順位に従う (Sprint 1 では 1 と 4 のみ):

1. **CLI 引数で明示的に指定** — 最優先
2. クリップボードに有効なファイルパスがある (Sprint 6)
3. fzf 的ファイル選択 UI で選択 (Sprint 7)
4. **ファイルパス未指定** — ウェルカムメッセージを表示

### BR-002: ファイルパスの検証ルール

CLI 引数でファイルパスが指定された場合、以下の検証を行う:

1. パスが空文字列でないこと
2. パスが指すファイルが存在すること (`os.Stat` でチェック)
3. パスが通常ファイルであること (ディレクトリでないこと)
4. ファイルが読み取り可能であること

検証に失敗した場合はエラーメッセージを表示して終了コード 1 で終了する。

### BR-003: アプリケーション終了のトリガー

以下のいずれかでアプリケーションが終了する:

| トリガー | 終了コード | 説明 |
|---|---|---|
| `q` キー | 0 | 正常終了 |
| `Esc` キー | 0 | 正常終了 |
| `Ctrl+C` | 0 | 中断終了 (Bubbletea が処理) |
| `--help` フラグ | 0 | ヘルプ表示後に終了 (TUI を起動しない) |
| `--version` フラグ | 0 | バージョン表示後に終了 (TUI を起動しない) |
| CLI 引数エラー | 1 | エラーメッセージ表示後に終了 |
| ファイル不在 | 1 | エラーメッセージ表示後に終了 |

### BR-004: --help / --version の表示ルール

- `--help` と `--version` は TUI を起動せずに stdout に出力して終了する
- 両方が同時に指定された場合、`--help` を優先する
- ファイルパスと同時に指定された場合、フラグが優先される

### 将来の Sprint で追加予定のビジネスルール

- BR-005: クリップボード連携のファイルパス検出ロジック (Sprint 6)
- BR-006: ファイル種別 (Markdown vs コード) の自動判定 (Sprint 2/3)
- BR-007: tmux 環境検出とバージョンチェック (Sprint 4)

## Constraints

- ファイルパス検証は CLI 解析時に一度だけ行い、TUI 起動後は再検証しない
- エラーメッセージは stderr に出力し、ヘルプ・バージョンは stdout に出力する
- 終了コードは UNIX の慣例に従い、正常終了 = 0、異常終了 = 1

## References

- [S-002 Application Overview](../system-wide/S-002-application-overview.md)
- [S-020 API Specification](../interface/S-020-api-specification.md)
- [要件定義書](../../.scrum/requirements.md)
