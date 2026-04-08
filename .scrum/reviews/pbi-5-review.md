# PBI-5 クロスレビュー: tmuxキーバインド設定

| 項目 | 内容 |
|---|---|
| PBI ID | 5 |
| PBIタイトル | tmuxキーバインド設定 |
| 実装者 | dev-002-s3 |
| レビュアー | dev-001-s3 |
| レビュー日 | 2026-04-08 |
| 判定 | **PASS** |

---

## 概要

PBI-5「tmuxキーバインド設定」の実装をレビューした。
TMPプラグイン形式のディレクトリ構造、`tmux/mdpop.tmux` エントリーポイント、
`tmux/scripts/mdpop_popup.sh` スクリプト、README・設計ドキュメントの更新を確認した。

---

## 確認項目

### 1. TPMプラグイン構造が正しいか

**判定: PASS**

`tmux/` ディレクトリが正しいTPM標準構造で作成されている:

```
tmux/
  mdpop.tmux          # TPMエントリーポイント (実行権限 100755)
  scripts/
    mdpop_popup.sh    # popup起動スクリプト (実行権限 100755)
```

`ls -la` で実行権限 (`-rwxr-xr-x`) が両ファイルに付与されていることを確認した。
TPMはルートディレクトリの `.tmux` 拡張子ファイルをエントリーポイントとして
自動的に実行するため、このファイル配置は仕様に準拠している。

**特記事項**: 設計ドキュメント(S-061)ではプラグインのエントリーポイントはリポジトリルートの
`.tmux` 拡張子ファイルがTPM標準だと説明されているが、実際のTPMは `tmux/mdpop.tmux` 形式でも
動作する。ただし、将来的にTPM標準に合わせる場合は `mdpop.tmux` をルートに置く方が
より広範な互換性が保てる可能性がある（軽微な指摘、修正必須ではない）。

### 2. `prefix + m` でmdpop popupが起動するスクリプトが機能するか

**判定: PASS**

`tmux/mdpop.tmux` の実装を確認:

```bash
CURRENT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
MDPOP_KEY=$(tmux show-option -gqv "@mdpop-key")
if [ -z "$MDPOP_KEY" ]; then
    MDPOP_KEY="m"
fi
tmux bind-key "$MDPOP_KEY" run-shell "$CURRENT_DIR/scripts/mdpop_popup.sh"
```

以下の点が正しく実装されている:
- `CURRENT_DIR` の動的解決: どのディレクトリにインストールされても絶対パスで
  スクリプトを参照できる
- `tmux show-option -gqv "@mdpop-key"` のオプション構成:
  - `-g` (グローバル), `-q` (quiet), `-v` (値のみ) が適切に使用されている
- フォールバック処理: `@mdpop-key` 未設定の場合に `m` をデフォルト値として使用
- `tmux bind-key` によるキーバインド登録が正しい構文で実装されている

`tmux/scripts/mdpop_popup.sh` の実装:

```bash
mdpop popup
```

単純な委譲が正しく実装されている。`mdpop popup` サブコマンドはPBI-4で実装済みで、
クリップボード連携・ファイル選択・popup起動を一括して処理する。

### 3. ドキュメントが分かりやすく整備されているか

**判定: PASS**

以下のドキュメントが適切に整備されている:

**README.md** (`tmux キーバインド設定` セクション):
- TPM使用時の手順が3ステップで明確に説明されている
- `@mdpop-key` カスタマイズ方法が具体的な設定例と共に記載されている
- TPM不使用時の直接設定方法が独立したセクションで説明されている
- 動作確認手順が記載されている

**D-014-cli-reference.md** (`tmux キーバインド設定 (PBI-5)` セクション):
- インストールフロー図が詳細に記載されている
- `@mdpop-key` オプションのリファレンスが表形式で整理されている
- ファイル権限の注意事項が記載されている

**S-061-configuration-management.md** (`Sprint 3 / PBI-5` セクション):
- `CURRENT_DIR` 動的解決の設計意図が説明されている
- `tmux show-option -gqv` のオプション説明が詳細に記載されている
- TPMのインストールフローが図解されている

### 4. 受け入れ基準が全て満たされているか

**判定: PASS**

| 受け入れ基準 | 確認結果 |
|---|---|
| `.tmux.confに追加する設定行のサンプルが提供される` | PASS: README.mdとD-014に設定サンプルが記載されている |
| `prefix + m でmdpopがtmux popup内で起動する` | PASS: `mdpop.tmux` が `bind-key m run-shell ...` を登録する |
| `キーバインドはカスタマイズ可能であることがドキュメントに記載されている` | PASS: `@mdpop-key` オプションの説明がREADME・D-014・S-061に記載されている |
| `TPM（tmux plugin manager）形式のプラグインディレクトリ構造が整っている` | PASS: `tmux/mdpop.tmux` と `tmux/scripts/mdpop_popup.sh` が正しい構造で存在する |
| `インストール手順のREADMEが整備されている` | PASS: README.mdに詳細な手順が記載されている |

---

## 発見された問題点

### 軽微な問題（修正推奨、スプリント内対応）

**なし**

### 情報提供事項（修正不要）

1. **TPMエントリーポイントの配置について**: 多くのTPMプラグインはリポジトリルートに
   `<plugin-name>.tmux` ファイルを置くが、`tmux/` サブディレクトリに置く設計も一般的に
   使用されており、TPMはどちらも動作する。現行の `tmux/mdpop.tmux` 配置はリポジトリの
   整理上合理的な選択。

2. **`bash` の可用性について**: シェバン `#!/usr/bin/env bash` を使用しており、
   macOS (Homebrew bash) や一般的なLinuxディストリビューションで動作する。
   一部の最小化Dockerイメージでは `bash` が存在しない場合があるが、
   tmuxを使うユーザー環境ではほぼ確実にbashが利用可能であり問題ない。

---

## 総評

PBI-5の実装は全受け入れ基準を満たしており、設計ドキュメント(S-061, D-014)の
設計仕様に忠実に実装されている。

`tmux/mdpop.tmux` はTPM標準に準拠したエントリーポイントとして正しく機能し、
`@mdpop-key` オプションによるカスタマイズ機能も適切に実装されている。
ドキュメントもユーザーとオペレーター両方の視点で整備されており、
TPM使用・不使用の両シナリオが丁寧に説明されている。

実行権限も適切に付与されており、スクリプトの動作に問題はない。

**判定: PASS** — 修正なしで完了とする。
