package claude

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	c := NewClient("test-key", 30*time.Second)
	if c == nil {
		t.Fatal("NewClient が nil を返しました")
	}
	if c.apiKey != "test-key" {
		t.Errorf("apiKey: got %s, want test-key", c.apiKey)
	}
}

func TestSend_Success(t *testing.T) {
	want := Response{
		ID:    "msg_test",
		Type:  "message",
		Role:  "assistant",
		Model: ModelHaiku,
		Content: []ContentBlock{
			{Type: "text", Text: "こんにちは、世界！"},
		},
		Usage: Usage{InputTokens: 10, OutputTokens: 5},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ヘッダー検証
		if r.Header.Get("x-api-key") == "" {
			t.Error("x-api-key ヘッダーが未設定")
		}
		if r.Header.Get("anthropic-version") == "" {
			t.Error("anthropic-version ヘッダーが未設定")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(want)
	}))
	defer srv.Close()

	// テスト用に APIBaseURL を差し替え
	origURL := APIBaseURL
	APIBaseURL = srv.URL
	defer func() { APIBaseURL = origURL }()

	c := NewClient("test-key", 5*time.Second)
	req := Request{
		Model:     ModelHaiku,
		MaxTokens: 1024,
		Messages:  []Message{{Role: "user", Content: "Hello"}},
	}

	resp, err := c.Send(req)
	if err != nil {
		t.Fatalf("Send エラー: %v", err)
	}
	if len(resp.Content) == 0 {
		t.Fatal("レスポンスのコンテンツが空")
	}
	if resp.Content[0].Text != "こんにちは、世界！" {
		t.Errorf("Content: got %s, want こんにちは、世界！", resp.Content[0].Text)
	}
}

func TestSend_Unauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(ErrorResponse{})
	}))
	defer srv.Close()

	origURL := APIBaseURL
	APIBaseURL = srv.URL
	defer func() { APIBaseURL = origURL }()

	c := NewClient("invalid-key", 5*time.Second)
	req := Request{
		Model:     ModelHaiku,
		MaxTokens: 1024,
		Messages:  []Message{{Role: "user", Content: "Hello"}},
	}

	_, err := c.Send(req)
	if err == nil {
		t.Fatal("エラーが期待されましたが nil が返されました")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("*APIError が期待されましたが: %T", err)
	}
	if apiErr.Code != 401 {
		t.Errorf("Code: got %d, want 401", apiErr.Code)
	}
	if IsRetryable(err) {
		t.Error("401エラーはリトライ不可のはずです")
	}
}

func TestSend_RateLimit(t *testing.T) {
	// リトライ遅延をゼロにしてテストを高速化
	origDelays := retryDelays
	retryDelays = []time.Duration{0, 0, 0}
	defer func() { retryDelays = origDelays }()

	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(ErrorResponse{})
	}))
	defer srv.Close()

	origURL := APIBaseURL
	APIBaseURL = srv.URL
	defer func() { APIBaseURL = origURL }()

	c := NewClient("test-key", 5*time.Second)
	req := Request{
		Model:     ModelHaiku,
		MaxTokens: 1024,
		Messages:  []Message{{Role: "user", Content: "Hello"}},
	}

	_, err := c.Send(req)
	if err == nil {
		t.Fatal("エラーが期待されましたが nil が返されました")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("*APIError が期待されましたが: %T", err)
	}
	if apiErr.Code != 429 {
		t.Errorf("Code: got %d, want 429", apiErr.Code)
	}
	// 初回 + 3回リトライ = 4回呼ばれるはず
	if callCount != 4 {
		t.Errorf("callCount: got %d, want 4", callCount)
	}
}

func TestCheckHTTPError(t *testing.T) {
	tests := []struct {
		name      string
		code      int
		retryable bool
	}{
		{"success", 200, false},
		{"unauthorized", 401, false},
		{"rate_limit", 429, true},
		{"overload", 529, true},
		{"server_error", 500, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkHTTPError(tt.code, []byte("{}"))
			if tt.code >= 200 && tt.code < 300 {
				if err != nil {
					t.Errorf("200系でエラーが返されました: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("エラーが期待されましたが nil が返されました")
			}
			if IsRetryable(err) != tt.retryable {
				t.Errorf("Retryable: got %v, want %v", IsRetryable(err), tt.retryable)
			}
		})
	}
}

