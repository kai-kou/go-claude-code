package claude

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client は Claude API クライアントを表す。
type Client struct {
	apiKey     string
	httpClient *http.Client
	// Logger はリトライログの出力先。デフォルトは io.Discard。
	Logger io.Writer
}

// NewClient は新しい Claude API クライアントを生成する。
func NewClient(apiKey string, timeout time.Duration) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		Logger: io.Discard,
	}
}

// retryDelays はリトライ間隔。テストで上書き可能。
var retryDelays = []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second}

// Send はテキストを Claude API に送信し、レスポンスを返す。リトライ可能なエラーはリトライ。
func (c *Client) Send(req Request) (*Response, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("リクエストのシリアライズに失敗しました: %w", err)
	}

	resp, err := c.doRequest(body)
	if err == nil {
		return resp, nil
	}
	if !IsRetryable(err) {
		return nil, err
	}

	for i, delay := range retryDelays {
		_, _ = fmt.Fprintf(c.Logger, "リトライします... (%d回目)\n", i+1)
		time.Sleep(delay)
		resp, err = c.doRequest(body)
		if err == nil {
			return resp, nil
		}
		if !IsRetryable(err) {
			return nil, err
		}
	}

	return nil, err
}

func (c *Client) doRequest(body []byte) (*Response, error) {
	httpReq, err := http.NewRequest("POST", APIBaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("HTTPリクエストの生成に失敗しました: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", APIVersion)

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ネットワーク接続エラー: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("レスポンスの読み込みに失敗しました: %w", err)
	}

	if err := checkHTTPError(httpResp.StatusCode, respBody); err != nil {
		return nil, err
	}

	var apiResp Response
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("レスポンスのパースに失敗しました: %w", err)
	}

	return &apiResp, nil
}

func checkHTTPError(statusCode int, body []byte) error {
	if statusCode >= 200 && statusCode < 300 {
		return nil
	}

	var errResp ErrorResponse
	_ = json.Unmarshal(body, &errResp)

	switch statusCode {
	case 401:
		return &APIError{Code: statusCode, Message: "APIキーが無効です。ANTHROPIC_API_KEY を確認してください。", Retryable: false}
	case 429:
		return &APIError{Code: statusCode, Message: "レート制限に達しました。リトライします...", Retryable: true}
	case 529:
		return &APIError{Code: statusCode, Message: "Claudeサーバーが過負荷状態です。リトライします...", Retryable: true}
	default:
		if statusCode >= 500 {
			msg := "Claudeサーバーエラー"
			if errResp.Error.Message != "" {
				msg = errResp.Error.Message
			}
			return &APIError{Code: statusCode, Message: msg, Retryable: false}
		}
		msg := fmt.Sprintf("APIエラー (HTTP %d)", statusCode)
		if errResp.Error.Message != "" {
			msg = errResp.Error.Message
		}
		return &APIError{Code: statusCode, Message: msg, Retryable: false}
	}
}

// APIError は Claude API エラーを表す。
type APIError struct {
	Code      int
	Message   string
	Retryable bool
}

func (e *APIError) Error() string {
	return e.Message
}

// IsRetryable はリトライ可能なエラーかを返す。
func IsRetryable(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.Retryable
	}
	return false
}
