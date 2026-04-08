# mdpop

tmux popup上でMarkdown/コードファイルをリッチにプレビューするCLI/TUIツール。

Claude Codeなどのターミナル上での作業を妨げることなく、フローティングウィンドウでドキュメントやソースコードをサッと確認できます。

## Features

- Markdownファイルのリッチレンダリング（見出し、コードブロック、テーブル、リストなど）
- ソースコードのシンタックスハイライト（Go, Python, JS, TS, Rust, Shell, YAML, JSON他）
- tmux popupとしてフローティングオーバーレイ表示
- クリップボードのファイルパスを自動検出してプレビュー
- fzfライクなインタラクティブファイル選択UI
- vimライクなキーボードスクロール操作

## Requirements

- tmux 3.2+
- macOS または Linux

## Installation

### GitHub Releases からダウンロード（推奨）

[GitHub Releases](https://github.com/hideaki/mdpop/releases) からお使いの OS/アーキテクチャに合ったバイナリをダウンロードしてください。

```bash
# macOS (Apple Silicon)
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_darwin_arm64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/

# macOS (Intel)
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_darwin_amd64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/

# Linux (x86_64)
curl -L https://github.com/hideaki/mdpop/releases/latest/download/mdpop_linux_amd64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/
```

### go install

```bash
go install github.com/hideaki/mdpop/cmd/mdpop@latest
```

## Usage

```bash
# Markdownファイルをプレビュー
mdpop README.md

# ソースコードをプレビュー
mdpop main.go

# tmux popupとしてプレビュー
mdpop popup README.md

# 引数なしで起動（クリップボードのファイルパスを使用、または選択UI表示）
mdpop popup
```

### キーボード操作（プレビュー画面内）

| キー | 動作 |
|---|---|
| `q` / `Esc` | 終了 |
| `j` / 下矢印 | 1行下にスクロール |
| `k` / 上矢印 | 1行上にスクロール |
| `Page Down` / `Ctrl+d` | 半ページ下にスクロール |
| `Page Up` / `Ctrl+u` | 半ページ上にスクロール |
| `g` / `Home` | 先頭に移動 |
| `G` / `End` | 末尾に移動 |
| `y` | ファイル内容をクリップボードにコピー |

## tmuxマウスコピー設定

mdpopプラグイン（`tmux/mdpop.tmux`）は tmux のマウスモードを有効化し、
プレビュー画面でマウスドラッグ選択したテキストを自動的にシステムクリップボードへコピーします。

### 動作

1. mdpop プレビュー画面内でマウスをドラッグしてテキストを選択します
2. マウスボタンを離すと選択範囲が自動的にシステムクリップボードへコピーされます
3. copy-mode が自動解除され、通常操作に戻ります

macOS では `pbcopy`、Linux では `xclip` を使用します。

### 前提条件

- tmux 3.2+
- macOS: `pbcopy`（標準インストール済み）
- Linux: `xclip`（`apt install xclip` 等でインストール）

## tmux キーバインド設定

`prefix + m` を押すだけで mdpop が起動するように設定できます。

### 方法 1: TPM プラグインとしてインストール（推奨）

[TPM (tmux Plugin Manager)](https://github.com/tmux-plugins/tpm) を使用している場合:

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

3. `prefix + I` でプラグインをインストールします。

インストール後、`prefix + m` で mdpop が tmux popup として起動します。

#### キーバインドのカスタマイズ

`@mdpop-key` オプションを変更することでキーを自由にカスタマイズできます:

```tmux
set -g @plugin 'user/mdpop'
set -g @mdpop-key 'p'   # prefix + p に変更
run '~/.tmux/plugins/tpm/tpm'
```

### 方法 2: TPM を使わない直接設定

TPM を使用していない場合は `.tmux.conf` に直接追加します:

```tmux
# prefix + m で mdpop を popup として起動
bind-key m run-shell "mdpop popup"
```

設定後、tmux を再読み込みします:

```bash
tmux source ~/.tmux.conf
```

キーバインドをカスタマイズするには `m` を任意のキーに変更してください:

```tmux
bind-key p run-shell "mdpop popup"   # prefix + p に変更
```

### 動作確認

1. tmux セッションを開く
2. `prefix + m` を押す
3. mdpop の popup ウィンドウが表示される
4. `q` または `Esc` で popup を閉じて元の作業に戻る

## Supported File Types

| 種別 | 拡張子 |
|---|---|
| Markdown | `.md`, `.markdown` |
| Go | `.go` |
| Python | `.py` |
| JavaScript | `.js`, `.mjs` |
| TypeScript | `.ts`, `.tsx` |
| Rust | `.rs` |
| Shell | `.sh`, `.bash`, `.zsh` |
| YAML | `.yaml`, `.yml` |
| JSON | `.json` |
| TOML | `.toml` |
| その他 | シンタックスハイライトなしで表示 |

## Build from Source

```bash
git clone https://github.com/hideaki/mdpop.git
cd mdpop

# 依存関係のインストール
go mod download

# ビルド
make build

# テスト実行
make test
```

## Troubleshooting

### `mdpop: command not found`

バイナリのパスが `$PATH` に含まれているか確認してください:

```bash
which mdpop
# go installの場合
export PATH="$HOME/go/bin:$PATH"
```

### tmux popup が起動しない

tmux のバージョンが 3.2 以上か確認してください:

```bash
tmux -V
```

### 文字化けや表示が崩れる

ターミナルが UTF-8 と 256色以上をサポートしているか確認してください:

```bash
echo $TERM   # xterm-256color など
locale       # LANG=ja_JP.UTF-8 など
```
