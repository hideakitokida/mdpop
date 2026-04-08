---
catalog_id: D-014
created_sprint: "2"
last_updated_sprint: "3"
related_pbis: [4, 5, 9]
frozen: false
revision_history:
  - sprint: "2"
    author: "scrum-master"
    date: "2026-04-08"
    summary: "Initial stub created"
    pbis: [5, 9]
  - sprint: "2"
    author: "dev-003-s2"
    date: "2026-04-08"
    summary: "PBI-4: tmux popupサブコマンドのCLIリファレンスを追加。popup起動方法、エラーケース、使用例を含む。"
    pbis: [4]
  - sprint: "2"
    author: "dev-006-s2"
    date: "2026-04-08"
    summary: "PBI-9: インストール手順（GitHub Releasesダウンロード / go install）、ビルド手順、Makefileターゲット一覧、対応ファイル形式、トラブルシューティングを追加。"
    pbis: [9]
  - sprint: "3"
    author: "dev-002-s3"
    date: "2026-04-08"
    summary: "PBI-5: tmuxキーバインド設定のユーザー向けドキュメントを追加。TPMプラグインインストール手順、.tmux.confサンプル設定、@mdpop-keyカスタマイズ方法、TPM不使用時の直接設定方法を記載。"
    pbis: [5]
---

# CLI Reference

## Overview

`mdpop` は tmux popup 上で Markdown/コードファイルをリッチにプレビューする CLI ツールです。
tmux セッション内で動作し、フローティングオーバーレイとしてファイルを表示します。

## Usage

```
mdpop [OPTIONS] [FILE]
mdpop popup [FILE]
```

### グローバルオプション

| オプション | 短縮形 | 説明 |
|---|---|---|
| `--help` | `-h` | ヘルプメッセージを表示して終了 |
| `--version` | `-v` | バージョン情報を表示して終了 |

### 引数

| 引数 | 説明 |
|---|---|
| `FILE` | プレビュー対象のファイルパス (省略可能) |

---

## サブコマンド

### `mdpop popup`

tmux display-popup を使って、現在の tmux ウィンドウにフローティングオーバーレイとして
mdpop プレビューを起動します。

**書式:**

```
mdpop popup [FILE]
```

**引数:**

| 引数 | 説明 |
|---|---|
| `FILE` | プレビュー対象のファイルパス (省略可能) |

**動作:**

1. tmux セッション内で実行されているかを確認します (`$TMUX` 環境変数)
2. tmux のバージョンが 3.2 以上であることを確認します
3. ターミナルサイズの 80% の幅・高さで popup を中央に表示します
4. popup 内で `mdpop [FILE]` が起動し、ファイルをプレビューします
5. `q` または `Esc` キーで popup を閉じると、元の tmux 作業に即座に戻ります

**popup サイズ:**

| 設定 | 値 | 説明 |
|---|---|---|
| 幅 | ターミナル幅の 80% | `tmux display-popup -w 80%` |
| 高さ | ターミナル高さの 80% | `tmux display-popup -h 80%` |
| X 位置 | 中央 | `tmux display-popup -x C` |
| Y 位置 | 中央 | `tmux display-popup -y C` |

---

## エラーケース

### tmux 環境外で実行した場合

```
Error: not in a tmux session. mdpop popup requires tmux.
Run 'mdpop <file>' to preview without popup.
```

tmux セッション外 (通常のターミナル) で `mdpop popup` を実行すると
このエラーが表示されます。通常の `mdpop <file>` コマンドを使用してください。

### tmux 3.2 未満の場合

```
Error: tmux 3.2 or later is required for popup support (found: tmux 3.1).
Please upgrade tmux: https://github.com/tmux/tmux/releases
```

tmux popup 機能は tmux 3.2 で追加されました。古いバージョンを使用している場合は
アップグレードが必要です。

### tmux が見つからない場合

```
Error: tmux not found or not executable.
Please install tmux 3.2 or later.
```

---

## Examples

### 基本的な使い方

```bash
# Markdown ファイルを通常モードでプレビュー
mdpop README.md

# Go ソースコードをプレビュー
mdpop main.go

# tmux popup として Markdown ファイルをプレビュー
mdpop popup README.md

# tmux popup を引数なしで起動 (ファイル選択UIが表示される予定)
mdpop popup
```

### tmux キーバインドからの起動

`.tmux.conf` に以下を追加することで、キーバインドから popup を起動できます:

```tmux
# prefix + m で現在のパス (クリップボード) のファイルを popup プレビュー
bind-key m run-shell "mdpop popup"

# prefix + M でファイルパスを指定して popup プレビュー
bind-key M command-prompt -p "File:" "run-shell 'mdpop popup %1'"
```

TPM (tmux Plugin Manager) を使用している場合は、TPM プラグインとしてインストールすることで
より簡単に設定できます。詳細は下記の「tmux キーバインド設定 (PBI-5)」セクションを参照してください。

### シェルスクリプトとの統合

```bash
# fzf でファイルを選択して popup プレビュー
alias fzf-preview='mdpop popup $(fzf)'

# git で変更されたファイルを popup プレビュー
alias git-preview='git diff --name-only | fzf | xargs mdpop popup'
```

---

## キーバインド (popup 内)

popup 内の mdpop は通常モードと同じキーバインドを使用します:

| キー | 動作 |
|---|---|
| `q` | popup を閉じて元の作業に戻る |
| `Esc` | popup を閉じて元の作業に戻る |
| `Ctrl+C` | popup を強制終了 |
| `j` / 下矢印 | 1行下にスクロール (Sprint 8 以降) |
| `k` / 上矢印 | 1行上にスクロール (Sprint 8 以降) |

---

## 必要な環境

| 要件 | バージョン |
|---|---|
| tmux | 3.2 以上 |
| macOS または Linux | — |

## 関連ドキュメント

- [システムアーキテクチャ](.design/specs/system-wide/S-001-system-architecture.md)
- [要件定義書](.scrum/requirements.md)
- [tmux display-popup ドキュメント](https://man.openbsd.org/tmux.1#display-popup)

---

## インストール

### GitHub Releases からダウンロード（推奨）

[GitHub Releases](https://github.com/hideaki/mdpop/releases) から
お使いの OS/アーキテクチャに合ったバイナリをダウンロードしてください。

#### macOS (Apple Silicon / M1, M2, M3)

```bash
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_darwin_arm64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/
```

#### macOS (Intel)

```bash
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_darwin_amd64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/
```

#### Linux (x86_64 / amd64)

```bash
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_linux_amd64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/
```

#### Linux (ARM64)

```bash
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_linux_arm64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/
```

#### チェックサムの検証

```bash
curl -L https://github.com/hideaki/mdpop/releases/latest/download/checksums.txt -o checksums.txt
sha256sum --check --ignore-missing checksums.txt
```

### go install

Go 環境がある場合は `go install` でインストールできます。

```bash
go install github.com/hideaki/mdpop/cmd/mdpop@latest
```

インストール後は `$GOPATH/bin`（通常 `~/go/bin`）にバイナリが配置されます。
`$PATH` が通っていることを確認してください:

```bash
export PATH="$HOME/go/bin:$PATH"
```

### インストール確認

```bash
mdpop --version
# mdpop v1.0.0 (commit: abc1234, built: 2026-04-08)
```

---

## ビルド（開発者向け）

ソースからビルドする場合:

```bash
git clone https://github.com/hideaki/mdpop.git
cd mdpop

# 依存関係のインストール
go mod download

# ビルド
make build

# テスト実行
make test

# $GOPATH/bin へインストール
make install
```

### Makefile ターゲット一覧

```bash
make help
```

| ターゲット    | 説明                                             |
|-------------|--------------------------------------------------|
| `build`     | ローカル環境向けバイナリをビルド                  |
| `test`      | 全ユニットテストを実行                           |
| `test-cover`| カバレッジレポート付きでテストを実行             |
| `lint`      | `go vet` によるリント                            |
| `fmt`       | `gofmt` によるコードフォーマット                |
| `clean`     | ビルド成果物の削除                               |
| `snapshot`  | GoReleaser を使ったローカルスナップショット確認  |
| `install`   | `$GOPATH/bin` へのインストール                  |
| `release`   | GoReleaser によるリリース（GitHub Actions で実行）|

---

## 対応ファイル形式

| 種別             | 拡張子                              |
|-----------------|-------------------------------------|
| Markdown        | `.md`, `.markdown`                  |
| Go              | `.go`                               |
| Python          | `.py`                               |
| JavaScript      | `.js`, `.mjs`                       |
| TypeScript      | `.ts`, `.tsx`                       |
| Rust            | `.rs`                               |
| Shell           | `.sh`, `.bash`, `.zsh`              |
| YAML            | `.yaml`, `.yml`                     |
| JSON            | `.json`                             |
| TOML            | `.toml`                             |
| その他テキスト  | シンタックスハイライトなしで表示    |

---

## トラブルシューティング

### `mdpop: command not found`

バイナリのパスが `$PATH` に含まれているか確認してください:

```bash
echo $PATH
which mdpop
```

`go install` でインストールした場合は `~/go/bin` をパスに追加してください:

```bash
export PATH="$HOME/go/bin:$PATH"
```

### 文字化けや表示が崩れる

ターミナルが UTF-8 と 256色以上のカラーをサポートしているか確認してください:

```bash
echo $TERM       # xterm-256color など
locale           # LANG=ja_JP.UTF-8 など
```

### バイナリが実行できない (Permission denied)

実行権限を付与してください:

```bash
chmod +x /usr/local/bin/mdpop
```

---

## tmux キーバインド設定 (PBI-5)

`prefix + m` のキーバインドを押すだけで mdpop がtmux popup として起動する仕組みを提供します。
TPM (tmux Plugin Manager) 形式のプラグインと、TPM を使わない直接設定の両方をサポートします。

### 方法 1: TPM プラグインとしてインストール (推奨)

TPM を使用している場合、以下の手順でプラグインとしてインストールできます。

**前提条件:**

- [TPM (tmux Plugin Manager)](https://github.com/tmux-plugins/tpm) がインストール済みであること
- mdpop バイナリが `$PATH` に含まれていること

**インストール手順:**

1. `.tmux.conf` に以下を追加します:

   ```tmux
   set -g @plugin 'user/mdpop'
   set -g @mdpop-key 'm'   # 省略可能。デフォルトは 'm'
   run '~/.tmux/plugins/tpm/tpm'
   ```

2. tmux を再読み込みします:

   ```bash
   tmux source ~/.tmux.conf
   ```

3. TPM でプラグインをインストールします:

   ```
   prefix + I
   ```

インストール後、`prefix + m` で mdpop が tmux popup として起動します。

**プラグインファイル構造:**

```
tmux/
  mdpop.tmux          # TPMプラグインエントリーポイント
  scripts/
    mdpop_popup.sh    # popupを開くスクリプト
```

### 方法 2: TPM を使わない直接設定

TPM を使用していない場合は、`.tmux.conf` に直接設定を追加します:

```tmux
# prefix + m で mdpop を popup として起動
bind-key m run-shell "mdpop popup"
```

設定後、tmux を再読み込みします:

```bash
tmux source ~/.tmux.conf
```

### キーバインドのカスタマイズ

デフォルトのキーバインド `m` は変更できます。

**TPM プラグイン使用時:**

`.tmux.conf` で `@mdpop-key` オプションを設定します:

```tmux
set -g @plugin 'user/mdpop'
set -g @mdpop-key 'p'   # prefix + p に変更
run '~/.tmux/plugins/tpm/tpm'
```

**直接設定時:**

`bind-key` の引数を変更します:

```tmux
bind-key p run-shell "mdpop popup"   # prefix + p に変更
```

### プラグインの動作

TPM プラグインは以下の処理を行います:

1. `@mdpop-key` オプションの値を読み込む（未設定の場合は `m` をデフォルトとして使用）
2. `tmux bind-key <key> run-shell "mdpop popup"` を実行してキーバインドを登録
3. キーバインドが押されると `mdpop popup` が実行され、tmux popup でプレビューが起動

### 動作確認

設定後、以下の手順で動作を確認してください:

1. tmux セッションを開く
2. `prefix + m` を押す
3. mdpop の popup ウィンドウが開く（ファイルパスが指定されていない場合はファイル選択 UI が表示される）
4. `q` または `Esc` で popup を閉じて元の作業に戻る
