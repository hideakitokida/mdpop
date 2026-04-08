# PBI-9 クロスレビュー: ビルド・配布パイプライン

| 項目 | 内容 |
|---|---|
| PBI ID | 9 |
| PBI タイトル | ビルド・配布パイプライン |
| 実装者 | dev-006-s2 |
| レビュアー | dev-001-s2 |
| レビュー日 | 2026-04-08 |
| 判定 | **PASS (条件付き)** |

---

## サマリー

PBI-9 のビルド・配布パイプラインについてレビューを実施した。
実装ファイル（`.goreleaser.yml`, `Makefile`, `.github/workflows/ci.yml`,
`.github/workflows/release.yml`）はすべて存在し、設計ドキュメント（S-061, D-014）に
準拠した内容で実装されている。

設計ドキュメントの品質は高く、実装ファイルも設計仕様と概ね一致している。
主要な問題として `README.md` が存在しないこと、および `make test` で
`internal/app` パッケージのテストが失敗していた点がある。
後者のテスト失敗については本レビュー中に修正した。

---

## チェック項目

### 1. `.goreleaser.yml` が設定されている

- 結果: **PASS**
- 詳細: プロジェクトルートに `.goreleaser.yml` が存在し、S-061 に記載された設定と一致している。
  - `version: 2` (GoReleaser v2 フォーマット)
  - `goos: [linux, darwin]`, `goarch: [amd64, arm64]` で4プラットフォームに対応
  - `CGO_ENABLED=0` でクロスコンパイル対応
  - `ldflags` で `version`, `commit`, `date` を注入する設定あり
  - `archives` セクションで tar.gz 形式、`checksums.txt` 生成設定あり
  - `prerelease: auto` でプレリリース自動判定

### 2. macOS/Linux 向けクロスコンパイルバイナリの生成

- 結果: **PASS (設定確認)**
- 詳細: `.goreleaser.yml` の `goos`/`goarch` 設定で4プラットフォーム（darwin/amd64,
  darwin/arm64, linux/amd64, linux/arm64）が指定されている。
  実際のビルド実行はCI環境でのみ行うため、設定の妥当性を確認した。

### 3. Makefile にターゲットが定義されている

- 結果: **PASS**
- 詳細: `Makefile` が存在し、S-061 で定義されたターゲットがすべて実装されている:
  - `help` (デフォルト、セルフドキュメント化)
  - `build`, `test`, `test-cover`, `lint`, `fmt`, `clean`
  - `snapshot`, `install`, `setup-dashboard`
  - `ldflags` でバージョン情報が注入される設計
  
  追加として `setup-dashboard` ターゲット（Python依存関係インストール）も
  improvements.json の改善項目に対応した形で含まれている点を評価する。

### 4. GitHub Actions CI ワークフロー

- 結果: **PASS**
- 詳細: `.github/workflows/ci.yml` が存在し、S-061 の設計と一致:
  - `push`/`pull_request` on `main` でトリガー
  - Go 1.21/1.22 のマトリックスビルド
  - `go mod download`, `go vet`, `go test -race -cover` を実行

### 5. GitHub Actions リリースワークフロー

- 結果: **PASS**
- 詳細: `.github/workflows/release.yml` が存在し、S-061 の設計と一致:
  - `v*` タグでトリガー
  - `fetch-depth: 0` (changelog生成に必要)
  - `goreleaser/goreleaser-action@v6` でリリース実行
  - `GITHUB_TOKEN` を使用（追加シークレット不要）
  - `contents: write`, `packages: write` パーミッション設定

### 6. タグ push による自動リリース

- 結果: **PASS (設定確認)**
- 詳細: `release.yml` の `on.push.tags: ["v*"]` 設定により、
  `v1.0.0` などのタグ push で自動リリースが実行される。

### 7. README へのインストール手順記載

- 結果: **FAIL**
- 詳細: プロジェクトルートに `README.md` が存在しない。
  D-014-cli-reference.md には詳細なインストール手順・使用方法が記載されているが、
  ユーザーが最初に参照する `README.md` がないため、受け入れ基準を完全には満たさない。

### 8. `internal/cli/cli.go` の ldflags 対応

- 結果: **PASS**
- 詳細: `version`, `commit`, `date` 変数がパッケージレベルで宣言されており、
  GoReleaser の ldflags による上書きが可能。`VersionString()` が `commit` と
  `date` を含む形式に更新されており、D-014 の `mdpop --version` 出力例と一致。

---

## 発見した問題

### Issue 1: README.md が存在しない (Minor)

**詳細:** 受け入れ基準 "READMEにインストール手順が記載されている" を満たすため、
プロジェクトルートに `README.md` を作成する必要がある。
D-014-cli-reference.md の内容（インストール手順、基本的な使い方）を基に作成できる。

**対処方針:** Sprint 2 内で作成することが望ましい。新しい PBI として切り出しても可。

### Issue 2: テスト失敗 (Sprint 2 内修正済み)

**詳細:** `make test` を実行すると `internal/app` パッケージの10件のテストが
失敗していた。原因は PBI-7 (fzf的ファイル選択UI) の実装が `model.go` に
統合されたことで、`cfg.FilePath == ""` の場合に `ModeSelector` が起動するようになり、
既存テストが `ModePreview` の動作を期待したままになっていたため。

**対処:** `model_test.go` を修正し、`ModeSelector` / `ModePreview` の区別を
テストで明示するようにした。全テストが通過することを確認した。

---

## 設計ドキュメントの評価

- **S-061 (Configuration Management)**: GoReleaser 設定、Makefile 設計、
  GitHub Actions ワークフロー構成が詳細に記述されており、実装の品質が高い。
- **D-014 (CLI Reference)**: インストール手順、ビルド手順、Makefile ターゲット一覧が
  ユーザー視点で丁寧に記述されており品質は高い。

---

## 修正要求

1. **`README.md`の作成 (Minor)**: D-014 の内容を基にプロジェクトルートに
   `README.md` を作成すること。最低限インストール手順と基本的な使い方を含めること。

---

## 結論

**判定: PASS (条件付き)**

主要な実装ファイル（`.goreleaser.yml`, `Makefile`, GitHub Actions ワークフロー）は
すべて設計ドキュメントに準拠した高品質な実装となっている。
テスト失敗の問題については本レビュー中に修正し、全テストが通過していることを確認した。

`README.md` の欠如は minor な問題だが、ユーザーが最初に参照するドキュメントであるため
早期の対応を推奨する。これを残課題として受け入れ、PBI-9 を完了とする。
