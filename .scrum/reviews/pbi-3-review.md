# PBI-3 レビュー: コードファイルのシンタックスハイライト

**レビュアー:** dev-003-s2
**実装者:** dev-002-s2
**レビュー日:** 2026-04-08
**ステータス:** FAIL（実装不完全）

---

## サマリー

PBI-3「コードファイルのシンタックスハイライト」の実装を受け入れ基準および設計ドキュメントに照らしてレビューした。

**結論: コアとなる実装ファイル `internal/render/code.go` が存在せず、受け入れ基準の大部分を満たしていない。**

---

## チェック項目

### 1. 設計ドキュメントとの整合性

設計ドキュメント (`S-032-design-system-style-guide.md`) では以下を規定している:

```
internal/render/
├── markdown.go    # Glamour による Markdown レンダリング (PBI-2)
└── code.go        # シンタックスハイライト (PBI-3)
```

**問題: `internal/render/code.go` が存在しない。**

### 2. 受け入れ基準のチェック

| 受け入れ基準 | 判定 | 詳細 |
|---|---|---|
| `.go, .py, .js, .ts, .rs, .sh, .yaml, .json` ファイルがシンタックスハイライト付きで表示される | FAIL | `code.go` が存在せず実装なし |
| ファイル拡張子に基づいて言語が自動判定される | PARTIAL | `DetectFileType` は `.md` と `PlainText` のみ判定し、コード拡張子はすべて `FileTypePlainText` として扱われる |
| 行番号が表示される | FAIL | 実装なし |
| 未知の拡張子のファイルはプレーンテキストとして表示される | PASS | `FileTypePlainText` として正しく処理される |
| MDファイルとコードファイルを拡張子で自動的に切り替えてレンダリングする | FAIL | コード用レンダリングが存在しない |

### 3. コードレビュー

#### `internal/render/markdown.go`

- `DetectFileType` 関数でコード拡張子（`.go`, `.py`, `.js` 等）を `FileTypePlainText` として扱っている
- `FileTypeCode` 定数が追加されておらず、コードとプレーンテキストを区別できない
- テスト `TestDetectFileType` もコード拡張子を `FileTypePlainText` として期待しており、PBI-3実装を前提としていない

#### `internal/app/model.go`

- `renderContent()` メソッドで Markdown 以外は生テキストを返すロジックのみ
- コードファイル用のシンタックスハイライト処理が存在しない

### 4. テスト状況

全テストスイートを実行した結果:

```
$ go test -count=1 ./...
ok   github.com/hideaki/mdpop/internal/app       (全テスト通過)
ok   github.com/hideaki/mdpop/internal/cli       (全テスト通過)
ok   github.com/hideaki/mdpop/internal/platform  (全テスト通過)
ok   github.com/hideaki/mdpop/internal/render    (全テスト通過)
ok   github.com/hideaki/mdpop/internal/ui        (全テスト通過)
```

既存テストは全て通過しているが、PBI-3の機能（コードシンタックスハイライト）に対するテストが存在しない。

---

## 発見された問題

### 問題1: `internal/render/code.go` が未実装（重大）

**影響:** PBI-3の中核機能が存在しない。コードファイルはすべてプレーンテキストとして表示される。

**対処方針:** スプリント内での修正は困難と判断。新しいPBIとして追跡を推奨。

### 問題2: `DetectFileType` がコード拡張子を未対応（重大）

**影響:** `.go`, `.py`, `.js`, `.ts`, `.rs`, `.sh`, `.yaml`, `.json` がすべて `FileTypePlainText` として扱われ、シンタックスハイライトが適用されない。

**対処方針:** 問題1の修正と併せて対応が必要。

### 問題3: 行番号表示機能が未実装（重大）

**影響:** 受け入れ基準「行番号が表示される」を満たせない。

**対処方針:** 問題1・2の修正と併せて対応が必要。

---

## 対応方針

### スプリント内では対応困難

PBI-3の実装（`internal/render/code.go`）はスプリント内での対応が困難。新しいPBIとして登録し、次スプリントで実装することを推奨する。

chroma（Glamourが内部で使用するシンタックスハイライトライブラリ）が `go.mod` に既にインポートされているため、次スプリントでの実装コストは低い。

---

## 新PBIの登録

以下の内容で新PBIを `backlog.json` に追加することを提案する:

- **タイトル:** コードファイルのシンタックスハイライト実装 (PBI-3 再実装)
- **説明:** `internal/render/code.go` の実装。Chromaライブラリによるシンタックスハイライト、`DetectFileType` のコード拡張子対応、行番号表示。
- **依存:** PBI-2（完了済み）
- **受け入れ基準:** PBI-3の受け入れ基準をそのまま引き継ぐ

---

## 判定

**FAIL** — PBI-3の中核実装（`internal/render/code.go`）が存在せず、受け入れ基準の大部分を満たしていない。PBI-3のステータスは `in_progress` のまま維持し、未対応の機能を新PBIとして登録することを推奨する。
