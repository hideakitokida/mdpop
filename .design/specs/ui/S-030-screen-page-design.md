---
catalog_id: S-030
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
    summary: "PBI-1: Sprint 1の最小限TUI画面レイアウトを定義。ヘッダー、メインコンテンツ、フッターの3領域構成。"
    pbis: [1]
---

# Screen / Page Design

## Overview

mdpop の TUI 画面構成を定義する。Sprint 1 では最小限のプレビュー画面のみ
を実装する。将来の Sprint でファイル選択画面やヘルプオーバーレイを追加する。

## Design Details

### 画面一覧

| 画面 | Sprint | 説明 |
|---|---|---|
| プレビュー画面 | 1 | ファイル内容のプレビュー表示 (Sprint 1 は生テキスト) |
| ファイル選択画面 | 7 | fzf 的なファイル選択 UI |
| エラー画面 | 1 | エラー発生時の表示 |

### プレビュー画面 (Sprint 1)

Sprint 1 ではファイルの生テキストを表示する最小限の画面を実装する。

```
┌─────────────────────────────────────────┐
│  mdpop  README.md                       │ ← ヘッダー (1行)
├─────────────────────────────────────────┤
│                                         │
│  # Welcome to mdpop                     │ ← メインコンテンツ
│                                         │    (高さ: 全体 - ヘッダー - フッター)
│  This is a preview tool for...          │
│                                         │
│                                         │
├─────────────────────────────────────────┤
│  q: quit  esc: quit                     │ ← フッター (1行)
└─────────────────────────────────────────┘
```

**レイアウト構成:**

| 領域 | 高さ | 内容 |
|---|---|---|
| ヘッダー | 1行 | アプリ名 + ファイルパス |
| メインコンテンツ | 残り全て | ファイル内容 or ウェルカムメッセージ |
| フッター | 1行 | キーバインドヘルプ |

**ウェルカムメッセージ (ファイルパス未指定時):**

```
  Welcome to mdpop!

  Usage: mdpop <filepath>

  Press q to quit.
```

**エラー表示 (ファイル読み込み失敗時):**

```
  Error: could not read file "nonexistent.md"

  Press q to quit.
```

### 画面遷移 (Sprint 1)

Sprint 1 の画面遷移は極めてシンプル:

```
[起動] → [プレビュー画面] → [q/Ctrl+C/Esc] → [終了]
```

将来の Sprint での画面遷移:

```
[起動] → [ファイル未指定?]
           ├── Yes → [ファイル選択画面] → [選択] → [プレビュー画面]
           └── No  → [プレビュー画面]
                                              │
                                              └── [q/Esc] → [終了]
```

## Constraints

- ターミナル幅・高さは `tea.WindowSizeMsg` から動的に取得する
- 最小表示サイズは幅 40 文字、高さ 10 行を想定
- Lipgloss によるスタイリングはターミナルのカラーサポートに依存する

## References

- [S-002 Application Overview](../system-wide/S-002-application-overview.md)
- [S-031 UI Component Design](S-031-ui-component-design.md)
