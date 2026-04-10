package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func newCompletionCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "シェル補完スクリプトを生成する",
		Long: `指定したシェル用の補完スクリプトを標準出力に生成します。

使用例:
  # bash（~/.bashrc に追加）
  claude-cli completion bash >> ~/.bashrc

  # zsh（~/.zshrc に追加）
  claude-cli completion zsh >> ~/.zshrc

  # fish
  claude-cli completion fish > ~/.config/fish/completions/claude-cli.fish

  # PowerShell（$PROFILE に追加）
  claude-cli completion powershell >> $PROFILE`,
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		Args:      cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			switch args[0] {
			case "bash":
				return root.GenBashCompletion(out)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			case "powershell":
				return root.GenPowerShellCompletion(out)
			default:
				return fmt.Errorf("不明なシェル: %q。bash, zsh, fish, powershell のいずれかを指定してください", args[0])
			}
		},
	}
}
