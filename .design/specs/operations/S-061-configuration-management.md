---
catalog_id: S-061
created_sprint: "2"
last_updated_sprint: "3"
related_pbis: [5, 9]
frozen: false
revision_history:
  - sprint: "2"
    author: "scrum-master"
    date: "2026-04-08"
    summary: "Initial stub created"
    pbis: [5, 9]
  - sprint: "2"
    author: "dev-006-s2"
    date: "2026-04-08"
    summary: "PBI-9: ビルド・配布パイプラインの設計。GoReleaser設定、Makefile、GitHub Actions CI/CDワークフロー、クロスコンパイル戦略を詳細設計。"
    pbis: [9]
  - sprint: "3"
    author: "dev-002-s3"
    date: "2026-04-08"
    summary: "PBI-5: tmuxキーバインド設定のTPMプラグイン設計を追加。tmux/ディレクトリ構造、mdpop.tmuxエントリーポイント、mdpop_popup.shスクリプト、@mdpop-keyオプション設計を詳細化。"
    pbis: [5]
---

# Configuration Management

## Overview

mdpop のビルド・配布パイプラインと設定管理の設計を定義する。
GoReleaser を使用して macOS/Linux 向けクロスコンパイルバイナリを生成し、
GitHub Actions で自動リリースワークフローを構築する。

本ドキュメントは PBI-9「ビルド・配布パイプライン」の設計仕様を中心に扱う。

## Design Details

### ディレクトリ構造 (PBI-9 追加分)

```
mdpop/
├── .goreleaser.yml          # GoReleaser 設定ファイル
├── Makefile                 # ビルド・テスト・リリースの統合タスク
├── .github/
│   └── workflows/
│       ├── ci.yml           # Pull Request / push on main の CI
│       └── release.yml      # git tag push による自動リリース
├── cmd/
│   └── mdpop/
│       └── main.go          # エントリーポイント (ldflags でバージョン埋め込み)
└── internal/
    └── ...
```

### GoReleaser 設定 (`.goreleaser.yml`)

#### サポートプラットフォーム

| OS    | アーキテクチャ | バイナリ名          |
|-------|---------------|---------------------|
| macOS | amd64         | mdpop_darwin_amd64  |
| macOS | arm64 (M1/M2) | mdpop_darwin_arm64  |
| Linux | amd64         | mdpop_linux_amd64   |
| Linux | arm64         | mdpop_linux_arm64   |

Windows はターゲット外（要件 NFR-001 参照: macOS/Linux のみ対応）。

#### GoReleaser 主要設定

```yaml
# .goreleaser.yml
version: 2

project_name: mdpop

before:
  hooks:
    - go mod tidy

builds:
  - id: mdpop
    main: ./cmd/mdpop
    binary: mdpop
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w
      - -X github.com/hideaki/mdpop/internal/cli.version={{.Version}}
      - -X github.com/hideaki/mdpop/internal/cli.commit={{.Commit}}
      - -X github.com/hideaki/mdpop/internal/cli.date={{.Date}}

archives:
  - id: default
    name_template: "{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}"
    format: tar.gz
    files:
      - README.md
      - LICENSE

checksum:
  name_template: "checksums.txt"

release:
  github:
    owner: hideaki
    name: mdpop
  draft: false
  prerelease: auto
  name_template: "{{.ProjectName}} v{{.Version}}"

changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^chore:"
```

#### バージョン情報の埋め込み

`ldflags` を使って `internal/cli` パッケージの変数にビルド時情報を注入する。
これにより `mdpop --version` が実際のバージョンを表示できる。

```go
// internal/cli/cli.go
var (
    version = "dev"        // GoReleaserがリリース時に上書き
    commit  = "none"       // Gitコミットハッシュ
    date    = "unknown"    // ビルド日時
)
```

### Makefile 設計

Makefile は開発者が日常的に使うタスクをターゲットとして提供する。
GNU Make を前提とし、ヘルプ表示付きのセルフドキュメント化設計とする。

#### 主要ターゲット

| ターゲット   | 説明                                    |
|-------------|----------------------------------------|
| `help`      | 利用可能なターゲットの一覧表示（デフォルト）|
| `build`     | ローカル環境向けバイナリをビルド           |
| `test`      | 全ユニットテストを実行                    |
| `test-cover`| カバレッジレポート付きでテスト実行        |
| `lint`      | go vet / staticcheck によるリント        |
| `fmt`       | gofmt によるコードフォーマット           |
| `clean`     | ビルド成果物の削除                        |
| `release`   | GoReleaser によるリリース（CIで実行）     |
| `snapshot`  | ローカルでの snapshot ビルド確認          |
| `install`   | $GOPATH/bin へのインストール             |

#### Makefile 設計方針

- `BINARY_NAME`, `MODULE_PATH`, `BUILD_DIR` を変数化して柔軟性を確保
- `go build` 時に `-ldflags` でバージョン情報を注入（`dev` ビルドとして）
- `help` ターゲットは `##` コメントから自動生成（セルフドキュメント化）
- CI と開発者が同じ Make ターゲットを使用してコンシステンシーを保つ

### GitHub Actions CI ワークフロー (`.github/workflows/ci.yml`)

#### トリガー条件

- `push` to `main` ブランチ
- `pull_request` to `main` ブランチ

#### CI ジョブ構成

```
ci.yml
└── job: test
    ├── runs-on: ubuntu-latest
    ├── strategy.matrix: go-version: [1.21, 1.22]
    ├── steps:
    │   ├── checkout
    │   ├── setup-go
    │   ├── go mod download
    │   ├── go vet ./...
    │   ├── go test -race -cover ./...
    │   └── golangci-lint (オプション)
    └── (成功で PR マージ可能)
```

CI では `goreleaser release` は実行しない。CI の目的はテストとリントのみ。

### GitHub Actions リリースワークフロー (`.github/workflows/release.yml`)

#### トリガー条件

- `push` の `tags` パターン: `v*` (例: `v1.0.0`, `v0.1.0-beta`)

#### リリースジョブ構成

```
release.yml
└── job: release
    ├── runs-on: ubuntu-latest
    ├── permissions:
    │   ├── contents: write   # GitHub Release の作成
    │   └── packages: write   # (将来の container registry 用)
    ├── steps:
    │   ├── checkout (fetch-depth: 0 必須 - changelog のため)
    │   ├── setup-go
    │   ├── goreleaser/goreleaser-action@v6
    │   │   └── args: release --clean
    │   └── (GITHUB_TOKEN は自動で利用可能)
    └── 成功時: GitHub Releases にバイナリが公開される
```

#### リリースフロー（タグ push からバイナリ公開まで）

```
[開発者] git tag v1.0.0
         git push origin v1.0.0
              ↓
[GitHub Actions] release.yml がトリガー
              ↓
[GoReleaser] 4プラットフォーム向けクロスコンパイル
              ↓
[GoReleaser] tar.gz アーカイブ生成
              ↓
[GoReleaser] checksums.txt 生成
              ↓
[GitHub Actions] GitHub Releases に自動アップロード
              ↓
[ユーザー] GitHub Releases から OS 対応バイナリをダウンロード
```

### バージョニング戦略

Semantic Versioning 2.0 (`MAJOR.MINOR.PATCH`) を採用する。

| バージョン種別 | 例         | タグ形式    |
|--------------|-----------|------------|
| 正式リリース  | 1.0.0     | `v1.0.0`   |
| プレリリース  | 1.0.0-beta| `v1.0.0-beta` |
| パッチリリース| 1.0.1     | `v1.0.1`   |

GoReleaser は `prerelease: auto` 設定により、プレリリースタグ (`-alpha`, `-beta` 等を含む) は GitHub Releases で `Pre-release` としてマーキングされる。

### インストール手順 (ユーザー向け)

ユーザーは以下のいずれかの方法でインストールできる：

1. **GitHub Releases からバイナリをダウンロード** — 最も推奨
2. **Go install** — Go 環境がある場合

詳細は `D-014-cli-reference.md` の Installation セクションを参照。

---

## Sprint 3 / PBI-5: tmux キーバインド設定

### 概要

tmux ユーザーがキーバインド（デフォルト: `prefix + m`）を押すだけで、mdpop が
tmux popup として起動する仕組みを提供する。TPM (tmux Plugin Manager) 形式のプラグイン
として実装し、TPM を使わない場合の直接設定方法もサポートする。

### ディレクトリ構造 (PBI-5 追加分)

```
mdpop/
└── tmux/
    ├── mdpop.tmux          # TPMプラグインエントリーポイント（実行可能シェルスクリプト）
    └── scripts/
        └── mdpop_popup.sh  # tmux popup内でmdpopを起動するスクリプト
```

このディレクトリ構造は TPM の標準的なプラグイン構造に準拠している。
TPM は `set -g @plugin` で指定したリポジトリのルートにある `.tmux` 拡張子ファイルを
エントリーポイントとして自動的に実行する。

### `tmux/mdpop.tmux` の設計

TPM プラグインエントリーポイントとなるシェルスクリプト。

**役割:**
- `@mdpop-key` tmux オプションを読み込む
- `tmux bind-key` コマンドで指定キーに mdpop popup 起動をバインドする

**実装:**

```bash
#!/usr/bin/env bash
# mdpop TPM plugin entrypoint
# TPM から自動的に呼び出される。@mdpop-key オプションを読み込み
# キーバインドを登録する。

CURRENT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

# @mdpop-key オプションを取得（未設定の場合は 'm' をデフォルト値として使用）
MDPOP_KEY=$(tmux show-option -gqv "@mdpop-key")
if [ -z "$MDPOP_KEY" ]; then
    MDPOP_KEY="m"
fi

# キーバインドを登録
tmux bind-key "$MDPOP_KEY" run-shell "$CURRENT_DIR/scripts/mdpop_popup.sh"
```

**設計のポイント:**
- `tmux show-option -gqv "@mdpop-key"` でグローバルオプションを読み込む
  - `-g`: グローバルオプション
  - `-q`: オプションが存在しない場合にエラーを出力しない（quiet）
  - `-v`: 値のみを出力（オプション名を含まない）
- `CURRENT_DIR` の動的解決により、プラグインがどのディレクトリにインストールされても動作する
- ファイルは実行権限が必要（`chmod +x tmux/mdpop.tmux`）

### `tmux/scripts/mdpop_popup.sh` の設計

キーバインドが押されたときに実行されるスクリプト。

**役割:**
- `mdpop popup` を呼び出してtmux popup でプレビューを起動する

**実装:**

```bash
#!/usr/bin/env bash
# mdpop をtmux popup内で起動する。
# クリップボードにファイルパスがある場合はそれを使用し、
# なければファイル選択UIを表示する（mdpop popup サブコマンドが処理）。
mdpop popup
```

**設計のポイント:**
- `mdpop popup` サブコマンドは PBI-4 で実装済みの機能を呼び出す
- クリップボード連携 (PBI-6) とファイル選択 UI (PBI-7) は `mdpop popup` 内で処理されるため、
  このスクリプトは単純な委譲のみ行う
- ファイルは実行権限が必要（`chmod +x tmux/scripts/mdpop_popup.sh`）
- 将来の拡張としてオプション（ウィンドウサイズ等）を追加できる設計

### `@mdpop-key` tmux オプション

| オプション | デフォルト値 | 説明 |
|---|---|---|
| `@mdpop-key` | `m` | mdpop popup を起動するキー（prefix に続けて押す）|

**設定例（.tmux.conf）:**

```tmux
# デフォルト（m）のままで使用
set -g @plugin 'user/mdpop'
run '~/.tmux/plugins/tpm/tpm'

# キーを p に変更する場合
set -g @plugin 'user/mdpop'
set -g @mdpop-key 'p'
run '~/.tmux/plugins/tpm/tpm'
```

### TPM を使わない直接設定

TPM を使用していないユーザー向けの設定方法。

```tmux
# .tmux.conf に追加
bind-key m run-shell "mdpop popup"
```

この設定で `prefix + m` を押すと `mdpop popup` が実行される。
`m` を任意のキーに変更することでキーバインドをカスタマイズできる。

### ファイル権限

両スクリプトは実行権限が必要。Git リポジトリに含める際は、
事前に `chmod +x` を実行しておく:

```bash
chmod +x tmux/mdpop.tmux
chmod +x tmux/scripts/mdpop_popup.sh
```

Git でトラッキングする場合は以下で確認:

```bash
git ls-files --stage tmux/
# 実行可能ファイルは mode 100755 で表示される
```

### インストールフロー（TPM使用時）

```
[ユーザー] .tmux.conf に set -g @plugin 'user/mdpop' を追加
         ↓
[ユーザー] prefix + I を押す
         ↓
[TPM] GitHub から mdpop リポジトリを ~/.tmux/plugins/mdpop にクローン
         ↓
[TPM] tmux/mdpop.tmux を実行
         ↓
[mdpop.tmux] @mdpop-key オプションを読み込み（デフォルト: 'm'）
         ↓
[mdpop.tmux] tmux bind-key 'm' run-shell "~/.tmux/plugins/mdpop/tmux/scripts/mdpop_popup.sh" を実行
         ↓
[完了] prefix + m でmdpop popupが起動するようになる
```

---

## Constraints

- **CGO_ENABLED=0**: クロスコンパイルを可能にするため CGO を無効化する。
  これにより外部 C ライブラリへの依存がなく、完全に静的リンクされたバイナリが生成される
- **Go 1.21+**: `go.mod` に記載の通り。GoReleaser の matrix も Go 1.21 を最小版とする
- **GITHUB_TOKEN**: GitHub Actions では自動提供される `GITHUB_TOKEN` を使用する。
  追加のシークレット設定は不要
- **goreleaser release はローカルでは実行しない**: ローカルでは `goreleaser release --snapshot --clean` のみ。
  本番リリースは必ず GitHub Actions 経由で実行する
- **fetch-depth: 0**: GoReleaser の changelog 生成に全 git 履歴が必要なため、
  release.yml では `fetch-depth: 0` を指定する
- **TPM プラグインの実行権限**: `tmux/mdpop.tmux` および `tmux/scripts/mdpop_popup.sh` は
  実行権限（mode 100755）が必要。Git リポジトリで権限を保持するために注意が必要
- **シェルの互換性**: シェバン `#!/usr/bin/env bash` を使用することで、bash が `/usr/bin/bash`
  以外の場所にある環境（例: macOS Homebrew）でも動作する

## References

- [GoReleaser Documentation](https://goreleaser.com/intro/)
- [goreleaser/goreleaser-action](https://github.com/goreleaser/goreleaser-action)
- [TPM (tmux Plugin Manager)](https://github.com/tmux-plugins/tpm)
- [S-001 System Architecture](.design/specs/system-wide/S-001-system-architecture.md)
- [D-014 CLI Reference](.design/specs/docs/D-014-cli-reference.md)
- [要件定義書](.scrum/requirements.md) — NFR-004: 配布の手軽さ、FR-002: デュアル起動方式
