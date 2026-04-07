package output

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/kai-kou/go-claude-code/internal/claude"
)

func TestPrintPlain(t *testing.T) {
	resp := &claude.Response{
		Content: []claude.ContentBlock{
			{Type: "text", Text: "こんにちは、世界！"},
		},
	}
	var buf bytes.Buffer
	PrintPlain(resp, &buf)
	got := buf.String()
	if !strings.Contains(got, "こんにちは、世界！") {
		t.Errorf("got %q, want to contain 'こんにちは、世界！'", got)
	}
}

func TestPrintJSON(t *testing.T) {
	resp := &claude.Response{
		Model: claude.ModelHaiku,
		Content: []claude.ContentBlock{
			{Type: "text", Text: "Hello"},
		},
		Usage: claude.Usage{InputTokens: 5, OutputTokens: 3},
	}
	var buf bytes.Buffer
	if err := PrintJSON(resp, &buf); err != nil {
		t.Fatalf("PrintJSON エラー: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `"content"`) {
		t.Error("JSONに 'content' キーが含まれていません")
	}
	if !strings.Contains(got, `"Hello"`) {
		t.Error("JSONに 'Hello' が含まれていません")
	}
	if !strings.Contains(got, `"input_tokens"`) {
		t.Error("JSONに 'input_tokens' キーが含まれていません")
	}
}

func TestIsTerminal_Pipe(t *testing.T) {
	// stdout をパイプに差し替えて IsTerminal が false を返すことを確認
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	origStdout := os.Stdout
	os.Stdout = w
	defer func() {
		os.Stdout = origStdout
		_ = w.Close()
	}()

	got := IsTerminal()
	if got {
		t.Error("パイプに接続された stdout で IsTerminal が true を返しました")
	}
}

func TestPrintPlain_MultipleBlocks(t *testing.T) {
	resp := &claude.Response{
		Content: []claude.ContentBlock{
			{Type: "text", Text: "Hello"},
			{Type: "text", Text: " World"},
		},
	}
	var buf bytes.Buffer
	PrintPlain(resp, &buf)
	got := buf.String()
	if !strings.Contains(got, "Hello World") {
		t.Errorf("got %q, want to contain 'Hello World'", got)
	}
}
