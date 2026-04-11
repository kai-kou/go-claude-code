# claude-cli

[![CI](https://github.com/kai-kou/go-claude-code/actions/workflows/ci.yml/badge.svg)](https://github.com/kai-kou/go-claude-code/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.22%2B-blue)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

シェルから Claude AI（Anthropic Haiku）を超高速に呼び出す CLI ツール。

A fast CLI tool to call Claude AI (Anthropic Haiku) from your shell.

```bash
echo "Hello, world!" | claude-cli --preset translate-ja
# → こんにちは、世界！
```

---

## 特徴 / Features

- **高速起動** — Go 製シングルバイナリ、起動 50ms 以内
- **SSE ストリーミング** — 応答を逐次表示（TTY 自動検出）
- **プリセット** — `translate-ja`（英→日翻訳）、`summarize-ja`（日本語要約）
- **設定ファイル** — `~/.claude-cli/config.yaml` で永続設定
- **シェル補完** — bash / zsh / fish / PowerShell 対応
- **リトライ** — レート制限（429）・サーバー過負荷（529）を指数バックオフでリトライ
- **ローカル claude CLI フォールバック** — `ANTHROPIC_API_KEY` 未設定時、ローカルの `claude` コマンドを自動使用（従量課金なし）

---

## インストール / Install

### バイナリダウンロード（推奨）

[GitHub Releases](https://github.com/kai-kou/go-claude-code/releases/latest) から OS に合ったバイナリをダウンロードしてください。

```bash
# Linux (amd64) の例
curl -L https://github.com/kai-kou/go-claude-code/releases/latest/download/claude-cli_linux_amd64.tar.gz | tar xz
sudo mv claude-cli /usr/local/bin/
```

### go install

```bash
go install github.com/kai-kou/go-claude-code/cmd/claude-cli@latest
```

---

## 動作モード / Modes

`claude-cli` は以下の優先順位でバックエンドを自動選択します。

| 優先順位 | 条件 | バックエンド | 課金 |
|---------|------|------------|------|
| 1 | `ANTHROPIC_API_KEY` が設定済み | Anthropic API | 従量課金 |
| 2 | `claude` CLI がインストール済み | ローカル claude コマンド | 無課金 |
| 3 | どちらもない | エラー（設定案内を表示） | — |

---

## 初期設定 / Setup

### API 経由で使う場合

API キーを環境変数に設定します（[Anthropic Console](https://console.anthropic.com/) で取得）。

```bash
export ANTHROPIC_API_KEY="sk-ant-..."
```

永続化する場合は `~/.bashrc` や `~/.zshrc` に追記してください。

### ローカル claude CLI 経由で使う場合（API キー不要）

[Claude Code](https://claude.ai/code) をインストール済みであれば、`ANTHROPIC_API_KEY` の設定なしにそのまま使用できます。

```bash
# APIキーなしでも動作する（claude CLI が PATH 上にある場合）
claude-cli "Explain quantum computing in simple terms."
```

`--verbose` フラグでどちらのモードで動作しているか確認できます。

```bash
claude-cli --verbose "Hello"
# → [verbose] ローカル claude コマンドを使用します
```

> **注意**: ローカル claude CLI モードでは `--max-tokens` / `--timeout` フラグは無視されます。また `--json` 出力時のトークン数（`input_tokens` / `output_tokens`）は常に 0 になります。

---

## 使用方法 / Usage

### 基本

```bash
# 引数渡し
claude-cli "Explain quantum computing in simple terms."

# パイプ渡し
echo "The quick brown fox" | claude-cli --preset translate-ja

# ファイル渡し
claude-cli -f document.txt --preset summarize-ja
```

### プリセット

```bash
# 英語→日本語翻訳
claude-cli --preset translate-ja "Hello, world!"

# 日本語で要約
cat article.txt | claude-cli --preset summarize-ja
```

### システムプロンプト直接指定

```bash
claude-cli --system "あなたはGoの専門家です。コードをレビューして改善点を日本語で指摘してください。" -f main.go
```

### ストリーミング制御

```bash
# ストリーミング有効（TTY 時はデフォルト）
claude-cli --stream --preset translate-ja -f long_document.txt

# ストリーミング無効
claude-cli --no-stream "Hello"
```

### JSON 出力（スクリプト連携）

```bash
claude-cli --json "Hello" | jq '.content'
```

### 設定管理

```bash
# デフォルトシステムプロンプトを設定
claude-cli config set system_prompt "あなたは翻訳アシスタントです。"

# 設定値を確認
claude-cli config get system_prompt

# 全設定を表示
claude-cli config list
```

### シェル補完

```bash
# bash
claude-cli completion bash >> ~/.bashrc
source ~/.bashrc

# zsh
claude-cli completion zsh >> ~/.zshrc

# fish
claude-cli completion fish > ~/.config/fish/completions/claude-cli.fish
```

---

## コマンドリファレンス / Command Reference

### グローバルフラグ

| フラグ | 短縮 | 型 | デフォルト | 説明 |
|--------|------|----|-----------|------|
| `--system` | `-s` | string | "" | システムプロンプト |
| `--preset` | `-p` | string | "" | プリセット名 |
| `--max-tokens` | `-m` | int | 1024 | 最大出力トークン数 |
| `--stream` | | bool | auto | ストリーミング有効 |
| `--no-stream` | | bool | false | ストリーミング無効 |
| `--json` | `-j` | bool | false | JSON 形式で出力 |
| `--file` | `-f` | string | "" | 入力ファイルパス |
| `--timeout` | `-t` | duration | 30s | API タイムアウト |
| `--verbose` | `-v` | bool | false | 詳細ログ出力 |

### サブコマンド

```
claude-cli version                     バージョン情報を表示
claude-cli config set <key> <value>    設定値をセット
claude-cli config get <key>            設定値を取得
claude-cli config list                 全設定を表示
claude-cli completion [bash|zsh|fish|powershell]  シェル補完スクリプトを生成
```

---

## 設定ファイル / Configuration

`~/.claude-cli/config.yaml`

```yaml
system_prompt: ""    # デフォルトシステムプロンプト
max_tokens: 1024     # 最大出力トークン数
stream: true         # ストリーミングデフォルト
timeout: 30s         # API タイムアウト
```

> **Note**: `api_key` を設定ファイルに書くことは非推奨です。環境変数 `ANTHROPIC_API_KEY` を使用してください。

---

## プリセット一覧 / Presets

| プリセット名 | 説明 |
|-------------|------|
| `translate-ja` | 英語テキストを日本語に翻訳 |
| `summarize-ja` | テキストを日本語で要約 |

---

## ライセンス / License

[MIT License](LICENSE)

Copyright (c) 2026 kai-kou
