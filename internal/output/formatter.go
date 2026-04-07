package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/kai-kou/go-claude-code/internal/claude"
)

// JSONOutput は --json フラグ用の出力構造体。
type JSONOutput struct {
	Content      string `json:"content"`
	Model        string `json:"model"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
}

// PrintPlain はレスポンスをプレーンテキストで出力する。
func PrintPlain(resp *claude.Response, w io.Writer) {
	for _, block := range resp.Content {
		if block.Type == "text" {
			_, _ = fmt.Fprint(w, block.Text)
		}
	}
	_, _ = fmt.Fprintln(w)
}

// PrintJSON はレスポンスをJSON形式で出力する。
func PrintJSON(resp *claude.Response, w io.Writer) error {
	out := JSONOutput{
		Model:        resp.Model,
		InputTokens:  resp.Usage.InputTokens,
		OutputTokens: resp.Usage.OutputTokens,
	}
	for _, block := range resp.Content {
		if block.Type == "text" {
			out.Content += block.Text
		}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// IsTerminal は stdout が TTY かどうかを返す。
func IsTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
