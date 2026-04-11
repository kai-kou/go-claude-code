package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// Version information — set by ldflags at build time via cmd/claude-cli/main.go.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

// NewRootCmd はルートコマンドを新規生成する。テスト時はこれを使って状態を隔離する。
func NewRootCmd(out, errOut io.Writer) *cobra.Command {
	cmd := &cobra.Command{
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
		Args:          cobra.ArbitraryArgs,
	}

	cmd.SetOut(out)
	cmd.SetErr(errOut)

	addRunFlags(cmd)
	cmd.RunE = makeRunE(cmd)

	cmd.AddCommand(newConfigCmd(out, errOut))
	cmd.AddCommand(newVersionCmd(out))
	cmd.AddCommand(newCompletionCmd(out))

	return cmd
}

// Execute はルートコマンドを実行する（本番用エントリーポイント）。
func Execute() {
	root := NewRootCmd(os.Stdout, os.Stderr)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if exitErr, ok := err.(interface{ ExitCode() int }); ok {
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
}

func newVersionCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "バージョン情報を表示する",
		Run: func(cmd *cobra.Command, args []string) {
			_, _ = fmt.Fprintf(out, "claude-cli %s (commit: %s, built: %s)\n", Version, Commit, BuildDate)
		},
	}
}
