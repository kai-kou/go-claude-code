package cli

import (
	"os"
	"testing"
	"time"

	"github.com/kai-kou/go-claude-code/internal/config"
)

func TestGetInput_FromArgs(t *testing.T) {
	flagFile = ""
	got, err := getInput([]string{"Hello", "world"})
	if err != nil {
		t.Fatalf("getInput エラー: %v", err)
	}
	if got != "Hello world" {
		t.Errorf("got %q, want %q", got, "Hello world")
	}
}

func TestGetInput_FromFile(t *testing.T) {
	f, err := os.CreateTemp("", "claude-cli-test-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString("ファイルからの入力")
	f.Close()

	flagFile = f.Name()
	defer func() { flagFile = "" }()

	got, err := getInput(nil)
	if err != nil {
		t.Fatalf("getInput エラー: %v", err)
	}
	if got != "ファイルからの入力" {
		t.Errorf("got %q, want %q", got, "ファイルからの入力")
	}
}

func TestGetInput_FileNotFound(t *testing.T) {
	flagFile = "/nonexistent/path/file.txt"
	defer func() { flagFile = "" }()

	_, err := getInput(nil)
	if err == nil {
		t.Error("存在しないファイルでエラーが期待されましたが nil が返されました")
	}
}

func TestResolveSystemPrompt_FromFlag(t *testing.T) {
	flagSystem = "テストプロンプト"
	flagPreset = ""
	defer func() { flagSystem = "" }()

	cfg := &config.Config{SystemPrompt: "設定ファイルのプロンプト"}
	got, err := resolveSystemPrompt(cfg)
	if err != nil {
		t.Fatalf("resolveSystemPrompt エラー: %v", err)
	}
	if got != "テストプロンプト" {
		t.Errorf("got %q, want %q", got, "テストプロンプト")
	}
}

func TestResolveSystemPrompt_FromPreset(t *testing.T) {
	flagSystem = ""
	flagPreset = "translate-ja"
	defer func() { flagPreset = "" }()

	cfg := &config.Config{}
	got, err := resolveSystemPrompt(cfg)
	if err != nil {
		t.Fatalf("resolveSystemPrompt エラー: %v", err)
	}
	if got == "" {
		t.Error("translate-ja プリセットのシステムプロンプトが空です")
	}
}

func TestResolveSystemPrompt_PresetNotFound(t *testing.T) {
	flagSystem = ""
	flagPreset = "nonexistent-preset"
	defer func() { flagPreset = "" }()

	cfg := &config.Config{}
	_, err := resolveSystemPrompt(cfg)
	if err == nil {
		t.Error("存在しないプリセットでエラーが期待されましたが nil が返されました")
	}
}

func TestResolveSystemPrompt_FromConfig(t *testing.T) {
	flagSystem = ""
	flagPreset = ""

	cfg := &config.Config{SystemPrompt: "設定からのプロンプト"}
	got, err := resolveSystemPrompt(cfg)
	if err != nil {
		t.Fatalf("resolveSystemPrompt エラー: %v", err)
	}
	if got != "設定からのプロンプト" {
		t.Errorf("got %q, want %q", got, "設定からのプロンプト")
	}
}

func TestShouldStream_NoStream(t *testing.T) {
	flagNoStream = true
	flagStream = false
	defer func() {
		flagNoStream = false
		flagStream = false
	}()

	cfg := &config.Config{Stream: true}
	if shouldStream(cfg) {
		t.Error("--no-stream フラグが設定されているのに true が返されました")
	}
}

func TestShouldStream_ForceStream(t *testing.T) {
	flagNoStream = false
	flagStream = true
	defer func() {
		flagNoStream = false
		flagStream = false
	}()

	cfg := &config.Config{Stream: false}
	if !shouldStream(cfg) {
		t.Error("--stream フラグが設定されているのに false が返されました")
	}
}

func TestToExitError_APIError(t *testing.T) {
	apiErr := &exitError{code: 3, message: "APIエラー"}
	if apiErr.ExitCode() != 3 {
		t.Errorf("ExitCode: got %d, want 3", apiErr.ExitCode())
	}
	if apiErr.Error() != "APIエラー" {
		t.Errorf("Error: got %q, want 'APIエラー'", apiErr.Error())
	}
}

func TestDefaultTimeout(t *testing.T) {
	if config.DefaultTimeout != 30*time.Second {
		t.Errorf("DefaultTimeout: got %v, want 30s", config.DefaultTimeout)
	}
}
