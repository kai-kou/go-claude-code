package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "claude-cli [flags] [text]",
	Short: "Claude AI をコマンドラインから呼び出すCLIツール",
	Long: `claude-cli はAnthropicのClaude AIをシェルから超高速に呼び出すCLIツールです。

使用例:
  # テキスト変換
  claude-cli "Hello, world!"

  # パイプ渡し
  echo "Hello" | claude-cli --preset translate-ja

  # ファイル変換
  claude-cli --preset summarize-ja -f document.txt`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute はルートコマンドを実行する。
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if exitErr, ok := err.(interface{ ExitCode() int }); ok {
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "バージョン情報を表示する",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("claude-cli version 1.0.0")
	},
}
