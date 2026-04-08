---
pbi_id: 11
reviewer_id: dev-004-s3
implementer_id: dev-001-s3
review_date: 2026-04-08
verdict: pass
---

# Cross-Review: PBI-11 「不具合: ESCキーでプレビューが終了しない」

## サマリー

PBI-11「不具合: ESCキーでプレビューが終了しない」のレビューを実施した。
設計ドキュメント（S-031-ui-component-design.md）に従った正しい実装が確認され、
全ての受け入れ基準を満たしている。**Pass（合格）**と判定する。

---

## レビュー対象

- 実装者: dev-001-s3
- 対象ファイル:
  - `/mnt/shared/Develoment/sc-test/internal/app/model.go`
  - `/mnt/shared/Develoment/sc-test/internal/app/model_test.go`
  - `/mnt/shared/Develoment/sc-test/.design/specs/ui/S-031-ui-component-design.md`

---

## 確認項目と結果

### 1. ModePreview で ESCキーが viewport.Update() より前に処理されるか

**結果: 合格**

`updatePreview()` メソッドの `tea.KeyMsg` ハンドラで、`msg.Type` フィールドを直接比較する
方式（`case tea.KeyEsc:`）が採用されている。この処理は `if m.ready { m.viewport.Update(msg) }`
の呼び出しより前に置かれており、viewport がキーを消費する前にアプリが終了できる。

```go
case tea.KeyMsg:
    switch msg.Type {
    case tea.KeyEsc:
        m.quitting = true
        return m, tea.Quit  // viewport.Update() を呼ばずに即リターン
    case tea.KeyCtrlC:
        m.quitting = true
        return m, tea.Quit
    case tea.KeyRunes:
        if string(msg.Runes) == "q" {
            m.quitting = true
            return m, tea.Quit
        }
    }
// ここに到達した場合のみ viewport.Update() が呼ばれる
if m.ready {
    m.viewport, cmd = m.viewport.Update(msg)
    ...
}
```

設計ドキュメント（S-031）の「修正後（正しい実装）」と完全に一致している。

### 2. ModePreview と ModeSelector の両方で ESCが処理されるか

**結果: 合格**

- **ModePreview**: `updatePreview()` で `case tea.KeyEsc:` として処理され、
  `m.quitting = true; return m, tea.Quit` が実行される。
- **ModeSelector**: `updateSelector()` が `m.selector.Update(msg)` に委譲しており、
  `internal/ui/selector.go` の `Update()` が `tea.KeyEscape, tea.KeyCtrlC` を
  `msg.Type` で直接判定して `m.Quitting = true` を設定している（行60）。
  その後 `updateSelector()` が `m.selector.Quitting` を確認して `tea.Quit` を返している。

設計ドキュメントに記載の「SelectorModel の ESCハンドリングは修正不要」の方針と一致している。

### 3. qキー・Ctrl+Cの既存動作が維持されているか

**結果: 合格**

- `q` キー: `case tea.KeyRunes:` で `string(msg.Runes) == "q"` として処理され、
  `m.quitting = true; return m, tea.Quit` が実行される。
- `Ctrl+C`: `case tea.KeyCtrlC:` として処理され、`m.quitting = true; return m, tea.Quit` が実行される。

既存のテスト `TestUpdate_QuitOnQ` と `TestUpdate_QuitOnCtrlC` が通過していることで確認済み。

### 4. テストが存在し通過するか

**結果: 合格**

設計ドキュメントで要求されたテストが全て実装されている:

| テスト名 | 結果 |
|---|---|
| `TestUpdate_QuitOnEsc` | PASS |
| `TestUpdate_QuitOnEsc_ViewportReady` | PASS |
| `TestUpdate_QuitOnQ` | PASS |
| `TestUpdate_QuitOnCtrlC` | PASS |

特に `TestUpdate_QuitOnEsc_ViewportReady` は「viewport が `ready=true` の状態でも
ESC が viewport.Update() より前に捕捉される」ことを検証しており、
PBI-11 の核心的な不具合修正が正しく機能していることを証明している。

`go test ./internal/app/... -run TestUpdate_QuitOnEsc` の実行結果:
```
=== RUN   TestUpdate_QuitOnEsc
--- PASS: TestUpdate_QuitOnEsc (0.00s)
=== RUN   TestUpdate_QuitOnEsc_ViewportReady
--- PASS: TestUpdate_QuitOnEsc_ViewportReady (0.00s)
```

全テスト (`go test ./...`) も通過済み。

### 5. フッターのキーヒント更新

**結果: 合格**

`View()` メソッドのフッター文字列が `"q/esc: quit  ↑↓: scroll  PgUp/PgDn: page  g/G: top/end"` に
更新されており、ESC キーの存在がユーザーに明示されている。

`TestView_ContainsFooter` テストで `"esc"` が含まれることを検証済み。

### 6. 受け入れ基準の全確認

| 受け入れ基準 | 状態 |
|---|---|
| プレビュー画面（ModePreview）でESCキーを押すとアプリが終了する | 合格 |
| ファイル選択UI画面（ModeSelector）でESCキーを押すとキャンセルして終了する | 合格 |
| qキーで終了できる既存の動作を維持する | 合格 |
| Ctrl+Cで終了できる既存の動作を維持する | 合格 |
| viewportが有効な状態でもESCキーが正しくキャプチャされる | 合格 |

---

## 気になる点・軽微な所見

### 所見1: newPreviewModel の WindowSizeMsg 模倣では codeRenderer が更新されない

`newPreviewModel()` 関数内でリサイズ処理を手動で実行しているが、Markdown レンダラーの
幅更新（`m.renderer.SetWidth(width)`）は行われている一方、`codeRenderer` の幅は更新されていない。
ただし `CodeRenderer.width` フィールドは現在の実装では参照されていないため、
実際の問題にはなっていない。これは PBI-10（本 Sprint で別途実装）の範囲の事項であり、
PBI-11 の評価には影響しない。

### 所見2: `msg.Type` 判定方式の採用（設計通り）

`msg.String()` から `msg.Type` への変更は設計ドキュメントに明示されており、
ターミナルの差異に依存しない堅牢な実装として評価できる。

---

## 総合評価

**Verdict: PASS（合格）**

PBI-11 の実装は設計ドキュメント（S-031）の仕様に完全に準拠しており、
全ての受け入れ基準を満たしている。ESC キーが viewport.Update() より前に
確実にキャプチャされる実装になっており、不具合が修正されていることをテストで確認した。
既存の q キーと Ctrl+C の動作も維持されている。

リポジトリ全体のテスト (`go test ./...`) が全て通過していることも確認済み。
