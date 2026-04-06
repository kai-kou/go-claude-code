# CLAUDE.md — go-claude-code プロジェクトガイド

このファイルは Claude Code セッションで自動読み込みされます。

## プロジェクト概要

Go 製の Claude CLI ツール。シェルパイプやスクリプトに組み込める軽量 Claude CLI ライブラリを開発する。

## 技術スタック

- **言語**: Go
- **CLI フレームワーク**: Cobra
- **ターゲット**: macOS / Linux / Windows（クロスコンパイル）

## ブランチ戦略

- `main` — プロダクションブランチ。**直接 push 禁止**（PR 経由のみ）
- `feat/*` — 機能追加
- `fix/*` — バグ修正
- `docs/*` — ドキュメント更新
- `claude/*` — Claude Code による自動作業ブランチ

## コミット & Push の自律実行

以下のブランチへのコミット & push はユーザー確認なしで自律実行してよい:

- `feat/*` `fix/*` `docs/*` `claude/*`

## ユーザー確認が必要なアクション

| アクション | 理由 |
|-----------|------|
| `main` ブランチへの直接 push | 保護ブランチ |
| 本番 API キーを含む変更 | セキュリティ |
| 依存関係の大幅な変更 | ビルド影響あり |

## 詳細ルール

- `.claude/rules/session-safety-rules.md` — セッション安全ルール（コミット前確認）
- `.claude/rules/session-compression-rules.md` — セッション圧縮対策
- `.claude/rules/pr-review-flow.md` — PR レビューフロー
- `.claude/rules/lessons.md` — セッション横断の学習記録

## gh CLI

- リポジトリ操作は必ず `-R {owner}/{repo}` を付与する（現在のリポジトリ名を使用すること）
- `gh pr create` は必ず `--head {ブランチ名} --base main` を付与する

## セキュリティ

- API キーは環境変数 `ANTHROPIC_API_KEY` のみ。ファイルへの直書き禁止
- `.env` ファイルや secrets を含むファイルはコミットしない

## Go プロジェクト規約

- `go.mod` が存在する場合は `go test ./...` でテスト実行
- `go.mod` が存在する場合は `go vet ./...` で静的解析
- Go モジュールとして初期化済みの場合、PR 前に両方をパスすること
- 注: Go モジュール（`go.mod`）は Go CLI 実装フェーズで初期化予定
