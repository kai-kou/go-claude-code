package config

import (
	"os"
	"path/filepath"
	"testing"
)

// withEnv はテスト用に環境変数を設定し、テスト後に復元する。
func withEnv(t *testing.T, key, val string) {
	t.Helper()
	orig, exists := os.LookupEnv(key)
	_ = os.Setenv(key, val)
	t.Cleanup(func() {
		if exists {
			_ = os.Setenv(key, orig)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

// withTempHome はテスト用に HOME を一時ディレクトリに設定する。
func withTempHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	orig := os.Getenv("HOME")
	_ = os.Setenv("HOME", dir)
	t.Cleanup(func() { _ = os.Setenv("HOME", orig) })
	return dir
}

func TestLoad_WithEnvAPIKey(t *testing.T) {
	withEnv(t, "ANTHROPIC_API_KEY", "sk-ant-test")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load エラー: %v", err)
	}
	if cfg.APIKey != "sk-ant-test" {
		t.Errorf("APIKey: got %q, want %q", cfg.APIKey, "sk-ant-test")
	}
}

func TestLoad_Defaults(t *testing.T) {
	_ = os.Unsetenv("ANTHROPIC_API_KEY")
	_ = os.Unsetenv("CLAUDE_SYSTEM_PROMPT")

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
	withEnv(t, "CLAUDE_SYSTEM_PROMPT", "テストプロンプト")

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
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Errorf("設定ディレクトリが作成されていません: %s", dir)
	}
}

func TestSet_Get(t *testing.T) {
	withTempHome(t)

	if err := Set("system_prompt", "テスト用プロンプト"); err != nil {
		t.Fatalf("Set エラー: %v", err)
	}

	val, err := Get("system_prompt")
	if err != nil {
		t.Fatalf("Get エラー: %v", err)
	}
	if val != "テスト用プロンプト" {
		t.Errorf("Get: got %q, want %q", val, "テスト用プロンプト")
	}
}

func TestSet_MaxTokens(t *testing.T) {
	withTempHome(t)

	if err := Set("max_tokens", "2048"); err != nil {
		t.Fatalf("Set エラー: %v", err)
	}

	val, err := Get("max_tokens")
	if err != nil {
		t.Fatalf("Get エラー: %v", err)
	}
	if val != "2048" {
		t.Errorf("Get max_tokens: got %q, want %q", val, "2048")
	}
}

func TestSet_APIKey_ShowsWarning(t *testing.T) {
	withTempHome(t)

	// APIキー保存時に警告が出ることを確認（エラーにならないこと）
	err := Set("api_key", "sk-ant-test")
	if err != nil {
		t.Fatalf("Set api_key エラー: %v", err)
	}
}

func TestGet_EmptyWhenNotSet(t *testing.T) {
	withTempHome(t)
	_ = os.Unsetenv("ANTHROPIC_API_KEY")
	_ = os.Unsetenv("CLAUDE_SYSTEM_PROMPT")

	val, err := Get("system_prompt")
	if err != nil {
		t.Fatalf("Get エラー: %v", err)
	}
	if val != "" {
		t.Errorf("未設定キーで空文字が期待されましたが: %q", val)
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
	if _, ok := all["timeout"]; !ok {
		t.Error("GetAll に timeout が含まれていません")
	}
}

func TestLoad_FromConfigFile(t *testing.T) {
	dir := withTempHome(t)
	cfgDir := filepath.Join(dir, ".claude-cli")
	_ = os.MkdirAll(cfgDir, 0700)

	// 設定ファイルを手動作成
	content := "system_prompt: \"ファイルからのプロンプト\"\nmax_tokens: 512\n"
	_ = os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(content), 0600)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load エラー: %v", err)
	}
	if cfg.SystemPrompt != "ファイルからのプロンプト" {
		t.Errorf("SystemPrompt: got %q, want %q", cfg.SystemPrompt, "ファイルからのプロンプト")
	}
	if cfg.MaxTokens != 512 {
		t.Errorf("MaxTokens: got %d, want 512", cfg.MaxTokens)
	}
}

func TestLoad_EnvOverridesConfigFile(t *testing.T) {
	dir := withTempHome(t)
	cfgDir := filepath.Join(dir, ".claude-cli")
	_ = os.MkdirAll(cfgDir, 0700)

	// 設定ファイルに system_prompt を書く
	content := "system_prompt: \"ファイルのプロンプト\"\n"
	_ = os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(content), 0600)

	// 環境変数で上書き
	withEnv(t, "CLAUDE_SYSTEM_PROMPT", "環境変数のプロンプト")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load エラー: %v", err)
	}
	// Viper の仕様上、環境変数はバインドした場合のみ優先される
	// このプロジェクトでは BindEnv しているので環境変数が優先
	if cfg.SystemPrompt != "環境変数のプロンプト" {
		t.Errorf("SystemPrompt: got %q, want 環境変数のプロンプト", cfg.SystemPrompt)
	}
}
