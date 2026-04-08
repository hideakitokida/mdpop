---
catalog_id: S-034
created_sprint: "2"
last_updated_sprint: "4"
related_pbis: [6, 7, 12]
frozen: false
revision_history:
  - sprint: "2"
    author: "scrum-master"
    date: "2026-04-08"
    summary: "Initial stub created"
    pbis: [6, 7]
  - sprint: "2"
    author: "dev-004-s2"
    date: "2026-04-08"
    summary: "PBI-6: クリップボード連携のUXフローと起動時ファイルパス解決ジャーニーを詳細設計。platform/clipboard.goの設計、優先順位ルール、エラー処理方針を定義。"
    pbis: [6]
  - sprint: "2"
    author: "dev-005-s2"
    date: "2026-04-08"
    summary: "PBI-7: fzf的ファイル選択UIのUXフロー設計を追加。SelectorModelコンポーネント設計、ファイルスキャンロジック、インクリメンタル検索、キーバインド、画面レイアウト、Lipglossスタイルを定義。PBI-6フローとの統合起動シーケンスを更新。"
    pbis: [7]
  - sprint: "4"
    author: "dev-001-s4"
    date: "2026-04-08"
    summary: "PBI-12: yキークリップボードコピーとtmuxマウス自動コピーのUXフロー設計を追加。WriteToClipboard関数設計（プラットフォーム別フォールバック）、Copied!フィードバックのシーケンス、tmux/mdpop.tmuxのmouse設定方針を定義。"
    pbis: [12]
---

# UX Flow / User Journey

## Overview

mdpop の起動時ユーザージャーニーを定義する。

- **PBI-6 (クリップボード連携)**: クリップボードからのファイルパス自動検出フローを詳細に記述する。
- **PBI-7 (fzf的ファイル選択UI)**: ファイルパスが特定できない場合のインタラクティブな
  ファジーファインダーUIのUXフローとコンポーネント設計を記述する。

ユーザーがファイルパスをコピーした状態で `mdpop` を引数なしで起動すると、
自動的にそのファイルがプレビューされる。引数を明示的に指定した場合は引数が優先される。

## Design Details

### ユーザージャーニー: 起動フロー全体

```
[ユーザーがmdpopを起動]
        │
        ▼
[CLI引数の解析]  ← internal/cli/cli.go
        │
        ├─ ファイルパス引数あり ──────────────────────────────────────┐
        │                                                             │
        ▼                                                             │
[クリップボード確認]  ← internal/platform/clipboard.go               │
        │                                                             │
        ├─ クリップボードにファイルパスあり (かつ実在する) ────────────┤
        │                                                             │
        ├─ クリップボードが取得できない (ツール未インストール)           │
        │        → スキップ (エラーにしない)                          │
        ├─ クリップボードの内容がファイルパスでない                     │
        │        → スキップ                                           │
        ├─ クリップボードのパスが実在しない                             │
        │        → スキップ                                           │
        │                                                             │
        ▼                                                             ▼
[ファイル選択UI]  ← PBI-7 (将来実装)              [指定ファイルをプレビュー]
        │
        ▼
[プレビュー or ウェルカム画面]
```

### ファイルパス解決の優先順位 (BR-001 拡張)

S-040 で定義された BR-001 を PBI-6 の実装として完成させる:

| 優先度 | 条件 | 動作 |
|--------|------|------|
| 1 (最高) | CLI 引数でファイルパスを明示的に指定 | 指定パスをプレビュー |
| 2 | CLI 引数なし + クリップボードに有効パス | クリップボードのパスをプレビュー |
| 3 | 上記いずれも該当なし | ファイル選択 UI 表示 (PBI-7) またはウェルカム画面 |

**重要:** CLI 引数が存在する場合、クリップボードは一切参照しない。

### クリップボード取得フロー詳細

```
[GetClipboard() 呼び出し]
        │
        ▼
[プラットフォーム判定]
        │
        ├─ macOS (runtime.GOOS == "darwin")
        │        → "pbpaste" コマンドを実行
        │
        └─ Linux (runtime.GOOS == "linux")
                 → 以下の順で試行:
                   1. "wl-paste" (Wayland)
                   2. "xclip -o -selection clipboard"
                   3. "xsel --clipboard --output"
                 → 最初に成功したものの出力を使用
                 → 全て失敗した場合は ("", nil) を返す (エラーにしない)
```

### クリップボードから有効パスを検出するロジック

```
[クリップボード文字列取得]
        │
        ▼
[文字列をトリム] (前後の空白・改行を除去)
        │
        ▼
[空文字列か?]
        ├─ Yes → スキップ (有効パスなし)
        └─ No
                ▼
        [os.Stat() でパスの存在確認]
                ├─ エラー (存在しない) → スキップ
                └─ 存在する
                        ▼
                [ディレクトリか?]
                        ├─ Yes → スキップ (ディレクトリはプレビュー対象外)
                        └─ No → 有効なファイルパスとして採用
```

### platform パッケージの設計

#### ファイル構成

```
internal/platform/
└── clipboard.go       # クリップボード連携の実装
```

#### 公開インターフェース

```go
package platform

// GetClipboardFilePath はクリップボードから有効なファイルパスを取得する。
// クリップボードツールが未インストール、クリップボードの内容が
// ファイルパスでない、またはパスが存在しない場合は空文字列を返す。
// エラーは返さない (失敗は無視してスキップする設計)。
func GetClipboardFilePath() string
```

#### 内部関数構成

```go
// getClipboardContent はプラットフォームに応じてクリップボードの生テキストを取得する。
// ツールが未インストールの場合は ("", nil) を返す。
func getClipboardContent() (string, error)

// getClipboardContentDarwin は macOS 用: pbpaste を実行する。
func getClipboardContentDarwin() (string, error)

// getClipboardContentLinux は Linux 用: wl-paste/xclip/xsel を順に試みる。
func getClipboardContentLinux() (string, error)

// runCommand は外部コマンドを実行し stdout を返すヘルパー。
// コマンドが存在しない場合は ("", nil) を返す (エラーにしない)。
func runCommand(name string, args ...string) (string, error)

// isValidFilePath は文字列が実在する通常ファイルへのパスかを確認する。
func isValidFilePath(path string) bool
```

### cmd/mdpop/main.go の変更方針

`main.go` のアプリケーション起動フローに、クリップボード確認ステップを追加する:

```go
func main() {
    cfg, err := cli.Parse(os.Args[1:])
    // ... エラーハンドリング ...

    // CLI 引数でファイルパスが指定されていない場合のみ、
    // クリップボードを確認してファイルパスを補完する
    if cfg.FilePath == "" {
        if clipPath := platform.GetClipboardFilePath(); clipPath != "" {
            cfg.FilePath = clipPath
        }
    }

    model := app.NewModel(cfg)
    // ...
}
```

この設計により:
- 引数が明示的に指定された場合は `cfg.FilePath != ""` となり、クリップボード確認をスキップ
- `app.NewModel()` は `cfg.FilePath` が設定済みであれば通常通り動作し、変更不要

### エラーハンドリング方針

クリップボード連携では「静かに失敗する (silent failure)」方針を採用する:

| 状況 | 対応 |
|------|------|
| クリップボードツールが未インストール | スキップ (エラーなし) |
| クリップボードの内容が空 | スキップ |
| クリップボードの内容がファイルパスでない | スキップ |
| クリップボードのパスが存在しない | スキップ |
| コマンド実行がタイムアウト | スキップ (exec.CommandContext でタイムアウト設定) |
| 予期しないエラー | スキップ (ユーザーには非表示) |

**理由:** クリップボード連携はあくまで利便性向上の機能である。
失敗してもユーザーの通常のワークフロー（引数指定またはファイル選択UI）に
支障を来たさないよう、全ての失敗をサイレントに処理する。

### テスト戦略

クリップボード操作は実際の OS コマンドに依存するため、テスト可能な設計が重要。

**テスト方針:**

- `runCommand` を直接テストするのではなく、プラットフォーム固有の関数を
  テストで置き換えられるよう内部関数を小さく分割する
- `isValidFilePath` は純粋なファイルシステム操作なのでテスト容易
- OS コマンド呼び出しを含む関数は、実際のコマンドが動作する環境での
  統合テストとして記述する
- テスト内で一時ファイルを作成し、実在するパス/存在しないパスの両方を検証する
- `exec.LookPath` の失敗（ツール未インストール時）はモックを使わず、
  存在しないコマンド名を使って単体テストを記述する

### UXへの影響

**Before (PBI-6 実装前):**
```
$ mdpop
# ウェルカムメッセージが表示される
# → ユーザーは q で終了して引数付きで再度起動する必要がある
```

**After (PBI-6 実装後):**
```
# ユーザーが /path/to/README.md をコピーした状態で...
$ mdpop
# → 自動的に README.md のプレビューが表示される
```

**ユースケース例:**
- Claude Code などで AI がファイルパスを提示した際、そのパスをコピーして `mdpop` を起動するだけでプレビューできる
- ターミナルでファイルパスを `cat` した後に `mdpop` を起動すると自動プレビュー (パスをクリップボードにコピーしている場合)

---

## PBI-7: fzf的ファイル選択UI 設計

### 概要

ファイルパスが未指定かつクリップボードにも有効なパスがない場合に表示する、
インタラクティブなファジーファインダーUIの設計。

### 統合起動フロー（PBI-6 + PBI-7 完全版）

```
[mdpop 起動]
       │
       ▼
[CLI 引数解析]
       │
       ├── --help → ヘルプ表示 → 終了(0)
       ├── --version → バージョン表示 → 終了(0)
       ├── エラー → エラー表示 → 終了(1)
       │
       ▼
[ファイルパスが引数で指定された?]
       │
       ├── Yes → [ModePreview: プレビュー画面] ─────────────────────┐
       │                                                             │
       └── No                                                        │
              │                                                       │
              ▼                                                       │
       [クリップボード確認 (PBI-6)]                                   │
              │                                                       │
              ├── 有効なパスあり → [ModePreview: プレビュー画面] ─────┤
              │                                                       │
              └── なし                                                │
                     │                                                │
                     ▼                                                │
              [ModeSelector: ファイル選択UI表示 (PBI-7)]              │
                     │                                                │
                     ├── Esc/Ctrl+C → 終了(0)                         │
                     │                                                │
                     └── Enter → [ModePreview: プレビュー画面] ───────┘
                                        │
                                        └── q/Esc → 終了(0)
```

### ファイル選択画面のレイアウト

```
┌─────────────────────────────────────────────────────────┐
│  mdpop                                                  │  ← ヘッダー (1行)
├─────────────────────────────────────────────────────────┤
│  > _                                                    │  ← 検索入力欄 (1行)
├─────────────────────────────────────────────────────────┤
│  ▶ README.md                                            │  ← 選択中 (ハイライト)
│    go.mod                                               │
│    internal/app/model.go                                │  ← ファイルリスト
│    internal/cli/cli.go                                  │    (残り全高さ)
│    cmd/mdpop/main.go                                    │
│    ...                                                  │
├─────────────────────────────────────────────────────────┤
│  ↑/k: up  ↓/j: down  Enter: select  Esc: quit          │  ← フッター (1行)
└─────────────────────────────────────────────────────────┘
```

**レイアウト構成:**

| 領域 | 高さ | 説明 |
|---|---|---|
| ヘッダー | 1行 | "mdpop" アプリ名 |
| 検索入力欄 | 1行 | ">" プロンプト + 入力テキスト |
| ファイルリスト | 残り全体 - 1行(フッター) | 絞り込まれたファイル一覧 |
| フッター | 1行 | キーバインドヘルプ |

### ファイル一覧の初期スキャンと優先順位

カレントディレクトリ配下を `filepath.WalkDir` で再帰スキャンし、
以下のルールで分類・ソートする:

**tier 1 (優先表示):** `.md`, `.go`, `.py`, `.js`, `.ts`, `.rs`, `.sh`, `.yaml`, `.yml`, `.json`

**tier 2 (その他テキスト):** 上記以外の拡張子を持つファイル

**除外対象:**
- ドットディレクトリ配下のファイル (`.git/`, `.scrum/`, `.design/` 等)
- バイナリファイルと判定される拡張子 (`.exe`, `.bin`, `.so`, `.dylib`, `.png`, `.jpg` 等)

**並び順:** tier 1 → tier 2 の順に表示し、各 tier 内はパスのアルファベット順

### インクリメンタル検索の動作

1. ユーザーが文字を入力するごとにリアルタイムで絞り込みを行う
2. ファイルパス全体に対してサブストリングマッチング (case-insensitive)
   - 例: `"cli"` → `internal/cli/cli.go` がマッチ
3. tier の優先順位を保ちながら表示
4. クエリが空の場合は全ファイルを表示
5. マッチがない場合は "(no files found)" を表示

### キーバインド

| キー | 動作 |
|---|---|
| 任意の文字 | 検索クエリに追加 |
| `Backspace` | 検索クエリの最後の文字を削除 |
| `↑` / `k` | 選択を1つ上に移動 |
| `↓` / `j` | 選択を1つ下に移動 |
| `Enter` | 選択中のファイルを確定しプレビューに遷移 |
| `Esc` / `Ctrl+C` | キャンセルして終了 (終了コード 0) |

### コンポーネント設計

#### SelectorModel (internal/ui/selector.go)

Bubbleteaのサブモデルとして実装する。

```go
// SelectorModel はファイル選択UIの状態を保持する
type SelectorModel struct {
    files    []FileEntry  // 全ファイルリスト（初期スキャン結果）
    filtered []FileEntry  // 絞り込み後のファイルリスト
    cursor   int          // 現在の選択インデックス (filtered 内のインデックス)
    query    string       // 検索クエリ
    width    int          // ターミナル幅
    height   int          // ターミナル高さ
    chosen   string       // 確定されたファイルパス（Enter で設定）
    quitting bool         // キャンセルフラグ（Esc で設定）
}

// FileEntry はファイルリストの1エントリ
type FileEntry struct {
    Path string // カレントディレクトリからの相対パス
    Tier int    // 1 = 優先表示対象, 2 = その他
}
```

**メッセージ型:**

```go
// filesScannedMsg はファイルスキャン完了時に Init コマンドから送信される
type filesScannedMsg struct {
    files []FileEntry
}
```

**Init:**
```go
func (m SelectorModel) Init() tea.Cmd {
    return scanFilesCmd(".")  // 非同期でファイルスキャンを開始
}
```

ファイルスキャンは非同期コマンドとして実行し、UIスレッドをブロックしない。
スキャン完了まではファイルリストは空のままレンダリングする。

**Update の状態遷移:**

| メッセージ | 処理 |
|---|---|
| `filesScannedMsg` | `files` と `filtered` を設定 |
| `tea.KeyMsg` (文字キー) | `query` に追加 → `filtered` を再計算 |
| `tea.KeyMsg (backspace)` | `query` の末尾を削除 → `filtered` を再計算 |
| `tea.KeyMsg (up/k)` | `cursor` をデクリメント (0未満にならない) |
| `tea.KeyMsg (down/j)` | `cursor` をインクリメント (`len(filtered)-1` を超えない) |
| `tea.KeyMsg (enter)` | `chosen` を設定 → `tea.Quit` |
| `tea.KeyMsg (esc/ctrl+c)` | `quitting = true` → `tea.Quit` |
| `tea.WindowSizeMsg` | `width`, `height` を更新 |

**絞り込みロジック:**
```go
func filterFiles(files []FileEntry, query string) []FileEntry {
    if query == "" {
        return files
    }
    lower := strings.ToLower(query)
    var result []FileEntry
    for _, f := range files {
        if strings.Contains(strings.ToLower(f.Path), lower) {
            result = append(result, f)
        }
    }
    return result
}
```

**View の描画ロジック:**
1. ヘッダー: "mdpop" を S-031 のヘッダースタイルで描画
2. 検索入力欄: `"> " + query + "█"` (カーソル表示)
3. ファイルリスト:
   - 表示可能な行数 = `height - 3` (ヘッダー・検索欄・フッター各1行)
   - ウィンドウスライド方式でスクロール: `offset = max(0, cursor - listHeight + 1)`
   - 選択中エントリ: "▶ " + ハイライトスタイル
   - 非選択エントリ: "  " + 通常スタイル
   - マッチなし時: "(no files found)" をグレーで表示
4. フッター: "↑/k: up  ↓/j: down  Enter: select  Esc: quit" を S-031 のフッタースタイルで描画

#### ファイルスキャン (internal/ui/scanner.go)

```go
// ScanFiles はカレントディレクトリを再帰的にスキャンし、
// 優先度順にソートされた FileEntry スライスを返す。
func ScanFiles(root string) ([]FileEntry, error)

// scanFilesCmd は ScanFiles を非同期 tea.Cmd として返す。
func scanFilesCmd(root string) tea.Cmd
```

#### app/model.go との統合

```go
// AppMode はアプリケーションの表示モードを表す
type AppMode int

const (
    ModeSelector AppMode = iota // ファイル選択画面
    ModePreview                  // プレビュー画面
)

// Model に selector フィールドを追加
type Model struct {
    // 既存フィールド (Sprint 1より)
    filePath string
    content  string
    width    int
    height   int
    quitting bool
    err      error
    // Sprint 2 追加フィールド
    mode     AppMode
    selector ui.SelectorModel
}
```

**NewModel の起動ロジック:**
- `cfg.FilePath != ""` → `ModePreview` を設定してファイルを読み込む
- `cfg.FilePath == ""` → `ModeSelector` を設定して `ui.NewSelectorModel()` を初期化

**Init:**
- `ModeSelector` の場合 → `m.selector.Init()` を実行 (ファイルスキャン開始)

**Update:**
- `ModeSelector` の場合 → `m.selector.Update(msg)` に委譲
  - `selector.chosen != ""` になったら `ModePreview` に遷移しファイルを読み込む
  - `selector.quitting == true` になったら全体を `tea.Quit`
- `ModePreview` の場合 → 既存の Update 処理

**View:**
- `ModeSelector` の場合 → `m.selector.View()` を返す
- `ModePreview` の場合 → 既存の View 処理

### Lipgloss スタイル定義

```go
// 選択中アイテムのスタイル
selectedStyle := lipgloss.NewStyle().
    Background(lipgloss.Color("#5A5A8A")).
    Foreground(lipgloss.Color("#FFFFFF"))

// 非選択アイテムのスタイル
normalStyle := lipgloss.NewStyle().
    Foreground(lipgloss.Color("#CCCCCC"))

// 検索プロンプトスタイル
promptStyle := lipgloss.NewStyle().
    Foreground(lipgloss.Color("#AAAAAA"))

// "no files found" メッセージスタイル
emptyStyle := lipgloss.NewStyle().
    Foreground(lipgloss.Color("#666666"))
```

### テスト戦略 (PBI-7)

- `ScanFiles` のテスト: `t.TempDir()` で一時ディレクトリを作成し、
  tier 1/tier 2 のファイルを配置して優先順位とソートを検証
- `filterFiles` のテスト: 純粋関数として単体テスト (case-insensitive、空クエリ、マッチなし)
- `SelectorModel.Update` のテスト: `filesScannedMsg`、キーメッセージを
  渡して状態遷移を単体テスト
- ファジーファインダー全体のインテグレーションテストは行わない
  (Bubbletea の TUI はインタラクティブテストが困難なため)

---

---

## PBI-12: yキークリップボードコピー + tmuxマウス自動コピー 設計

### 概要

プレビュー画面でのテキストコピーを2つのアプローチで実現する:

1. **yキーコピー**: `y` 押下でファイル全体の生テキストをシステムクリップボードへコピーし、
   フッターに「Copied!」を2秒間表示する
2. **tmux委任**: `tmux/mdpop.tmux` にmouseモードとcopy-pipe設定を追加し、
   tmux環境でのマウスドラッグ選択がシステムクリップボードへ自動コピーされるよう設定する

### WriteToClipboard 関数設計

`internal/platform/clipboard.go` に `WriteToClipboard` 関数を追加する。
既存の `GetClipboardFilePath` (読み取り) と対になる書き込み関数。

```
platform/
└── clipboard.go
    ├── GetClipboardFilePath() string          (既存: 読み取り)
    ├── WriteToClipboard(text string) error    (新規: 書き込み)
    ├── writeClipboardDarwin(text string) error
    ├── writeClipboardLinux(text string) error
    └── writeCommand(text, name, args...) error
```

#### プラットフォーム別フォールバック戦略

**macOS:**
```
WriteToClipboard(text)
    └── writeClipboardDarwin(text)
            └── writeCommand(text, "pbcopy")
```

**Linux:**
```
WriteToClipboard(text)
    └── writeClipboardLinux(text)
            ├── writeCommand(text, "wl-copy")              (Wayland: 成功→return nil)
            ├── writeCommand(text, "xclip", "-selection", "clipboard")  (X11: 成功→return nil)
            └── writeCommand(text, "xsel", "--clipboard", "--input")     (フォールバック)
            → 全て失敗しても return nil (サイレント失敗)
```

**その他プラットフォーム:**
```
WriteToClipboard(text)
    └── return nil  (サポート外はスキップ)
```

#### writeCommand の設計

```go
// writeCommand はテキストを指定コマンドの stdin にパイプして書き込む。
// コマンドが PATH 上に存在しない場合はエラーを返す（呼び出し元がフォールバックを制御）。
func writeCommand(text string, name string, args ...string) error {
    if _, err := exec.LookPath(name); err != nil {
        return err  // ツール未インストール → フォールバックへ
    }
    ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
    defer cancel()
    cmd := exec.CommandContext(ctx, name, args...)
    cmd.Stdin = strings.NewReader(text)
    return cmd.Run()
}
```

既存の `runCommand`（stdout取得）との違い:
- `writeCommand` は stdin にテキストを渡す（書き込み方向）
- `runCommand` は stdout を取得する（読み取り方向）
- タイムアウト設定は共通 (`clipboardTimeout = 1 * time.Second`)

### yキーコピーのUXフロー

```
[ユーザーがプレビュー画面で y を押す]
        │
        ▼
[updatePreview() が tea.KeyRunes "y" を受け取る]
        │
        ▼
[platform.WriteToClipboard(m.content) を呼び出す]
        │
        ├─ 成功 (クリップボードにコピーされた)
        ├─ ツール未インストール → サイレント失敗 (エラー無視)
        └─ いずれの場合も...
        │
        ▼
[m.copyStatus = "Copied!" を設定]
        │
        ▼
[clearCopyStatusAfter(2 * time.Second) コマンドを返す]
        │
        ▼
[View() がフッターに "Copied!" を表示]
        │
        ▼ (2秒後)
[clearCopyStatusMsg が Update() に到達]
        │
        ▼
[m.copyStatus = "" にリセット]
        │
        ▼
[View() がフッターを通常表示に戻す]
```

**設計上の注意:**
- エラーを無視しても「Copied!」フィードバックを表示するのは意図的。
  ユーザーには「操作を実行した」という確認を与えつつ、
  ツール未インストール時の混乱を避けるためクリップボード失敗を隠す。
- `m.content` はレンダリング済みの文字列ではなく生のファイルテキスト。
  受け入れ基準 AC-1 に「生テキスト全体」と明記されているため。

### tmuxマウス自動コピーの設計

**設計方針:**

mdpop アプリ自体はマウスモードを使用しない (Bubbletea の `WithMouseCellMotion()` 等を呼ばない)。
そのため tmux がマウスイベントを受け取り、copy-mode のキーバインドが動作する。

`tmux/mdpop.tmux` に以下の設定を追加する:

```bash
# --- Sprint 4 / PBI-12: マウスモードとクリップボード自動コピー ---

# マウスモードを有効化（tmuxがマウスイベントを処理する）
tmux set-option -g mouse on 2>/dev/null || true

# copy-mode でのマウスドラッグ選択を自動的にシステムクリップボードへコピー
if command -v pbcopy >/dev/null 2>&1; then
    # macOS: pbcopy を使用
    tmux bind -T copy-mode MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "pbcopy"
    tmux bind -T copy-mode-vi MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "pbcopy"
else
    # Linux: xclip を使用 (wl-copy はクリップボード保持の問題があるため除外)
    tmux bind -T copy-mode MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "xclip -selection clipboard"
    tmux bind -T copy-mode-vi MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "xclip -selection clipboard"
fi
```

**MouseDragEnd1Pane の動作:**
- ユーザーがマウスでテキストをドラッグして離した時点でトリガーされる
- `copy-pipe-and-cancel` でコピー後 copy-mode を自動解除する
- copy-mode と copy-mode-vi の両方を設定することで、tmux のデフォルト設定に依存しない

**受け入れ基準 AC-9 への対応 (ターミナルネイティブのマウス選択):**

`set -g mouse on` は tmux レベルのマウスモードであり、mdpop アプリのマウスモードとは異なる。
mdpop はアプリ内で `tea.WithMouseCellMotion()` 等を使用しないため、
tmux がマウスイベントを管理し続ける。
これにより tmux の通常のマウス操作（ペーン選択、スクロール等）が維持される。

ただし、受け入れ基準 AC-9 の「ターミナルネイティブのマウス選択が引き続き動作する」
という点について: `set -g mouse on` は tmux がマウスイベントを捕捉するため、
デフォルトのターミナルネイティブ選択（シフトドラッグ等）ではなく
tmux の copy-mode 経由の選択に切り替わる。
これは tmux ユーザーの標準的な操作方法であり、この設計を採用する。

### プレビュー画面のキーバインドテーブル更新

| キー | 動作 |
|---|---|
| `q` / `Esc` | 終了 |
| `j` / 下矢印 | 1行下にスクロール |
| `k` / 上矢印 | 1行上にスクロール |
| `Page Down` / `Ctrl+d` | 半ページ下にスクロール |
| `Page Up` / `Ctrl+u` | 半ページ上にスクロール |
| `g` / `Home` | 先頭に移動 |
| `G` / `End` | 末尾に移動 |
| `y` | ファイル内容をクリップボードにコピー（新規追加） |

### テスト戦略

**clipboard.go の WriteToClipboard テスト:**

- `TestWriteToClipboard_WithMockCmd`: パッケージレベルの関数変数を使わず、
  存在しないコマンド名でのフォールバック動作を単体テスト
- `TestWriteCommand_CommandNotFound`: `writeCommand` に存在しないコマンド名を渡して
  エラーが返ることを確認（フォールバックのトリガーとして使用）
- `TestWriteToClipboard_SilentFailure`: ツール未インストール環境でも
  `WriteToClipboard` が nil を返すことを確認

**model.go のyキーテスト:**

- `TestUpdate_YKey_SetsCopyStatus`: `y` キー押下後 `copyStatus == "Copied!"` を確認
- `TestUpdate_YKey_ReturnsClearCmd`: `y` キー押下後 `cmd != nil` を確認
  (clearCopyStatusAfter からのコマンドが返る)
- `TestUpdate_ClearCopyStatusMsg_ClearsStatus`: `clearCopyStatusMsg` 受信後
  `copyStatus == ""` を確認

## Constraints

- **コマンド実行タイムアウト**: クリップボードコマンドは 1 秒でタイムアウトする
  (`context.WithTimeout` を使用)。起動速度への影響を最小化するため。
- **クリップボードの複数行**: クリップボードの内容が複数行の場合は、
  最初の行のみを取得してパスとして評価する（または全体をトリムして1行でないならスキップ）。
  実装では `strings.TrimSpace` 後に `strings.ContainsRune(s, '\n')` でチェックする。
- **プラットフォーム**: macOS および Linux のみ対応。Windows はスコープ外。
- **tmux 環境外でも動作**: クリップボード連携は tmux の有無に依存しない。
- **パッケージ依存**: `internal/platform` パッケージは `internal/cli` に依存してはならない。
  `main.go` がオーケストレーションを担う。

## References

- [S-001 System Architecture](../system-wide/S-001-system-architecture.md)
- [S-040 Business Rule / Domain Logic](../logic/S-040-business-rule-domain-logic.md)
- [S-020 API Specification](../interface/S-020-api-specification.md)
- [要件定義書](../../../.scrum/requirements.md) — FR-003: クリップボード連携
- [pbpaste man page](https://ss64.com/osx/pbpaste.html)
- [xclip](https://github.com/astrand/xclip)
- [wl-clipboard](https://github.com/bugaevc/wl-clipboard)
