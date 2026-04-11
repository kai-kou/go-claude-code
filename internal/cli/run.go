package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/kai-kou/go-claude-code/internal/claude"
	"github.com/kai-kou/go-claude-code/internal/config"
	"github.com/kai-kou/go-claude-code/internal/output"
)

// runFlags はコマンドのフラグ値を保持する。各コマンドインスタンスにバインドする。
type runFlags struct {
	system    string
	preset    string
	maxTokens int
	stream    bool
	noStream  bool
	jsonOut   bool
	file      string
	timeout   time.Duration
	verbose   bool
}

func addRunFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringP("system", "s", "", "システムプロンプト")
	f.StringP("preset", "p", "", "ビルトインプリセット名 (translate-ja, summarize-ja)")
	f.IntP("max-tokens", "m", 0, "最大出力トークン数")
	f.Bool("stream", false, "ストリーミング有効")
	f.Bool("no-stream", false, "ストリーミング無効")
	f.BoolP("json", "j", false, "JSON形式で出力")
	f.StringP("file", "f", "", "入力ファイルパス")
	f.DurationP("timeout", "t", 0, "APIタイムアウト (例: 30s)")
	f.BoolP("verbose", "v", false, "詳細ログ出力")
}

func parseFlags(cmd *cobra.Command) runFlags {
	f := runFlags{}
	f.system, _ = cmd.Flags().GetString("system")
	f.preset, _ = cmd.Flags().GetString("preset")
	f.maxTokens, _ = cmd.Flags().GetInt("max-tokens")
	f.stream, _ = cmd.Flags().GetBool("stream")
	f.noStream, _ = cmd.Flags().GetBool("no-stream")
	f.jsonOut, _ = cmd.Flags().GetBool("json")
	f.file, _ = cmd.Flags().GetString("file")
	f.timeout, _ = cmd.Flags().GetDuration("timeout")
	f.verbose, _ = cmd.Flags().GetBool("verbose")
	return f
}

func makeRunE(cmd *cobra.Command) func(*cobra.Command, []string) error {
	return func(c *cobra.Command, args []string) error {
		flags := parseFlags(c)
		return runWithFlags(c.OutOrStdout(), c.ErrOrStderr(), flags, args)
	}
}

func runWithFlags(out, errOut io.Writer, flags runFlags, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("設定エラー: %w", err)
	}

	// 入力テキスト取得
	inputText, err := getInputFromFlags(flags, args)
	if err != nil {
		return &exitError{code: 1, message: err.Error()}
	}
	if inputText == "" {
		return &exitError{code: 1, message: "入力テキストを指定してください。\n使用方法: claude-cli [flags] [text] または echo 'text' | claude-cli"}
	}

	// システムプロンプト決定
	systemPrompt, err := resolveSystemPromptFromFlags(flags, cfg)
	if err != nil {
		return &exitError{code: 2, message: err.Error()}
	}

	// タイムアウト・トークン設定
	timeout := cfg.Timeout
	if flags.timeout > 0 {
		timeout = flags.timeout
	}
	if timeout == 0 {
		timeout = config.DefaultTimeout
	}

	maxTokens := cfg.MaxTokens
	if flags.maxTokens > 0 {
		maxTokens = flags.maxTokens
	}
	if maxTokens == 0 {
		maxTokens = config.DefaultMaxTokens
	}

	useStream := shouldStreamFromFlags(flags, cfg)

	// クライアント生成: APIキーがあれば API 経由、なければローカル claude CLI にフォールバック
	var sender claude.Sender
	if cfg.APIKey != "" {
		apiClient := claude.NewClient(cfg.APIKey, timeout)
		if flags.verbose {
			apiClient.Logger = errOut
		}
		sender = apiClient
	} else if claude.IsLocalClaudeAvailable() {
		if flags.verbose {
			_, _ = fmt.Fprintf(errOut, "[verbose] ローカル claude コマンドを使用します\n")
		}
		sender = claude.NewLocalClient()
	} else {
		return &exitError{
			code:    2,
			message: "ANTHROPIC_API_KEY が設定されていません。\n環境変数を設定してください: export ANTHROPIC_API_KEY=\"sk-ant-...\"\nまたは claude CLI をインストールしてローカルで使用してください。",
		}
	}

	req := claude.Request{
		Model:     claude.ModelHaiku,
		MaxTokens: maxTokens,
		System:    systemPrompt,
		Messages: []claude.Message{
			{Role: "user", Content: inputText},
		},
	}

	if flags.verbose {
		_, _ = fmt.Fprintf(errOut, "[verbose] model: %s, max_tokens: %d, stream: %v\n", req.Model, req.MaxTokens, useStream)
		if systemPrompt != "" {
			_, _ = fmt.Fprintf(errOut, "[verbose] system: %s\n", systemPrompt)
		}
	}

	if useStream && !flags.jsonOut {
		return doStreamTo(out, errOut, sender, req)
	}
	return doSendTo(out, sender, req, flags.jsonOut)
}

func getInputFromFlags(flags runFlags, args []string) (string, error) {
	if flags.file != "" {
		data, err := os.ReadFile(flags.file)
		if err != nil {
			return "", fmt.Errorf("ファイルの読み込みに失敗しました: %s: %w", flags.file, err)
		}
		return string(data), nil
	}

	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}

	fi, err := os.Stdin.Stat()
	if err != nil {
		return "", nil
	}
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("標準入力の読み込みに失敗しました: %w", err)
		}
		return string(data), nil
	}

	return "", nil
}

func resolveSystemPromptFromFlags(flags runFlags, cfg *config.Config) (string, error) {
	if flags.system != "" {
		return flags.system, nil
	}
	if flags.preset != "" {
		p, ok := config.GetPreset(flags.preset)
		if !ok {
			return "", fmt.Errorf("プリセット '%s' は存在しません。利用可能なプリセット: translate-ja, summarize-ja", flags.preset)
		}
		return p.SystemPrompt, nil
	}
	return cfg.SystemPrompt, nil
}

func shouldStreamFromFlags(flags runFlags, cfg *config.Config) bool {
	if flags.noStream {
		return false
	}
	if flags.stream {
		return true
	}
	return output.IsTerminal() && cfg.Stream
}

func doSendTo(out io.Writer, client claude.Sender, req claude.Request, jsonOut bool) error {
	resp, err := client.Send(req)
	if err != nil {
		return toExitError(err)
	}
	if jsonOut {
		return output.PrintJSON(resp, out)
	}
	output.PrintPlain(resp, out)
	return nil
}

func doStreamTo(out, errOut io.Writer, client claude.Sender, req claude.Request) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Ctrl+C（SIGINT）を受け取ったらストリーミングをキャンセルする。
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	go func() {
		select {
		case <-sigCh:
			cancel()
		case <-ctx.Done():
		}
	}()

	err := client.SendStreamCtx(ctx, req, func(text string) error {
		_, _ = fmt.Fprint(out, text)
		return nil
	})
	// ストリーミング終了後（割り込み含む）は必ず改行を出力。
	_, _ = fmt.Fprintln(out)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil // Ctrl+C による割り込みは正常終了
		}
		return toExitError(err)
	}
	return nil
}

func toExitError(err error) error {
	if apiErr, ok := err.(*claude.APIError); ok {
		return &exitError{code: 3, message: apiErr.Message}
	}
	return &exitError{code: 3, message: err.Error()}
}

// exitError は終了コード付きエラー。
type exitError struct {
	code    int
	message string
}

func (e *exitError) Error() string   { return e.message }
func (e *exitError) ExitCode() int   { return e.code }

