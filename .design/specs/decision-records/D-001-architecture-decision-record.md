---
catalog_id: D-001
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
    summary: "PBI-1: 初期アーキテクチャ決定を記録。TEAパターン採用、flag パッケージ選定、ディレクトリ構成を決定。"
    pbis: [1]
---

# Architecture Decision Record

## Overview

mdpop プロジェクトにおけるアーキテクチャ決定を記録する。
各決定は Context (背景)、Decision (決定)、Consequences (結果) の
形式で記述する。

## Design Details

### ADR-001: TUI フレームワークに Bubbletea を採用

**Context:**
mdpop は tmux popup 内でリッチな TUI を表示する必要がある。
Go の TUI フレームワークとして主に以下の候補がある:
- Bubbletea (Charm 社)
- tview
- tcell (低レベル)

**Decision:**
Bubbletea を採用する。

**Consequences:**
- TEA (The Elm Architecture) パターンにより、状態管理が予測可能でテストしやすい
- Lipgloss/Glamour と同じ Charm エコシステムで統一的な開発体験
- コンポーネント指向で、将来の機能追加 (ファイル選択 UI, スクロール等) が容易
- TEA パターンの学習コストがやや存在するが、コードの見通しが良くなる

### ADR-002: CLI 引数解析に Go 標準 flag パッケージを使用

**Context:**
CLI 引数解析のフレームワークとして以下の選択肢がある:
- Go 標準 `flag` パッケージ
- `github.com/spf13/cobra`
- `github.com/urfave/cli`

**Decision:**
Sprint 1 では Go 標準の `flag` パッケージを使用する。

**Consequences:**
- 外部依存を最小限に抑えられる
- シンプルなフラグ (`--help`, `--version`) と位置引数には十分
- サブコマンド (`mdpop popup` 等) が必要になる将来の Sprint で
  cobra への移行を検討する
- 移行時の影響範囲は `internal/cli` パッケージに閉じるため、
  リスクは低い

### ADR-003: internal パッケージによるモジュール分離

**Context:**
Go のパッケージ構成として、全てを1パッケージにまとめるか、
役割ごとにパッケージを分けるかの選択がある。

**Decision:**
`internal/` 配下に `app/`, `cli/`, `render/`, `platform/` の
サブパッケージを配置する。

**Consequences:**
- `internal/` により外部からのインポートが Go コンパイラレベルで防止される
- 各パッケージの責務が明確になり、テストが容易
- パッケージ間の依存方向が一方向 (`cmd → app → render`, `cmd → cli`) になる
- 小規模プロジェクトにはやや過剰に見えるが、将来の機能追加を見据えた構成

### ADR-004: AltScreen モードの採用

**Context:**
TUI アプリケーションの画面表示方式として、通常スクリーンと
代替スクリーン (AltScreen) の2つがある。

**Decision:**
`tea.WithAltScreen()` を使用して代替スクリーンモードで起動する。

**Consequences:**
- TUI 表示がターミナルの既存出力を保持する
- TUI 終了後にターミナルが元の状態に復帰する
- tmux popup 内での表示に適している
- less/vim と同様の挙動でユーザーの期待に沿う

## Constraints

- 決定の変更は Change Process (FR-016) に従い、Scrum Master を通じて承認を得る
- 各決定は Sprint ID とともに記録し、いつ決定されたかを追跡可能にする

## References

- [S-001 System Architecture](../system-wide/S-001-system-architecture.md)
- [S-002 Application Overview](../system-wide/S-002-application-overview.md)
- [要件定義書](../../.scrum/requirements.md)
