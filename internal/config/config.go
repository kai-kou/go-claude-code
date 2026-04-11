package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

const (
	DefaultMaxTokens = 1024
	DefaultTimeout   = 30 * time.Second
	DefaultStream    = true
)

// Config はアプリケーション設定を保持する。
type Config struct {
	APIKey       string        `mapstructure:"api_key"`
	SystemPrompt string        `mapstructure:"system_prompt"`
	MaxTokens    int           `mapstructure:"max_tokens"`
	Stream       bool          `mapstructure:"stream"`
	Timeout      time.Duration `mapstructure:"timeout"`
}

// Load は設定ファイル・環境変数から設定を読み込む。
func Load() (*Config, error) {
	v := viper.New()

	// デフォルト値
	v.SetDefault("max_tokens", DefaultMaxTokens)
	v.SetDefault("stream", DefaultStream)
	v.SetDefault("timeout", DefaultTimeout)

	// 設定ファイル
	configDir, err := configDir()
	if err == nil {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(configDir)
		_ = v.ReadInConfig() // ファイルが存在しなくても無視
	}

	// 環境変数
	v.SetEnvPrefix("")
	_ = v.BindEnv("api_key", "ANTHROPIC_API_KEY")
	_ = v.BindEnv("system_prompt", "CLAUDE_SYSTEM_PROMPT")

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("設定の読み込みに失敗しました: %w", err)
	}

	return cfg, nil
}

// Set は指定キーに値を設定し、設定ファイルへ保存する。
func Set(key, value string) error {
	v := viper.New()
	dir, err := configDir()
	if err != nil {
		return err
	}
	cfgFile := filepath.Join(dir, "config.yaml")

	v.SetConfigFile(cfgFile)
	_ = v.ReadInConfig()

	if key == "api_key" {
		fmt.Fprintln(os.Stderr, "警告: APIキーを設定ファイルに保存するのは非推奨です。環境変数 ANTHROPIC_API_KEY の使用を推奨します。")
	}

	v.Set(key, value)
	return v.WriteConfigAs(cfgFile)
}

// Get は指定キーの値を返す。
func Get(key string) (string, error) {
	v := viper.New()
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	v.SetConfigFile(filepath.Join(dir, "config.yaml"))
	_ = v.ReadInConfig()
	_ = v.BindEnv("api_key", "ANTHROPIC_API_KEY")
	_ = v.BindEnv("system_prompt", "CLAUDE_SYSTEM_PROMPT")

	val := v.GetString(key)
	return val, nil
}

// GetAll は全設定を文字列マップで返す。
func GetAll() (map[string]interface{}, error) {
	v := viper.New()
	v.SetDefault("max_tokens", DefaultMaxTokens)
	v.SetDefault("stream", DefaultStream)
	v.SetDefault("timeout", DefaultTimeout)

	dir, err := configDir()
	if err == nil {
		v.SetConfigFile(filepath.Join(dir, "config.yaml"))
		_ = v.ReadInConfig()
	}
	_ = v.BindEnv("api_key", "ANTHROPIC_API_KEY")
	_ = v.BindEnv("system_prompt", "CLAUDE_SYSTEM_PROMPT")

	return v.AllSettings(), nil
}

func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("ホームディレクトリの取得に失敗しました: %w", err)
	}
	dir := filepath.Join(home, ".claude-cli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("設定ディレクトリの作成に失敗しました: %w", err)
	}
	return dir, nil
}
