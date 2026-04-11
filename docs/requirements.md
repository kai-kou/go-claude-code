# 要件定義書：Claude CLI ツール

**プロジェクト名：** claude-cli（仮称）
**バージョン：** 1.0.0
**作成日：** 2026年4月6日
**ステータス：** Draft

---

## 1. プロジェクト概要

### 1.1 背景と目的

コマンドラインから Claude（Anthropic AI）を超高速に呼び出し、テキスト変換・翻訳・要約などのタスクをシェルのワークフローに組み込めるCLIツールを開発する。

主な利用シーンとして、英語テキストを渡すと日本語で返す翻訳機能を代表例とし、システムプロンプトを柔軟に定義できる汎用CLIフレームワークとして設計する。

### 1.2 プロダクトビジョン

```
echo "Hello, world!" | claude-cli
# → こんにちは、世界！
```

シェルパイプやスクリプトに自然に組み込め、**起動から結果出力まで体感的に瞬時に完了**するツールを目指す。

---

## 2. チームディスカッション記録

> 本セクションは、アーキテクチャ選定のためのチーム討議をまとめたものです。

### 2.1 技術選定ディスカッション：Go vs Rust

#### PMの視点
- 早期リリースを優先したい。開発速度の観点からGoを推したい
- ユーザーはシェルスクリプトを書くエンジニア層。インストールの簡便さ（シングルバイナリ）が重要

#### バックエンドエンジニアの視点
- HTTPクライアント性能を調査した結果、`net/http`（Go）は十分高速。fasthttp採用でさらに4〜6倍高速化可能
- Claude APIとのやり取りはネットワークIOがボトルネックになるため、言語の差は出にくい
- Goのgoroutineによるストリーミング処理との相性が良い
- **推奨：Go**

#### インフラ/DevOpsエンジニアの視点
- クロスコンパイルの容易さ：Goは`GOOS=linux GOARCH=amd64 go build`一発でOK
- GitHub ActionsによるマルチプラットフォームCIが標準的に整備されている
- 配布：単一バイナリ、依存関係なし、インストーラー不要
- **推奨：Go**

#### セキュリティエンジニアの視点
- APIキーの扱いが最重要。環境変数`ANTHROPIC_API_KEY`を標準とし、ファイルへの直書き禁止
- Rustのメモリ安全性は魅力的だが、本ツールの脅威モデル的には優位性を活かせる局面が少ない
- **推奨：どちらでも可、Goで十分**

#### UXエンジニアの視点
- ストリーミング出力（逐次表示）でレスポンスの体感速度を上げるべき
- エラーメッセージをわかりやすく（APIキー未設定、ネットワーク断など）
- `--help`の充実とシェル補完（bash/zsh/fish）対応

### 2.2 技術選定の結論

**採用言語：Go**

| 評価基準 | Go | Rust | 判定 |
|---------|-----|------|-----|
| 起動速度 | 1.8ms | 2.5ms | Go有利 |
| HTTP性能 | 高速（fasthttp: 4-6倍） | 高速 | Go有利 |
| クロスコンパイル | ネイティブ対応 | 追加ツール要 | Go有利 |
| 学習・開発速度 | 高 | 低 | Go有利 |
| バイナリサイズ | 中 | 小 | Rust有利 |
| メモリ安全性 | 中 | 最高 | Rust有利 |
| **総合** | **◎** | **○** | **Go採用** |

CLIフレームワーク：**Cobra**（実績・ドキュメント豊富、サブコマンド拡張しやすい）

---

## 3. 機能要件

### 3.1 コア機能

#### F-001：テキスト変換（Claude呼び出し）

| 属性 | 内容 |
|------|------|
| 機能ID | F-001 |
| 機能名 | テキスト変換 |
| 優先度 | 必須（Must Have） |
| 説明 | 標準入力またはCLI引数でテキストを受け取り、Claude Haiku APIに送信し、結果を標準出力に返す |

**入力仕様：**
```bash
# 引数渡し
claude-cli "Hello, world!"

# パイプ渡し
echo "Hello, world!" | claude-cli

# ファイル渡し
claude-cli -f input.txt
```

**出力仕様：**
- デフォルト：標準出力にプレーンテキスト
- `--stream` フラグ：ストリーミング出力（逐次表示）
- `--json` フラグ：JSON形式（メタ情報含む）

#### F-002：システムプロンプト定義

| 属性 | 内容 |
|------|------|
| 機能ID | F-002 |
| 機能名 | システムプロンプト定義 |
| 優先度 | 必須（Must Have） |
| 説明 | Claude APIのsystemパラメータを設定し、AIの動作を制御する |

**設定方法（優先度順）：**
1. CLIフラグ：`--system "あなたは英語を日本語に翻訳するアシスタントです。"`
2. 設定ファイル：`~/.claude-cli/config.yaml` の `system_prompt` フィールド
3. 環境変数：`CLAUDE_SYSTEM_PROMPT`
4. ビルトインプリセット：`--preset translate-ja`（翻訳用など）

**ビルトインプリセット（初期リリース）：**
```yaml
translate-ja: "あなたは優秀な英日翻訳者です。入力された英語のテキストを自然な日本語に翻訳してください。翻訳文のみを出力し、説明や注釈は不要です。"
summarize-ja: "あなたは優秀な要約者です。入力されたテキストを日本語で簡潔に要約してください。"
```

#### F-003：モデル固定（Haiku）

| 属性 | 内容 |
|------|------|
| 機能ID | F-003 |
| 機能名 | Haikuモデル利用 |
| 優先度 | 必須（Must Have） |
| 説明 | 常に claude-haiku-4-5-20251001 を使用する。コスト効率と速度を最優先とする |

- モデルID：`claude-haiku-4-5-20251001`
- ユーザーによるモデル変更は v1.0 ではサポートしない（将来の拡張点）
- コンテキストウィンドウ：200,000トークン
- 最大出力：64,000トークン

#### F-004：ストリーミング出力

| 属性 | 内容 |
|------|------|
| 機能ID | F-004 |
| 機能名 | ストリーミング出力 |
| 優先度 | 推奨（Should Have） |
| 説明 | Claude APIのServer-Sent Events（SSE）ストリーミングを利用し、応答を逐次表示する |

- デフォルト：TTY接続時はストリーミング有効、パイプ時は無効（自動検出）
- `--stream` / `--no-stream` フラグで明示的に制御可能
- ストリーミング中の割り込み（Ctrl+C）を適切にハンドリング

#### F-005：設定管理

| 属性 | 内容 |
|------|------|
| 機能ID | F-005 |
| 機能名 | 設定管理 |
| 優先度 | 推奨（Should Have） |
| 説明 | ユーザー設定を永続化する |

**設定ファイル：** `~/.claude-cli/config.yaml`

```yaml
# ~/.claude-cli/config.yaml
api_key: ""              # 非推奨（環境変数を推奨）
system_prompt: ""        # デフォルトシステムプロンプト
max_tokens: 1024         # 最大出力トークン数
stream: true             # ストリーミングデフォルト
timeout: 30s             # APIタイムアウト
```

**設定コマンド：**
```bash
claude-cli config set system_prompt "あなたは翻訳アシスタントです。"
claude-cli config get system_prompt
claude-cli config list
```

#### F-006：シェル補完

| 属性 | 内容 |
|------|------|
| 機能ID | F-006 |
| 機能名 | シェル補完 |
| 優先度 | あれば良い（Nice to Have） |
| 説明 | bash/zsh/fish のシェル補完スクリプトを生成する |

```bash
claude-cli completion bash >> ~/.bashrc
claude-cli completion zsh >> ~/.zshrc
claude-cli completion fish > ~/.config/fish/completions/claude-cli.fish
```

#### F-007：ローカル claude CLI フォールバック

| 属性 | 内容 |
|------|------|
| 機能ID | F-007 |
| 機能名 | ローカル claude CLI フォールバック |
| 優先度 | あれば良い（Nice to Have） |
| 説明 | `ANTHROPIC_API_KEY` が未設定の場合、PATH 上の `claude` コマンド（Claude Code CLI）を自動的にバックエンドとして使用する |

**動作優先順位：**

| 優先順位 | 条件 | バックエンド |
|---------|------|------------|
| 1 | `ANTHROPIC_API_KEY` が設定済み | Anthropic API（HTTP） |
| 2 | `claude` CLI が PATH 上に存在 | ローカル claude CLI |
| 3 | どちらもない | 終了コード 2 でエラー終了 |

**制約・既知の制限：**
- ローカル claude CLI は `claude --print <message>` を呼び出す単一プロンプト形式のため、マルチターン会話には非対応
- `--output-format text` オプションでプレーンテキストを取得
- ストリーミングは stdout をライン単位で読み取る擬似ストリーミング
- `--max-tokens` / `--timeout` はローカル CLI モードでは無視される（OS レベルのプロセス制御に委ねる）
- `--json` 出力時は `model` フィールドがリクエストのモデル名を反映するが、`input_tokens` / `output_tokens` は 0

---

## 4. 非機能要件

### 4.1 パフォーマンス

| 要件ID | 要件名 | 目標値 |
|--------|--------|--------|
| NF-001 | 起動時間 | 50ms以内（プロセス起動〜API呼び出し開始） |
| NF-002 | TTFB | 最初の文字表示まで ≤ 500ms（ネットワーク除く処理時間） |
| NF-003 | バイナリサイズ | 15MB以下（圧縮前） |
| NF-004 | メモリ使用量 | 実行時 50MB以下 |

### 4.2 信頼性

| 要件ID | 要件名 | 内容 |
|--------|--------|------|
| NF-005 | リトライ | レート制限（429）・サーバー過負荷（529）時に指数バックオフでリトライ（最大3回） |
| NF-006 | タイムアウト | APIタイムアウトをデフォルト30秒、設定可能 |
| NF-007 | エラーコード | 適切な終了コードを返す（0: 成功、1: 一般エラー、2: 設定エラー、3: APIエラー） |

### 4.3 セキュリティ

| 要件ID | 要件名 | 内容 |
|--------|--------|------|
| NF-008 | APIキー管理 | 環境変数`ANTHROPIC_API_KEY`を第一とし、設定ファイル保存時は警告表示 |
| NF-009 | ログ | APIキーをログ・エラーメッセージに含めない |
| NF-010 | TLS | Claude APIとの通信はTLS 1.2以上を強制 |

### 4.4 互換性

| 要件ID | 要件名 | 内容 |
|--------|--------|------|
| NF-011 | OS対応 | Linux（amd64, arm64）、macOS（amd64, arm64）、Windows（amd64） |
| NF-012 | Go バージョン | Go 1.22以上 |
| NF-013 | シェル対応 | bash, zsh, fish, PowerShell（補完機能） |

### 4.5 保守性

| 要件ID | 要件名 | 内容 |
|--------|--------|------|
| NF-014 | テストカバレッジ | ユニットテスト 80%以上 |
| NF-015 | CI/CD | GitHub Actionsでlint・test・ビルド・リリースを自動化 |
| NF-016 | コーディング規約 | `gofmt`・`golangci-lint` 準拠 |

---

## 5. システムアーキテクチャ

### 5.1 全体構成

```
┌─────────────────────────────────────────────────────────────┐
│                        claude-cli                            │
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌────────────────────────┐    │
│  │   CLI    │  │  Config  │  │   Sender（interface）   │    │
│  │ (Cobra)  │→ │ Manager  │  │ ┌──────────────────┐   │    │
│  └──────────┘  └──────────┘  │ │  Client          │   │    │
│       │                      │ │  (HTTP/SSE)      │   │    │
│       │                      │ ├──────────────────┤   │    │
│       │                      │ │  LocalClient     │   │    │
│       │                      │ │  (claude CLI)    │   │    │
│       │                      │ └──────────────────┘   │    │
│       └──────── Input Handler └────────────────────────┘    │
│                      │                                       │
│               Output Formatter                               │
│           (plain / stream / JSON)                            │
└─────────────────────────────────────────────────────────────┘
          │                              │
  ANTHROPIC_API_KEY あり          ANTHROPIC_API_KEY なし
          │                              │
┌─────────▼──────────┐       ┌──────────▼──────────┐
│   Claude API       │       │  ローカル claude CLI  │
│  (Haiku 4.5)       │       │  (claude --print)    │
│  Messages API      │       │  ※Claude Code CLI    │
└────────────────────┘       └─────────────────────┘
```

### 5.2 ディレクトリ構成

```
claude-cli/
├── cmd/
│   └── claude-cli/
│       └── main.go          # エントリーポイント
├── internal/
│   ├── cli/
│   │   ├── root.go          # ルートコマンド（Cobra）
│   │   ├── run.go           # メイン実行コマンド（Sender 選択ロジック含む）
│   │   └── config.go        # configサブコマンド
│   ├── claude/
│   │   ├── client.go        # Claude API クライアント（HTTP/SSE）
│   │   ├── stream.go        # SSEストリーミング処理
│   │   ├── models.go        # API リクエスト/レスポンス型
│   │   ├── sender.go        # Sender インターフェース（Client/LocalClient 共通）
│   │   └── local_client.go  # ローカル claude CLI ラッパー（F-007）
│   ├── config/
│   │   ├── config.go        # 設定管理
│   │   └── presets.go       # ビルトインプリセット
│   └── output/
│       └── formatter.go     # 出力フォーマッター
├── docs/
│   └── requirements.md      # 本ドキュメント
├── go.mod
├── go.sum
├── Makefile
└── .github/
    └── workflows/
        ├── ci.yml           # テスト・lint
        └── release.yml      # リリースビルド
```

### 5.3 Claude API リクエスト仕様

```go
// リクエスト構造
{
    "model": "claude-haiku-4-5-20251001",
    "max_tokens": 1024,           // 設定可能（デフォルト1024）
    "system": "<system_prompt>",  // ユーザー定義またはプリセット
    "messages": [
        {
            "role": "user",
            "content": "<入力テキスト>"
        }
    ],
    "stream": true                // ストリーミング有効時
}
```

---

## 6. コマンドラインインターフェース仕様

### 6.1 コマンド一覧

```
claude-cli [flags] [text]
claude-cli config <subcommand>
claude-cli completion <shell>
claude-cli version
```

### 6.2 グローバルフラグ

| フラグ | 短縮 | 型 | デフォルト | 説明 |
|--------|------|----|-----------|------|
| `--system` | `-s` | string | "" | システムプロンプト |
| `--preset` | `-p` | string | "" | ビルトインプリセット名 |
| `--max-tokens` | `-m` | int | 1024 | 最大出力トークン数 |
| `--stream` | | bool | auto | ストリーミング有効 |
| `--no-stream` | | bool | false | ストリーミング無効 |
| `--json` | `-j` | bool | false | JSON形式で出力 |
| `--file` | `-f` | string | "" | 入力ファイルパス |
| `--timeout` | `-t` | duration | 30s | APIタイムアウト |
| `--verbose` | `-v` | bool | false | 詳細ログ出力 |

### 6.3 使用例

```bash
# 基本：英語→日本語翻訳
claude-cli --preset translate-ja "The quick brown fox jumps over the lazy dog."

# システムプロンプトを直接指定
claude-cli --system "以下のコードをレビューして改善点を日本語で指摘してください。" -f main.go

# パイプ利用
cat article.txt | claude-cli --preset summarize-ja

# ストリーミングで長文翻訳
claude-cli --preset translate-ja --stream -f long_document.txt

# JSON出力（スクリプト連携用）
claude-cli --json "Hello" | jq '.content'

# 設定
export ANTHROPIC_API_KEY="sk-ant-..."
claude-cli config set system_prompt "あなたは翻訳アシスタントです。"
```

---

## 7. エラーハンドリング仕様

### 7.1 エラー種別と対処

| エラー種別 | HTTP/終了コード | ユーザーへのメッセージ | 対処 |
|-----------|--------------|---------------------|------|
| APIキー未設定・claude CLI なし | - / 2 | `ANTHROPIC_API_KEY が設定されていません。または claude CLI をインストールしてください` | 設定案内を表示 |
| APIキー無効 | 401 / 3 | `APIキーが無効です` | 再設定を促す |
| レート制限 | 429 / 3 | `レート制限に達しました。リトライします...` | 指数バックオフでリトライ |
| タイムアウト | - / 3 | `APIタイムアウト（30秒）` | `--timeout` フラグ案内 |
| ネットワーク断 | - / 3 | `ネットワーク接続エラー` | 接続確認を促す |
| 入力なし | - / 1 | `入力テキストを指定してください` | 使用方法を表示 |
| サーバーエラー | 5xx / 3 | `Claudeサーバーエラー` | リトライ後に失敗報告 |
| ローカル claude 実行失敗 | - / 3 | `claude コマンドが失敗しました: <stderr>` | ローカル CLI のエラーログ確認を促す |

### 7.2 リトライ戦略

```
レート制限（429）:
  待機時間：2秒 → 4秒 → 8秒（最大3回）

サーバー過負荷（529）:
  待機時間：4秒 → 8秒 → 16秒（最大3回）

その他5xxエラー:
  リトライなし（即時エラー終了）
```

---

## 8. 開発ロードマップ

### Phase 1：MVP（2週間）

- [ ] リポジトリ初期化、Go module設定
- [ ] Cobra CLIフレームワーク実装
- [ ] Claude API クライアント（非ストリーミング）
- [ ] `--system` フラグによるシステムプロンプト
- [ ] `translate-ja` プリセット
- [ ] 環境変数によるAPIキー管理
- [ ] 基本エラーハンドリング
- [ ] ユニットテスト（カバレッジ80%以上）

### Phase 2：品質強化（2週間）

- [ ] SSEストリーミング実装
- [ ] 設定ファイル（`config.yaml`）
- [ ] `config` サブコマンド
- [ ] `summarize-ja` プリセット追加
- [ ] シェル補完（bash/zsh/fish）
- [ ] GitHub Actions CI（lint・test）

### Phase 3：リリース（1週間）

- [ ] GitHub Actions リリースワークフロー（Goreleaser）
- [ ] マルチプラットフォームビルド（Linux/macOS/Windows）
- [ ] ドキュメント整備（README.md）
- [ ] v1.0.0 リリース

---

## 9. 技術スタック

| カテゴリ | 採用技術 | 理由 |
|---------|---------|------|
| 言語 | Go 1.22+ | 高速起動・シングルバイナリ・クロスコンパイル容易 |
| CLIフレームワーク | Cobra | 実績豊富・サブコマンド対応・シェル補完内蔵 |
| HTTPクライアント | `net/http`（標準ライブラリ） | 依存最小化・Claude API程度なら十分 |
| 設定管理 | Viper | Cobra との統合・YAML/ENV対応 |
| テスト | `testing`（標準）+ testify | 標準的な構成 |
| Lint | golangci-lint | Go標準のlintツール群 |
| リリース | GoReleaser | マルチプラットフォームビルド・GitHub Releases連携 |

---

## 10. 将来の拡張検討事項

- **モデル選択機能**：Sonnet・Opusへの切り替えオプション
- **会話モード**：マルチターン会話（`--interactive` フラグ）
- **プラグインシステム**：カスタムプリセットの外部ファイル読み込み
- **Rust移行の検討**：バイナリサイズ・メモリ効率が課題になった場合
- **キャッシュ機能**：同一入力の結果をキャッシュ（オフライン対応）
- **テンプレートエンジン**：`{{.input}}` 形式のプロンプトテンプレート

---

## 付録A：参考情報

### Claude API仕様（2026年4月時点）

| 項目 | 値 |
|------|-----|
| モデルID | `claude-haiku-4-5-20251001` |
| コンテキストウィンドウ | 200,000トークン |
| 最大出力トークン | 64,000トークン |
| 入力料金 | $1.00 / 100万トークン |
| 出力料金 | $5.00 / 100万トークン |
| APIエンドポイント | `https://api.anthropic.com/v1/messages` |
| 認証 | `x-api-key` ヘッダー + `anthropic-version` |

### Go vs Rust 比較サマリー

| 評価項目 | Go | Rust |
|---------|-----|------|
| 起動時間 | 1.8ms | 2.5ms |
| HTTP並行性能 | 高（fasthttp使用時は最速クラス） | 高 |
| クロスコンパイル | ネイティブ対応 | cross ツール要 |
| 開発速度 | 高 | 低（所有権学習コスト） |
| バイナリサイズ | 中（~10-15MB） | 小（最適化で大幅削減） |
| 採用事例（CLI） | Docker, kubectl, Terraform | ripgrep, fd, exa |
| **本プロジェクト** | **採用** | 将来の移行候補 |
