package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/kai-kou/go-claude-code/internal/config"
)

func newConfigCmd(out, errOut io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config <subcommand>",
		Short: "設定を管理する",
	}
	cmd.SetOut(out)
	cmd.SetErr(errOut)

	cmd.AddCommand(newConfigSetCmd(out, errOut))
	cmd.AddCommand(newConfigGetCmd(out))
	cmd.AddCommand(newConfigListCmd(out))

	return cmd
}

func newConfigSetCmd(out, errOut io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "設定値をセットする",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "api_key" {
				fmt.Fprintln(errOut, "警告: APIキーを設定ファイルに保存するのは非推奨です。環境変数 ANTHROPIC_API_KEY の使用を推奨します。")
			}
			if err := config.Set(args[0], args[1]); err != nil {
				return fmt.Errorf("設定の保存に失敗しました: %w", err)
			}
			fmt.Fprintf(out, "%s = %s を設定しました\n", args[0], args[1])
			return nil
		},
	}
}

func newConfigGetCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "get <key>",
		Short: "設定値を取得する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			val, err := config.Get(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(out, val)
			return nil
		},
	}
}

func newConfigListCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "全設定を一覧表示する",
		RunE: func(cmd *cobra.Command, args []string) error {
			all, err := config.GetAll()
			if err != nil {
				return err
			}
			for k, v := range all {
				fmt.Fprintf(out, "%s: %v\n", k, v)
			}
			return nil
		},
	}
}

// configCmd は後方互換用（既存テストから参照されない想定だが念のため残す）
var configCmd = newConfigCmd(os.Stdout, os.Stderr)
