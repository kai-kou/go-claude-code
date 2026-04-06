package claude

import (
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
		fmt.Fprint(w, sseData)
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
