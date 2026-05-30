# mdpop

tmux popup上でMarkdown/コードファイルをリッチにプレビューするCLI/TUIツール。

Claude Codeなどのターミナル上での作業を妨げることなく、フローティングウィンドウでドキュメントやソースコードをサッと確認できます。

## Features

- Markdownファイルのリッチレンダリング（見出し、コードブロック、テーブル、リストなど）
- ソースコードのシンタックスハイライト（Go, Python, JS, TS, Rust, Shell, YAML, JSON他）
- Git diff 横並び表示（変更のあるファイルを `d` キーで切り替え）
- tmux popupとしてフローティングオーバーレイ表示（角丸ボーダー＋ファイル名タイトル）
- クリップボードのファイルパスを自動検出してプレビュー
- fzfライクなインタラクティブファイル選択UI
- vimライクなキーボードスクロール操作
- SSH環境でのネイティブテキスト選択に対応（単語選択、範囲選択がそのまま動作）

## Requirements

- tmux 3.2+
- macOS または Linux

## Installation

### GitHub Releases からダウンロード（推奨）

[GitHub Releases](https://github.com/hideakitokida/mdpop/releases) からお使いの OS/アーキテクチャに合ったバイナリをダウンロードしてください。

```bash
# macOS (Apple Silicon)
curl -L https://github.com/hideakitokida/mdpop/releases/latest/download/mdpop_darwin_arm64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/

# macOS (Intel)
curl -L https://github.com/hideakitokida/mdpop/releases/latest/download/mdpop_darwin_amd64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/

# Linux (x86_64)
curl -L https://github.com/hideakitokida/mdpop/releases/latest/download/mdpop_linux_amd64.tar.gz | tar xz
sudo mv mdpop /usr/local/bin/
```

### go install

```bash
go install github.com/hideakitokida/mdpop/cmd/mdpop@latest
```

## Usage

```bash
# Markdownファイルをプレビュー
mdpop README.md

# ソースコードをプレビュー
mdpop main.go

# tmux popupとしてプレビュー（ボーダーにファイル名タイトル表示）
mdpop popup README.md

# 引数なしで起動 → ファイル選択UI → 選択後にタイトル付きポップアップで表示
mdpop popup
```

### キーボード操作（プレビュー画面）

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
| `d` | Git diff 横並び表示に切り替え（変更がある場合） |

### キーボード操作（Git diff 画面）

| キー | 動作 |
|---|---|
| `d` / `q` / `Esc` | プレビューに戻る |
| `j` / `k` / 矢印 | スクロール |
| `y` | ファイル内容をクリップボードにコピー |

### キーボード操作（ファイル選択画面）

| キー | 動作 |
|---|---|
| `j` / 下矢印 | カーソルを下に移動 |
| `k` / 上矢印 | カーソルを上に移動 |
| `Enter` | ファイルを開く / ディレクトリに入る |
| `Backspace` | 検索文字を削除 / 親ディレクトリに戻る |
| `Tab` | ブラウズモード / フラットモード切り替え |
| `Esc` / `Ctrl+C` | 終了 |
| その他の文字 | ファイル名で絞り込み検索 |

## テキスト選択とコピー

mdpop はマウスイベントをアプリケーション側で奪わないため、ターミナルのネイティブ選択がそのまま動作します。
SSH経由の利用でも、単語のダブルクリック選択やドラッグ範囲選択が正常に機能します。

### マウスによる選択

tmux の `mouse on` 設定が有効な場合（mdpop プラグインが自動設定）:

1. プレビュー画面内でマウスをドラッグしてテキストを選択します
2. tmux の copy-mode で選択範囲がハイライト表示されます
3. マウスボタンを離すとシステムクリップボードへ自動コピーされます

### `y` キーによるコピー

`y` キーを押すとファイル全体の内容がクリップボードにコピーされます。
OSC 52 エスケープシーケンスに対応しているため、SSH経由でもローカルのクリップボードにコピーできます。

### クリップボードツール

- macOS: `pbcopy`（標準インストール済み）
- Linux (Wayland): `wl-copy`
- Linux (X11): `xclip` または `xsel`
- SSH経由: OSC 52（ターミナルが対応している場合）

## tmux キーバインド設定

`prefix + m` を押すだけで mdpop が起動するように設定できます。

### 方法 1: TPM プラグインとしてインストール（推奨）

[TPM (tmux Plugin Manager)](https://github.com/tmux-plugins/tpm) を使用している場合:

1. `.tmux.conf` に以下を追加します:

   ```tmux
   set -g @plugin 'hideakitokida/mdpop'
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
set -g @plugin 'hideakitokida/mdpop'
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
3. ファイル選択UIが表示される
4. ファイルを選択すると、タイトル付きポップアップでプレビューが表示される
5. `q` または `Esc` で popup を閉じて元の作業に戻る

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
git clone https://github.com/hideakitokida/mdpop.git
cd mdpop

# 依存関係のダウンロード
go mod download

# 方法A: カレントディレクトリにビルド（すぐ試したい場合）
make build
./mdpop README.md

# 方法B: コマンドとしてインストール（$GOPATH/bin に配置）
make install
# ※ $PATH に ~/go/bin が含まれていない場合は追加が必要:
#   export PATH="$HOME/go/bin:$PATH"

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
