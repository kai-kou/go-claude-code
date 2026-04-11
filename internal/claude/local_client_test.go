package claude

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupFakeClaude は一時ディレクトリに偽の claude スクリプトを作成し、
// そのディレクトリを PATH の先頭に追加する。
func setupFakeClaude(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "claude")
	if err := os.WriteFile(scriptPath, []byte("#!/bin/sh\n"+script+"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	origPath := os.Getenv("PATH")
	if err := os.Setenv("PATH", dir+":"+origPath); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("PATH", origPath) })
}

func TestBuildLocalArgs(t *testing.T) {
	tests := []struct {
		name string
		req  Request
		want []string
	}{
		{
			name: "basic message only",
			req: Request{
				Messages: []Message{{Role: "user", Content: "hello"}},
			},
			want: []string{"--print", "--output-format", "text", "hello"},
		},
		{
			name: "with system prompt",
			req: Request{
				System:   "you are helpful",
				Messages: []Message{{Role: "user", Content: "hello"}},
			},
			want: []string{"--print", "--output-format", "text", "--system-prompt", "you are helpful", "hello"},
		},
		{
			name: "with model",
			req: Request{
				Model:    ModelHaiku,
				Messages: []Message{{Role: "user", Content: "hello"}},
			},
			want: []string{"--print", "--output-format", "text", "--model", ModelHaiku, "hello"},
		},
		{
			name: "with system and model",
			req: Request{
				Model:    ModelHaiku,
				System:   "be concise",
				Messages: []Message{{Role: "user", Content: "hi"}},
			},
			want: []string{"--print", "--output-format", "text", "--system-prompt", "be concise", "--model", ModelHaiku, "hi"},
		},
		{
			name: "picks last user message",
			req: Request{
				Messages: []Message{
					{Role: "user", Content: "first"},
					{Role: "assistant", Content: "response"},
					{Role: "user", Content: "last"},
				},
			},
			want: []string{"--print", "--output-format", "text", "last"},
		},
		{
			name: "no user message",
			req: Request{
				Messages: []Message{{Role: "assistant", Content: "hi"}},
			},
			want: []string{"--print", "--output-format", "text"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildLocalArgs(tt.req)
			if len(got) != len(tt.want) {
				t.Fatalf("buildLocalArgs() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("arg[%d]: got %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestIsLocalClaudeAvailable(t *testing.T) {
	t.Run("available when claude script in PATH", func(t *testing.T) {
		setupFakeClaude(t, "echo hello")
		if !IsLocalClaudeAvailable() {
			t.Error("IsLocalClaudeAvailable() = false, want true")
		}
	})

	t.Run("not available when PATH has no claude", func(t *testing.T) {
		origPath := os.Getenv("PATH")
		_ = os.Setenv("PATH", t.TempDir())
		t.Cleanup(func() { _ = os.Setenv("PATH", origPath) })

		if IsLocalClaudeAvailable() {
			t.Error("IsLocalClaudeAvailable() = true, want false")
		}
	})
}

func TestNewLocalClient(t *testing.T) {
	c := NewLocalClient()
	if c == nil {
		t.Fatal("NewLocalClient() returned nil")
	}
	if c.Logger == nil {
		t.Error("Logger フィールドが nil です")
	}
}

func TestLocalClientSend(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		setupFakeClaude(t, `echo "hello world"`)
		c := NewLocalClient()
		req := Request{
			Model:     ModelHaiku,
			MaxTokens: 100,
			Messages:  []Message{{Role: "user", Content: "hi"}},
		}
		resp, err := c.Send(req)
		if err != nil {
			t.Fatalf("Send() エラー: %v", err)
		}
		if len(resp.Content) == 0 {
			t.Fatal("レスポンスの Content が空です")
		}
		if resp.Content[0].Text != "hello world" {
			t.Errorf("Content[0].Text = %q, want %q", resp.Content[0].Text, "hello world")
		}
	})

	t.Run("trailing newline stripped", func(t *testing.T) {
		setupFakeClaude(t, "printf 'response\\n\\n'")
		c := NewLocalClient()
		req := Request{Messages: []Message{{Role: "user", Content: "hi"}}}
		resp, err := c.Send(req)
		if err != nil {
			t.Fatalf("Send() エラー: %v", err)
		}
		if strings.HasSuffix(resp.Content[0].Text, "\n") {
			t.Errorf("末尾の改行が除去されていません: %q", resp.Content[0].Text)
		}
	})

	t.Run("command exits with error", func(t *testing.T) {
		setupFakeClaude(t, "echo 'error msg' >&2\nexit 1")
		c := NewLocalClient()
		req := Request{Messages: []Message{{Role: "user", Content: "hi"}}}
		_, err := c.Send(req)
		if err == nil {
			t.Fatal("エラーが期待されましたが nil が返されました")
		}
		apiErr, ok := err.(*APIError)
		if !ok {
			t.Fatalf("*APIError が期待されましたが %T が返されました", err)
		}
		if apiErr.Code != 1 {
			t.Errorf("ExitCode = %d, want 1", apiErr.Code)
		}
	})

	t.Run("command not found", func(t *testing.T) {
		origPath := os.Getenv("PATH")
		_ = os.Setenv("PATH", t.TempDir())
		t.Cleanup(func() { _ = os.Setenv("PATH", origPath) })

		c := NewLocalClient()
		req := Request{Messages: []Message{{Role: "user", Content: "hi"}}}
		_, err := c.Send(req)
		if err == nil {
			t.Fatal("コマンドが見つからない場合にエラーが期待されましたが nil が返されました")
		}
	})
}

func TestLocalClientSendStreamCtx(t *testing.T) {
	t.Run("streams lines", func(t *testing.T) {
		setupFakeClaude(t, "printf 'line1\\nline2\\nline3\\n'")
		c := NewLocalClient()
		req := Request{Messages: []Message{{Role: "user", Content: "hi"}}}

		var received []string
		err := c.SendStreamCtx(context.Background(), req, func(text string) error {
			received = append(received, strings.TrimRight(text, "\n"))
			return nil
		})
		if err != nil {
			t.Fatalf("SendStreamCtx() エラー: %v", err)
		}
		if len(received) != 3 {
			t.Fatalf("受信ライン数 = %d, want 3", len(received))
		}
		for i, want := range []string{"line1", "line2", "line3"} {
			if received[i] != want {
				t.Errorf("received[%d] = %q, want %q", i, received[i], want)
			}
		}
	})

	t.Run("context already canceled", func(t *testing.T) {
		setupFakeClaude(t, "sleep 10")
		c := NewLocalClient()
		req := Request{Messages: []Message{{Role: "user", Content: "hi"}}}

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := c.SendStreamCtx(ctx, req, func(text string) error { return nil })
		if err == nil {
			t.Fatal("キャンセル済みコンテキストでエラーが期待されましたが nil が返されました")
		}
	})

	t.Run("handler error aborts stream", func(t *testing.T) {
		setupFakeClaude(t, "printf 'line1\\nline2\\nline3\\n'")
		c := NewLocalClient()
		req := Request{Messages: []Message{{Role: "user", Content: "hi"}}}

		handlerErr := fmt.Errorf("handler が中断")
		count := 0
		err := c.SendStreamCtx(context.Background(), req, func(text string) error {
			count++
			return handlerErr
		})
		if err != handlerErr {
			t.Errorf("err = %v, want %v", err, handlerErr)
		}
		if count != 1 {
			t.Errorf("handler 呼び出し回数 = %d, want 1", count)
		}
	})
}
