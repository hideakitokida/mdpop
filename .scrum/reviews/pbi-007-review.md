# PBI-7 クロスレビュー結果

**PBI:** 7 — fzf的ファイル選択UI
**実装者:** dev-005-s2
**レビュアー:** dev-006-s2
**日付:** 2026-04-08
**スプリント:** 2

---

## サマリー

PBI-7「fzf的ファイル選択UI」の実装を、設計ドキュメント（S-034-ux-flow-user-journey.md、S-031-ui-component-design.md）および受け入れ基準に基づいてレビューした。

実装は設計仕様を忠実に実装しており、機能面では全受け入れ基準を満たしている。ただし、`internal/app/model_test.go` においてPBI-7の実装変更（`ModeSelector`の追加）によって既存のテストが壊れていた。レビュー中にこれを検出し、スプリントスコープ内でレビュアー（dev-006-s2）が修正した。

---

## チェック項目

### 受け入れ基準の確認

| # | 受け入れ基準 | 実装状況 | 備考 |
|---|------------|---------|------|
| 1 | ファイルパス未指定かつクリップボードにも有効なパスがない場合にファイル選択UIが表示される | 合格 | `NewModel(cfg)` で `cfg.FilePath == ""` の場合に `ModeSelector` を設定。`main.go` のクリップボード連携（PBI-6）と統合済み |
| 2 | カレントディレクトリ配下のファイルが一覧表示される | 合格 | `ScanFiles(".")` でWalkDirによる再帰スキャン実装済み |
| 3 | インクリメンタル検索（タイプして絞り込み）ができる | 合格 | `filterFiles()` による大文字小文字非区別のサブストリングマッチング実装済み |
| 4 | 上下キー/j/kでファイルを選択できる | 合格 | `tea.KeyUp`/`tea.KeyDown` および `"j"`/`"k"` キー処理実装済み |
| 5 | Enterでファイルを確定しプレビューに遷移する | 合格 | `tea.KeyEnter` で `Chosen` を設定し、`updateSelector` で `ModePreview` へ遷移 |
| 6 | Escでキャンセルして終了できる | 合格 | `tea.KeyEscape`/`tea.KeyCtrlC` で `Quitting = true` → `tea.Quit` |
| 7 | .md/.go/.py/.js/.ts/.rs/.sh/.yaml/.jsonなどの対応ファイルが優先表示される | 合格 | `tier1Extensions` マップで定義、tier1が先頭に並ぶ |

### 設計仕様との整合性

| チェック項目 | 結果 | 詳細 |
|------------|------|------|
| `SelectorModel` の構造体フィールド | 合格 | `files`, `filtered`, `cursor`, `query`, `width`, `height`, `Chosen`, `Quitting` — 設計通り |
| `FileEntry` 型 | 合格 | `Path string`, `Tier int` — 設計通り |
| `FilesScannedMsg` メッセージ型 | 合格 | 設計仕様の `filesScannedMsg` をエクスポートして `FilesScannedMsg` として実装 |
| ファイルスキャンの非同期実行 | 合格 | `ScanFilesCmd` で `tea.Cmd` として実装 |
| tier 1 拡張子の優先表示 | 合格 | `.md`, `.go`, `.py`, `.js`, `.ts`, `.rs`, `.sh`, `.yaml`, `.yml`, `.json` |
| ドットディレクトリの除外 | 合格 | `strings.HasPrefix(d.Name(), ".")` でSkipDir |
| バイナリ拡張子の除外 | 合格 | `binaryExtensions` マップで19種類を除外 |
| 画面レイアウト | 合格 | ヘッダー1行 + 検索欄1行 + リスト + フッター1行 |
| ウィンドウスライドスクロール | 合格 | `offset = max(0, cursor - listHeight + 1)` |
| Lipgloss スタイル | 合格 | selectedStyle, normalStyle, promptStyle, emptyStyle — 設計のカラーコードと一致 |
| `app.Model` との統合 | 合格 | `AppMode`, `ModeSelector`, `ModePreview` — 設計通り |

### テスト品質

| チェック項目 | 結果 | 詳細 |
|------------|------|------|
| `internal/ui/scanner_test.go` | 合格 | 9テスト: tier順、アルファベット順、ドットディレクトリ除外、バイナリ除外、再帰スキャン等 |
| `internal/ui/selector_test.go` | 合格 | 27テスト: filterFiles、キー操作、状態遷移、View確認等 |
| `internal/app/model_test.go` | 修正済み | PBI-7実装で既存テストが壊れていたため修正（後述） |

### コードスタイル

| チェック項目 | 結果 | 備考 |
|------------|------|------|
| `go vet` | 合格 | 警告なし |
| `gofmt` | 合格 | フォーマット済み |
| コメント・ドキュメンテーション | 合格 | 全エクスポート関数にGoDocコメントあり |
| パッケージ依存関係 | 合格 | `internal/platform` が `internal/cli` に依存していない（設計制約通り） |

---

## 発見した問題と対処

### 問題 (深刻度: 中 — テスト失敗)

**説明:** `internal/app/model_test.go` の既存テスト10件がPBI-7の実装によって失敗していた。

**原因:** PBI-7でファイルパス未指定時の動作が「ウェルカムメッセージ表示（ModePreview相当）」から「ファイル選択UI（ModeSelector）」に変更されたが、テストが旧動作を前提としていた。

**影響テスト:**
- `TestNewModel_WithoutFilePath` — `content` が `"Welcome to mdpop"` を含むと期待していたが、SelectorモードではContent空
- `TestUpdate_QuitOnQ/Ctrl+C/Esc` — `cfg.FilePath = ""` でModeSelector起動になり、qキーがPreviewの終了ハンドラを通らない
- `TestUpdate_WindowSizeMsg/UpdatesViewport/Resize` — SelectorモードではViewportが初期化されない
- `TestView_LoadingBeforeWindowSize/ContainsFooter/ContainsScrollHints` — SelectorモードのView出力が旧テストの期待値と異なる
- `TestInit_ReturnsNil` — SelectorモードではInit()がnilではなくScanCmdを返す
- `TestModel_ViewportUsed` — SelectorモードのViewportがゼロ値

**修正内容:** レビュースコープ内でレビュアー（dev-006-s2）が `model_test.go` を修正した:
- `newPreviewModelForTest()` ヘルパー関数を追加（ModePreviewのモデルをテスト用に作成）
- `TestNewModel_WithoutFilePath` をModeSelector動作を検証するよう更新
- `TestUpdate_Quit*` の3テストをPreviewモードのファイルを使用するよう更新
- `TestUpdate_WindowSize*` の3テストをPreviewモードを使用するよう更新
- `TestView_LoadingBeforeWindowSize` をPreviewモードで確認するよう更新
- `TestView_ContainsHeader/Footer/ScrollHints` をPreviewモードのファイルを使用するよう更新
- `TestInit_ReturnsNil` を `TestInit_PreviewModeReturnsNil` と `TestInit_SelectorModeReturnsCmd` の2テストに分割
- `TestModel_ViewportUsed` をPreviewモードを明示するよう更新
- `TestView_SelectorModeShowsMdpop` を新規追加（SelectorモードのView確認）

---

## 特記事項（良い点）

1. **設計への忠実な実装:** S-034の設計仕様（`SelectorModel`、`FileEntry`、`FilesScannedMsg`等）をほぼそのまま実装しており、設計と実装の乖離がほとんどない。

2. **Unicode対応:** Backspaceの削除処理で `[]rune` を使用しており、日本語等のマルチバイト文字のクエリを正しく処理できる。

3. **テストの充実度:** `internal/ui` パッケージは36テストで高いカバレッジを達成。特に境界値テスト（cursor の上下限、空リストでのEnter等）が丁寧に実装されている。

4. **ゼロ値での安全な動作:** `ScanFiles` エラー時に `ScanFilesCmd` がエラーを無視して空スライスを返す設計は、UIの安定性を確保する良い設計。

5. **設計に存在しなかった改善:** `Chosen`/`Quitting` をエクスポートフィールドにしたことで `app/model.go` からの参照が自然になっている（設計では未エクスポートだったが、Goのパッケージ境界を考慮した適切な判断）。

---

## 判定

**合格（条件付き）** — 実装は全受け入れ基準を満たし、設計との整合性も高い。

テストの壊れはレビュー中に修正済み。PBI-7の実装本体は品質が高く、承認する。

---

**ステータス:** PASSED（修正適用済み）
