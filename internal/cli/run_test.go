package cli

import (
	"os"
	"testing"
	"time"

	"github.com/kai-kou/go-claude-code/internal/config"
)

func TestGetInput_FromArgs(t *testing.T) {
	got, err := getInputFromFlags(runFlags{}, []string{"Hello", "world"})
	if err != nil {
		t.Fatalf("getInput エラー: %v", err)
	}
	if got != "Hello world" {
		t.Errorf("got %q, want %q", got, "Hello world")
	}
}

func TestGetInput_FromFile(t *testing.T) {
	dir := t.TempDir()
	f, err := os.CreateTemp(dir, "input-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("ファイルからの入力")
	_ = f.Close()

	got, err := getInputFromFlags(runFlags{file: f.Name()}, nil)
	if err != nil {
		t.Fatalf("getInput エラー: %v", err)
	}
	if got != "ファイルからの入力" {
		t.Errorf("got %q, want %q", got, "ファイルからの入力")
	}
}

func TestGetInput_FileNotFound(t *testing.T) {
	_, err := getInputFromFlags(runFlags{file: "/nonexistent/path/file.txt"}, nil)
	if err == nil {
		t.Error("存在しないファイルでエラーが期待されましたが nil が返されました")
	}
}

func TestGetInput_EmptyArgs(t *testing.T) {
	got, err := getInputFromFlags(runFlags{}, nil)
	if err != nil {
		t.Fatalf("getInput エラー: %v", err)
	}
	// stdin が TTY の場合は空文字が返る
	if got != "" {
		t.Errorf("引数なし・ファイルなしで空文字が期待されましたが: %q", got)
	}
}

func TestResolveSystemPrompt_FromFlag(t *testing.T) {
	flags := runFlags{system: "テストプロンプト"}
	cfg := &config.Config{SystemPrompt: "設定ファイルのプロンプト"}
	got, err := resolveSystemPromptFromFlags(flags, cfg)
	if err != nil {
		t.Fatalf("resolveSystemPrompt エラー: %v", err)
	}
	if got != "テストプロンプト" {
		t.Errorf("got %q, want %q", got, "テストプロンプト")
	}
}

func TestResolveSystemPrompt_FromPreset(t *testing.T) {
	flags := runFlags{preset: "translate-ja"}
	cfg := &config.Config{}
	got, err := resolveSystemPromptFromFlags(flags, cfg)
	if err != nil {
		t.Fatalf("resolveSystemPrompt エラー: %v", err)
	}
	if got == "" {
		t.Error("translate-ja プリセットのシステムプロンプトが空です")
	}
}

func TestResolveSystemPrompt_PresetNotFound(t *testing.T) {
	flags := runFlags{preset: "nonexistent-preset"}
	cfg := &config.Config{}
	_, err := resolveSystemPromptFromFlags(flags, cfg)
	if err == nil {
		t.Error("存在しないプリセットでエラーが期待されましたが nil が返されました")
	}
}

func TestResolveSystemPrompt_FromConfig(t *testing.T) {
	flags := runFlags{}
	cfg := &config.Config{SystemPrompt: "設定からのプロンプト"}
	got, err := resolveSystemPromptFromFlags(flags, cfg)
	if err != nil {
		t.Fatalf("resolveSystemPrompt エラー: %v", err)
	}
	if got != "設定からのプロンプト" {
		t.Errorf("got %q, want %q", got, "設定からのプロンプト")
	}
}

func TestShouldStream_NoStream(t *testing.T) {
	flags := runFlags{noStream: true, stream: false}
	cfg := &config.Config{Stream: true}
	if shouldStreamFromFlags(flags, cfg) {
		t.Error("--no-stream フラグが設定されているのに true が返されました")
	}
}

func TestShouldStream_ForceStream(t *testing.T) {
	flags := runFlags{noStream: false, stream: true}
	cfg := &config.Config{Stream: false}
	if !shouldStreamFromFlags(flags, cfg) {
		t.Error("--stream フラグが設定されているのに false が返されました")
	}
}

func TestExitError(t *testing.T) {
	err := &exitError{code: 3, message: "APIエラー"}
	if err.ExitCode() != 3 {
		t.Errorf("ExitCode: got %d, want 3", err.ExitCode())
	}
	if err.Error() != "APIエラー" {
		t.Errorf("Error: got %q, want 'APIエラー'", err.Error())
	}
}

func TestDefaultTimeout(t *testing.T) {
	if config.DefaultTimeout != 30*time.Second {
		t.Errorf("DefaultTimeout: got %v, want 30s", config.DefaultTimeout)
	}
}
