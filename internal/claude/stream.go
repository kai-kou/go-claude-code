package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// StreamHandler はストリーミングレスポンスのチャンクを処理する関数型。
type StreamHandler func(text string) error

// SendStream はストリーミングモードで Claude API にリクエストを送信し、
// チャンクごとに handler を呼び出す。
func (c *Client) SendStream(req Request, handler StreamHandler) error {
	return c.SendStreamCtx(context.Background(), req, handler)
}

// SendStreamCtx はコンテキスト付きストリーミングモードで Claude API にリクエストを送信する。
// ctx がキャンセルされると、リクエストは中断される。
func (c *Client) SendStreamCtx(ctx context.Context, req Request, handler StreamHandler) error {
	req.Stream = true
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("リクエストのシリアライズに失敗しました: %w", err)
	}

	err = c.doStream(ctx, body, handler)
	if err == nil {
		return nil
	}
	if !IsRetryable(err) {
		return err
	}

	for i, delay := range retryDelays {
		_, _ = fmt.Fprintf(c.Logger, "リトライします... (%d回目)\n", i+1)
		time.Sleep(delay)
		err = c.doStream(ctx, body, handler)
		if err == nil {
			return nil
		}
		if !IsRetryable(err) {
			return err
		}
	}

	return err
}

func (c *Client) doStream(ctx context.Context, body []byte, handler StreamHandler) error {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", APIBaseURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("HTTPリクエストの生成に失敗しました: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", APIVersion)
	httpReq.Header.Set("Accept", "text/event-stream")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("ネットワーク接続エラー: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(httpResp.Body)
		return checkHTTPError(httpResp.StatusCode, respBody)
	}

	return parseSSE(httpResp.Body, handler)
}

func parseSSE(r io.Reader, handler StreamHandler) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var event StreamEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return fmt.Errorf("SSEイベントのJSON解析に失敗しました: %w; data=%q", err, data)
		}

		if event.Type == "content_block_delta" && event.Delta.Type == "text_delta" {
			if err := handler(event.Delta.Text); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}
