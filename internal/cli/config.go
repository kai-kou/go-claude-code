package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/kai-kou/go-claude-code/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config <subcommand>",
	Short: "設定を管理する",
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "設定値をセットする",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Set(args[0], args[1]); err != nil {
			return fmt.Errorf("設定の保存に失敗しました: %w", err)
		}
		fmt.Printf("%s = %s を設定しました\n", args[0], args[1])
		return nil
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "設定値を取得する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		val, err := config.Get(args[0])
		if err != nil {
			return err
		}
		fmt.Println(val)
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "全設定を一覧表示する",
	RunE: func(cmd *cobra.Command, args []string) error {
		all, err := config.GetAll()
		if err != nil {
			return err
		}
		for k, v := range all {
			fmt.Fprintf(os.Stdout, "%s: %v\n", k, v)
		}
		return nil
	},
}

func init() {
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configListCmd)
}
