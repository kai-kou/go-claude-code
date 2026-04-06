package config

import (
	"os"
	"testing"
)

func TestLoad_WithEnvAPIKey(t *testing.T) {
	os.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	defer os.Unsetenv("ANTHROPIC_API_KEY")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load エラー: %v", err)
	}
	if cfg.APIKey != "sk-ant-test" {
		t.Errorf("APIKey: got %q, want %q", cfg.APIKey, "sk-ant-test")
	}
}

func TestLoad_Defaults(t *testing.T) {
	os.Unsetenv("ANTHROPIC_API_KEY")
	os.Unsetenv("CLAUDE_SYSTEM_PROMPT")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load エラー: %v", err)
	}
	if cfg.MaxTokens != DefaultMaxTokens {
		t.Errorf("MaxTokens: got %d, want %d", cfg.MaxTokens, DefaultMaxTokens)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("Timeout: got %v, want %v", cfg.Timeout, DefaultTimeout)
	}
	if !cfg.Stream {
		t.Error("Stream デフォルトは true のはずです")
	}
}

func TestLoad_WithEnvSystemPrompt(t *testing.T) {
	os.Setenv("CLAUDE_SYSTEM_PROMPT", "テストプロンプト")
	defer os.Unsetenv("CLAUDE_SYSTEM_PROMPT")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load エラー: %v", err)
	}
	if cfg.SystemPrompt != "テストプロンプト" {
		t.Errorf("SystemPrompt: got %q, want %q", cfg.SystemPrompt, "テストプロンプト")
	}
}

func TestConfigDir(t *testing.T) {
	dir, err := configDir()
	if err != nil {
		t.Fatalf("configDir エラー: %v", err)
	}
	if dir == "" {
		t.Error("configDir が空文字を返しました")
	}
	// ディレクトリが存在することを確認
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Errorf("設定ディレクトリが作成されていません: %s", dir)
	}
}

func TestGetAll(t *testing.T) {
	all, err := GetAll()
	if err != nil {
		t.Fatalf("GetAll エラー: %v", err)
	}
	if _, ok := all["max_tokens"]; !ok {
		t.Error("GetAll に max_tokens が含まれていません")
	}
	if _, ok := all["stream"]; !ok {
		t.Error("GetAll に stream が含まれていません")
	}
}
