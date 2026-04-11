# CLAUDE.md — go-claude-code プロジェクトルール

このファイルは Claude Code セッションで自動読み込みされます。

## プロジェクト概要

Go 製 CLI ツール（`claude-cli`）。Anthropic Claude API をシェルから呼び出す。

- **言語**: Go 1.22+
- **CLIフレームワーク**: Cobra + Viper
- **対象モデル**: `claude-haiku-4-5-20251001`（固定）
- **開発ブランチ**: `claude/cli-claude-integration-Cpj3k`

---

## ビルド・テスト

```bash
# ビルド
go build ./...

# テスト（必ずこれを使う）
go test -race -count=1 ./...

# カバレッジ確認
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -1
```

**CI ルール**: テストカバレッジ 80% 以上が必須。PR が通らない。

---

## コーディング規約

### エラーハンドリング
- `exitError` 型で終了コードを明示する
  - `0`: 成功
  - `1`: 一般エラー（入力なし等）
  - `2`: 設定エラー（APIキー未設定、不正プリセット等）
  - `3`: API エラー（認証失敗、レート制限等）
- API エラーは `*claude.APIError` として型アサーションする
- リトライ可能なエラー（429, 529）は `IsRetryable(err)` で判定

### セキュリティ
- APIキーは必ず `ANTHROPIC_API_KEY` 環境変数から取得
- APIキーをログ・エラーメッセージに含めない
- 設定ファイルへのAPIキー保存時は警告を出す

---

## テストの書き方

### 基本方針
- **標準ライブラリのみ**使用（testify 不要）
- テーブル駆動テスト + サブテストを優先
- `t.TempDir()` でファイルテストを隔離
- 環境変数は `t.Cleanup` で確実に復元

### CLI テスト（Cobra）
コマンドは**必ず `NewRootCmd()` で新規生成**してテストする。グローバル変数を直接操作しない。

```go
func executeCmd(t *testing.T, args ...string) (stdout, stderr string, err error) {
    t.Helper()
    var outBuf, errBuf bytes.Buffer
    cmd := NewRootCmd(&outBuf, &errBuf)
    cmd.SetArgs(args)
    err = cmd.Execute()
    return outBuf.String(), errBuf.String(), err
}
```

### モック API サーバー
`httptest.NewServer` を使い、`t.Cleanup` でクリーンアップ。`claude.APIBaseURL` を差し替える。

```go
func setupMockServer(t *testing.T, handler http.HandlerFunc) {
    t.Helper()
    srv := httptest.NewServer(handler)
    origURL := claude.APIBaseURL
    claude.APIBaseURL = srv.URL
    t.Cleanup(func() {
        srv.Close()
        claude.APIBaseURL = origURL
    })
}
```

### 環境変数の安全な設定

```go
func withAPIKey(t *testing.T, key string) {
    t.Helper()
    orig, exists := os.LookupEnv("ANTHROPIC_API_KEY")
    os.Setenv("ANTHROPIC_API_KEY", key)
    t.Cleanup(func() {
        if exists { os.Setenv("ANTHROPIC_API_KEY", orig) } else { os.Unsetenv("ANTHROPIC_API_KEY") }
    })
}
```

### リトライ遅延のゼロ化（テスト高速化）

```go
origDelays := claude.retryDelays
claude.retryDelays = []time.Duration{0, 0, 0}
defer func() { claude.retryDelays = origDelays }()
```

---

## ディレクトリ構成

```
cmd/claude-cli/main.go          # エントリーポイント（Execute() を呼ぶだけ）
internal/
  cli/
    root.go                     # NewRootCmd() factory
    run.go                      # runWithFlags() メインロジック + フラグ定義
    config.go                   # config サブコマンド
    completion.go               # completion サブコマンド
    integration_test.go         # CLI 統合テスト（NewRootCmd + モックAPI）
    run_test.go                 # ユニットテスト
  claude/
    client.go                   # HTTP クライアント（retryDelays は var）
    stream.go                   # SSE ストリーミング
    models.go                   # 型定義（APIBaseURL は var でテスト差し替え可）
  config/
    config.go                   # Load/Set/Get/GetAll
    presets.go                  # ビルトインプリセット
  output/
    formatter.go                # PrintPlain / PrintJSON / IsTerminal
```

---

## ブランチ戦略

- `main` — プロダクションブランチ。**直接 push 禁止**（PR 経由のみ）
- `feat/*` — 機能追加
- `fix/*` — バグ修正
- `docs/*` — ドキュメント更新
- `claude/*` — Claude Code による自動作業ブランチ

## コミット & Push の自律実行

以下のブランチへのコミット & push はユーザー確認なしで自律実行してよい:

- `feat/*` `fix/*` `docs/*` `claude/*`

---

## GitHub フロー

- **コミットメッセージ**: `feat:` / `fix:` / `test:` / `docs:` プレフィックス
- **マイルストーン**: Phase 1（#1〜#8）/ Phase 2（#9〜#14）/ Phase 3（#15〜#18）

### issue クローズ
実装完了後、該当 issue を close し、GitHub Project の Status を `Done` に更新する。

---

## よくあるミス

| ミス | 正しい対処 |
|---|---|
| `rootCmd` をグローバルに操作してテスト | `NewRootCmd()` で新インスタンス生成 |
| `cobra.Command` に `Args` 未設定 | `Args: cobra.ArbitraryArgs` を必ず設定 |
| `-s` 等のショートハンドを別途 `StringP("")` で登録 | `StringP("system", "s", ...)` 一発で定義 |
| テスト後に環境変数が残る | `t.Cleanup` で復元 |
| テスト用ファイルを手動削除 | `t.TempDir()` を使う |
| リトライテストが遅い | `retryDelays` をゼロに差し替える |
