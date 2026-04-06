package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/kai-kou/go-claude-code/internal/claude"
	"github.com/kai-kou/go-claude-code/internal/config"
	"github.com/kai-kou/go-claude-code/internal/output"
)

var (
	flagSystem    string
	flagPreset    string
	flagMaxTokens int
	flagStream    bool
	flagNoStream  bool
	flagJSON      bool
	flagFile      string
	flagTimeout   time.Duration
	flagVerbose   bool
)

func init() {
	rootCmd.Flags().StringVarP(&flagSystem, "system", "s", "", "システムプロンプト")
	rootCmd.Flags().StringVarP(&flagPreset, "preset", "p", "", "ビルトインプリセット名 (translate-ja, summarize-ja)")
	rootCmd.Flags().IntVarP(&flagMaxTokens, "max-tokens", "m", 0, "最大出力トークン数")
	rootCmd.Flags().BoolVar(&flagStream, "stream", false, "ストリーミング有効")
	rootCmd.Flags().BoolVar(&flagNoStream, "no-stream", false, "ストリーミング無効")
	rootCmd.Flags().BoolVarP(&flagJSON, "json", "j", false, "JSON形式で出力")
	rootCmd.Flags().StringVarP(&flagFile, "file", "f", "", "入力ファイルパス")
	rootCmd.Flags().DurationVarP(&flagTimeout, "timeout", "t", 0, "APIタイムアウト (例: 30s)")
	rootCmd.Flags().BoolVarP(&flagVerbose, "verbose", "v", false, "詳細ログ出力")

	rootCmd.RunE = runE
}

func runE(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("設定エラー: %w", err)
	}

	// APIキー検証
	if cfg.APIKey == "" {
		return &exitError{
			code:    2,
			message: "ANTHROPIC_API_KEY が設定されていません。\n環境変数を設定してください: export ANTHROPIC_API_KEY=\"sk-ant-...\"",
		}
	}

	// 入力テキスト取得
	inputText, err := getInput(args)
	if err != nil {
		return &exitError{code: 1, message: err.Error()}
	}
	if inputText == "" {
		return &exitError{code: 1, message: "入力テキストを指定してください。\n使用方法: claude-cli [flags] [text] または echo 'text' | claude-cli"}
	}

	// システムプロンプト決定
	systemPrompt, err := resolveSystemPrompt(cfg)
	if err != nil {
		return &exitError{code: 2, message: err.Error()}
	}

	// タイムアウト・トークン設定
	timeout := cfg.Timeout
	if flagTimeout > 0 {
		timeout = flagTimeout
	}
	if timeout == 0 {
		timeout = config.DefaultTimeout
	}

	maxTokens := cfg.MaxTokens
	if flagMaxTokens > 0 {
		maxTokens = flagMaxTokens
	}
	if maxTokens == 0 {
		maxTokens = config.DefaultMaxTokens
	}

	// ストリーミング判定
	useStream := shouldStream(cfg)

	client := claude.NewClient(cfg.APIKey, timeout)
	req := claude.Request{
		Model:     claude.ModelHaiku,
		MaxTokens: maxTokens,
		System:    systemPrompt,
		Messages: []claude.Message{
			{Role: "user", Content: inputText},
		},
	}

	if flagVerbose {
		fmt.Fprintf(os.Stderr, "[verbose] model: %s, max_tokens: %d, stream: %v\n", req.Model, req.MaxTokens, useStream)
		if systemPrompt != "" {
			fmt.Fprintf(os.Stderr, "[verbose] system: %s\n", systemPrompt)
		}
	}

	if useStream && !flagJSON {
		return doStream(client, req)
	}
	return doSend(client, req)
}

func getInput(args []string) (string, error) {
	// ファイルから入力
	if flagFile != "" {
		data, err := os.ReadFile(flagFile)
		if err != nil {
			return "", fmt.Errorf("ファイルの読み込みに失敗しました: %s", flagFile)
		}
		return string(data), nil
	}

	// 引数から入力
	if len(args) > 0 {
		text := ""
		for i, a := range args {
			if i > 0 {
				text += " "
			}
			text += a
		}
		return text, nil
	}

	// stdin から入力（パイプ）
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

func resolveSystemPrompt(cfg *config.Config) (string, error) {
	// CLIフラグ優先
	if flagSystem != "" {
		return flagSystem, nil
	}

	// プリセット
	if flagPreset != "" {
		p, ok := config.GetPreset(flagPreset)
		if !ok {
			return "", fmt.Errorf("プリセット '%s' は存在しません。利用可能なプリセット: translate-ja, summarize-ja", flagPreset)
		}
		return p.SystemPrompt, nil
	}

	// 設定ファイル
	return cfg.SystemPrompt, nil
}

func shouldStream(cfg *config.Config) bool {
	if flagNoStream {
		return false
	}
	if flagStream {
		return true
	}
	// TTY のときデフォルトでストリーミング
	return output.IsTerminal() && cfg.Stream
}

func doSend(client *claude.Client, req claude.Request) error {
	resp, err := client.Send(req)
	if err != nil {
		return toExitError(err)
	}

	if flagJSON {
		return output.PrintJSON(resp, os.Stdout)
	}
	output.PrintPlain(resp, os.Stdout)
	return nil
}

func doStream(client *claude.Client, req claude.Request) error {
	err := client.SendStream(req, func(text string) error {
		fmt.Print(text)
		return nil
	})
	if err != nil {
		return toExitError(err)
	}
	fmt.Println()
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

func (e *exitError) Error() string {
	return e.message
}

func (e *exitError) ExitCode() int {
	return e.code
}
