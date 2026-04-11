package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kai-kou/go-claude-code/internal/claude"
	"github.com/kai-kou/go-claude-code/internal/output"
)

// mockAPIResponse はモック API レスポンスを返すハンドラーを生成する。
func mockAPIResponse(t *testing.T, text string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		// 必須ヘッダーの検証
		if r.Header.Get("x-api-key") == "" {
			t.Error("x-api-key ヘッダーが未設定")
		}
		if r.Header.Get("anthropic-version") == "" {
			t.Error("anthropic-version ヘッダーが未設定")
		}
		w.Header().Set("Content-Type", "application/json")
		resp := claude.Response{
			ID:    "msg_test",
			Type:  "message",
			Model: claude.ModelHaiku,
			Content: []claude.ContentBlock{
				{Type: "text", Text: text},
			},
			Usage: claude.Usage{InputTokens: 10, OutputTokens: 5},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}
}

// setupMockServer はモック API サーバーをセットアップし、テスト後にクリーンアップする。
func setupMockServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	origURL := claude.APIBaseURL
	claude.APIBaseURL = srv.URL
	t.Cleanup(func() {
		srv.Close()
		claude.APIBaseURL = origURL
	})
	return srv
}

// withAPIKey はテスト用に環境変数を設定し、テスト後に復元する。
func withAPIKey(t *testing.T, key string) {
	t.Helper()
	orig := os.Getenv("ANTHROPIC_API_KEY")
	_ = os.Setenv("ANTHROPIC_API_KEY", key)
	t.Cleanup(func() {
		if orig == "" {
			_ = os.Unsetenv("ANTHROPIC_API_KEY")
		} else {
			_ = os.Setenv("ANTHROPIC_API_KEY", orig)
		}
	})
}

// executeCmd は新しいコマンドインスタンスを生成して実行し、stdout/stderr を返す。
func executeCmd(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	cmd := NewRootCmd(&outBuf, &errBuf)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return outBuf.String(), errBuf.String(), err
}

// --- テストケース ---

func TestIntegration_SimpleText(t *testing.T) {
	withAPIKey(t, "sk-ant-test")
	setupMockServer(t, mockAPIResponse(t, "こんにちは、世界！"))

	stdout, _, err := executeCmd(t, "--no-stream", "Hello, world!")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if !strings.Contains(stdout, "こんにちは、世界！") {
		t.Errorf("期待される出力が含まれていません。got: %q", stdout)
	}
}

func TestIntegration_WithSystemFlag(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	var capturedReq claude.Request
	setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&capturedReq)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(claude.Response{
			Content: []claude.ContentBlock{{Type: "text", Text: "translated"}},
		})
	})

	_, _, err := executeCmd(t, "--no-stream", "--system", "テスト用プロンプト", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if capturedReq.System != "テスト用プロンプト" {
		t.Errorf("System: got %q, want %q", capturedReq.System, "テスト用プロンプト")
	}
}

func TestIntegration_WithPreset(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	var capturedReq claude.Request
	setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&capturedReq)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(claude.Response{
			Content: []claude.ContentBlock{{Type: "text", Text: "翻訳結果"}},
		})
	})

	_, _, err := executeCmd(t, "--no-stream", "--preset", "translate-ja", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if capturedReq.System == "" {
		t.Error("プリセット使用時にシステムプロンプトが空です")
	}
}

func TestIntegration_JSONOutput(t *testing.T) {
	withAPIKey(t, "sk-ant-test")
	setupMockServer(t, mockAPIResponse(t, "test response"))

	stdout, _, err := executeCmd(t, "--json", "--no-stream", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}

	var result output.JSONOutput
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("JSON パースエラー: %v\nout: %s", err, stdout)
	}
	if result.Content != "test response" {
		t.Errorf("Content: got %q, want %q", result.Content, "test response")
	}
	if result.Model == "" {
		t.Error("Model フィールドが空です")
	}
}

func TestIntegration_NoAPIKey(t *testing.T) {
	_ = os.Unsetenv("ANTHROPIC_API_KEY")
	t.Cleanup(func() { _ = os.Unsetenv("ANTHROPIC_API_KEY") })

	// ローカル claude も利用できない状態にする
	origPath := os.Getenv("PATH")
	_ = os.Setenv("PATH", t.TempDir())
	t.Cleanup(func() { _ = os.Setenv("PATH", origPath) })

	_, _, err := executeCmd(t, "Hello")
	if err == nil {
		t.Fatal("APIキー未設定でエラーが期待されましたが nil が返されました")
	}
	exitErr, ok := err.(interface{ ExitCode() int })
	if !ok {
		t.Fatalf("exitError インターフェースが期待されましたが: %T", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Errorf("ExitCode: got %d, want 2", exitErr.ExitCode())
	}
}

// setupFakeLocalClaude は偽の claude スクリプトを作成し PATH に追加する。
func setupFakeLocalClaude(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "claude")
	if err := os.WriteFile(scriptPath, []byte("#!/bin/sh\n"+script+"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	origPath := os.Getenv("PATH")
	_ = os.Setenv("PATH", dir+":"+origPath)
	t.Cleanup(func() { _ = os.Setenv("PATH", origPath) })
}

func TestIntegration_LocalClaude_FallbackSuccess(t *testing.T) {
	orig, exists := os.LookupEnv("ANTHROPIC_API_KEY")
	_ = os.Unsetenv("ANTHROPIC_API_KEY")
	t.Cleanup(func() {
		if exists {
			_ = os.Setenv("ANTHROPIC_API_KEY", orig)
		} else {
			_ = os.Unsetenv("ANTHROPIC_API_KEY")
		}
	})

	setupFakeLocalClaude(t, "echo 'ローカルclaudeの応答'")

	stdout, _, err := executeCmd(t, "--no-stream", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if !strings.Contains(stdout, "ローカルclaudeの応答") {
		t.Errorf("期待される出力が含まれていません。got: %q", stdout)
	}
}

func TestIntegration_LocalClaude_Streaming(t *testing.T) {
	orig, exists := os.LookupEnv("ANTHROPIC_API_KEY")
	_ = os.Unsetenv("ANTHROPIC_API_KEY")
	t.Cleanup(func() {
		if exists {
			_ = os.Setenv("ANTHROPIC_API_KEY", orig)
		} else {
			_ = os.Unsetenv("ANTHROPIC_API_KEY")
		}
	})

	setupFakeLocalClaude(t, "printf 'ストリーミング\\n応答\\n'")

	stdout, _, err := executeCmd(t, "--stream", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if !strings.Contains(stdout, "ストリーミング") || !strings.Contains(stdout, "応答") {
		t.Errorf("ストリーミング出力が含まれていません。got: %q", stdout)
	}
}

func TestIntegration_LocalClaude_Verbose(t *testing.T) {
	orig, exists := os.LookupEnv("ANTHROPIC_API_KEY")
	_ = os.Unsetenv("ANTHROPIC_API_KEY")
	t.Cleanup(func() {
		if exists {
			_ = os.Setenv("ANTHROPIC_API_KEY", orig)
		} else {
			_ = os.Unsetenv("ANTHROPIC_API_KEY")
		}
	})

	setupFakeLocalClaude(t, "echo 'response'")

	_, stderr, err := executeCmd(t, "--no-stream", "--verbose", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if !strings.Contains(stderr, "ローカル claude コマンドを使用します") {
		t.Errorf("verbose ログが stderr に含まれていません: %q", stderr)
	}
}

func TestIntegration_EmptyInput(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	_, _, err := executeCmd(t /* 引数なし */)
	if err == nil {
		t.Fatal("入力なしでエラーが期待されましたが nil が返されました")
	}
	exitErr, ok := err.(interface{ ExitCode() int })
	if !ok {
		t.Fatalf("exitError インターフェースが期待されましたが: %T", err)
	}
	if exitErr.ExitCode() != 1 {
		t.Errorf("ExitCode: got %d, want 1", exitErr.ExitCode())
	}
}

func TestIntegration_InvalidPreset(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	_, _, err := executeCmd(t, "--preset", "nonexistent", "Hello")
	if err == nil {
		t.Fatal("不正プリセットでエラーが期待されましたが nil が返されました")
	}
	exitErr, ok := err.(interface{ ExitCode() int })
	if !ok {
		t.Fatalf("exitError インターフェースが期待されましたが: %T", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Errorf("ExitCode: got %d, want 2", exitErr.ExitCode())
	}
}

func TestIntegration_InputFromFile(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	dir := t.TempDir()
	f, err := os.CreateTemp(dir, "input-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("ファイルからの入力テキスト")
	_ = f.Close()

	var reqBuf claude.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&reqBuf)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(claude.Response{
			Content: []claude.ContentBlock{{Type: "text", Text: "応答"}},
		})
	}))
	defer srv.Close()
	origURL := claude.APIBaseURL
	claude.APIBaseURL = srv.URL
	defer func() { claude.APIBaseURL = origURL }()

	_, _, err = executeCmd(t, "--no-stream", "--file", f.Name())
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if reqBuf.Messages[0].Content != "ファイルからの入力テキスト" {
		t.Errorf("Message content: got %q, want %q", reqBuf.Messages[0].Content, "ファイルからの入力テキスト")
	}
}

func TestIntegration_MaxTokens(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	var capturedReq claude.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&capturedReq)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(claude.Response{
			Content: []claude.ContentBlock{{Type: "text", Text: "応答"}},
		})
	}))
	defer srv.Close()
	origURL := claude.APIBaseURL
	claude.APIBaseURL = srv.URL
	defer func() { claude.APIBaseURL = origURL }()

	_, _, err := executeCmd(t, "--no-stream", "--max-tokens", "512", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if capturedReq.MaxTokens != 512 {
		t.Errorf("MaxTokens: got %d, want 512", capturedReq.MaxTokens)
	}
}

func TestIntegration_APIError(t *testing.T) {
	withAPIKey(t, "sk-ant-invalid")
	setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(claude.ErrorResponse{})
	})

	_, _, err := executeCmd(t, "--no-stream", "Hello")
	if err == nil {
		t.Fatal("APIエラーでエラーが期待されましたが nil が返されました")
	}
	exitErr, ok := err.(interface{ ExitCode() int })
	if !ok {
		t.Fatalf("exitError インターフェースが期待されましたが: %T", err)
	}
	if exitErr.ExitCode() != 3 {
		t.Errorf("ExitCode: got %d, want 3", exitErr.ExitCode())
	}
}

func TestIntegration_VerboseFlag(t *testing.T) {
	withAPIKey(t, "sk-ant-test")
	setupMockServer(t, mockAPIResponse(t, "応答"))

	_, stderr, err := executeCmd(t, "--no-stream", "--verbose", "Hello")
	if err != nil {
		t.Fatalf("Execute エラー: %v", err)
	}
	if !strings.Contains(stderr, "[verbose]") {
		t.Errorf("verbose 出力が stderr に含まれていません: %q", stderr)
	}
}

func TestIntegration_Version(t *testing.T) {
	stdout, _, err := executeCmd(t, "version")
	if err != nil {
		t.Fatalf("version コマンドエラー: %v", err)
	}
	if !strings.Contains(stdout, "claude-cli") {
		t.Errorf("バージョン情報に 'claude-cli' が含まれていません: %q", stdout)
	}
}

func TestIntegration_ConfigList(t *testing.T) {
	stdout, _, err := executeCmd(t, "config", "list")
	if err != nil {
		t.Fatalf("config list エラー: %v", err)
	}
	if !strings.Contains(stdout, "max_tokens") {
		t.Errorf("max_tokens が含まれていません: %q", stdout)
	}
}

func TestIntegration_ConfigSetGet(t *testing.T) {
	// 一時ディレクトリを HOME に設定してテストを隔離
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	_ = os.Setenv("HOME", dir)
	t.Cleanup(func() { _ = os.Setenv("HOME", origHome) })

	_, _, err := executeCmd(t, "config", "set", "system_prompt", "テストプロンプト")
	if err != nil {
		t.Fatalf("config set エラー: %v", err)
	}

	stdout, _, err := executeCmd(t, "config", "get", "system_prompt")
	if err != nil {
		t.Fatalf("config get エラー: %v", err)
	}
	if !strings.Contains(stdout, "テストプロンプト") {
		t.Errorf("設定値が取得できていません: %q", stdout)
	}
}

func TestIntegration_Streaming(t *testing.T) {
	withAPIKey(t, "sk-ant-test")

	sseResponse := strings.Join([]string{
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"ストリーミング"}}`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"応答"}}`,
		`data: [DONE]`,
		"",
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(sseResponse))
	}))
	defer srv.Close()
	origURL := claude.APIBaseURL
	claude.APIBaseURL = srv.URL
	defer func() { claude.APIBaseURL = origURL }()

	stdout, _, err := executeCmd(t, "--stream", "Hello")
	if err != nil {
		t.Fatalf("ストリーミング Execute エラー: %v", err)
	}
	if !strings.Contains(stdout, "ストリーミング応答") {
		t.Errorf("ストリーミング出力が含まれていません: %q", stdout)
	}
}
