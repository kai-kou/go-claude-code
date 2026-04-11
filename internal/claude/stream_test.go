package claude

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSendStream_Success(t *testing.T) {
	sseData := strings.Join([]string{
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"こんにちは"}}`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"、世界！"}}`,
		`data: [DONE]`,
		"",
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, sseData)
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

	var got string
	err := c.SendStream(req, func(text string) error {
		got += text
		return nil
	})
	if err != nil {
		t.Fatalf("SendStream エラー: %v", err)
	}
	if got != "こんにちは、世界！" {
		t.Errorf("got %q, want %q", got, "こんにちは、世界！")
	}
}

func TestSendStream_RetryOnRateLimit(t *testing.T) {
	// リトライ遅延をゼロにする
	origDelays := retryDelays
	retryDelays = []time.Duration{0, 0, 0}
	defer func() { retryDelays = origDelays }()

	callCount := 0
	sseData := strings.Join([]string{
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"OK"}}`,
		`data: [DONE]`,
		"",
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount < 3 {
			// 最初の2回は 429 を返す
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, sseData)
	}))
	defer srv.Close()

	origURL := APIBaseURL
	APIBaseURL = srv.URL
	defer func() { APIBaseURL = origURL }()

	c := NewClient("test-key", 5*time.Second)
	req := Request{Model: ModelHaiku, MaxTokens: 1024, Messages: []Message{{Role: "user", Content: "Hello"}}}

	var got string
	err := c.SendStream(req, func(text string) error {
		got += text
		return nil
	})
	if err != nil {
		t.Fatalf("SendStream エラー: %v", err)
	}
	if got != "OK" {
		t.Errorf("got %q, want %q", got, "OK")
	}
	if callCount != 3 {
		t.Errorf("callCount: got %d, want 3", callCount)
	}
}

func TestSendStream_NonRetryableError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	origURL := APIBaseURL
	APIBaseURL = srv.URL
	defer func() { APIBaseURL = origURL }()

	c := NewClient("bad-key", 5*time.Second)
	req := Request{Model: ModelHaiku, MaxTokens: 1024, Messages: []Message{{Role: "user", Content: "Hello"}}}

	err := c.SendStream(req, func(text string) error { return nil })
	if err == nil {
		t.Fatal("401エラーでエラーが期待されましたが nil が返されました")
	}
	if IsRetryable(err) {
		t.Error("401エラーはリトライ不可のはずです")
	}
}

func TestSendStreamCtx_Canceled(t *testing.T) {
	// コンテキストがキャンセルされた場合、ストリーミングが中断されること。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// リクエストのコンテキストが切れるまでブロック
		<-r.Context().Done()
	}))
	defer srv.Close()

	origURL := APIBaseURL
	APIBaseURL = srv.URL
	defer func() { APIBaseURL = origURL }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 即座にキャンセル

	c := NewClient("test-key", 5*time.Second)
	req := Request{Model: ModelHaiku, MaxTokens: 1024, Messages: []Message{{Role: "user", Content: "Hello"}}}

	err := c.SendStreamCtx(ctx, req, func(text string) error { return nil })
	if err == nil {
		t.Fatal("コンテキストキャンセル時にエラーが期待されましたが nil が返されました")
	}
}

func TestParseSSE(t *testing.T) {
	sseData := `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":" World"}}
data: [DONE]
`
	var got string
	err := parseSSE(strings.NewReader(sseData), func(text string) error {
		got += text
		return nil
	})
	if err != nil {
		t.Fatalf("parseSSE エラー: %v", err)
	}
	if got != "Hello World" {
		t.Errorf("got %q, want %q", got, "Hello World")
	}
}
