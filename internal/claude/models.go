package claude

const (
	ModelHaiku = "claude-haiku-4-5-20251001"
	APIVersion = "2023-06-01"
)

// APIBaseURL はテストで上書きできるよう var にしている。
var APIBaseURL = "https://api.anthropic.com/v1/messages"

// Message は Claude API のメッセージを表す。
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Request は Claude Messages API へのリクエストを表す。
type Request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system,omitempty"`
	Messages  []Message `json:"messages"`
	Stream    bool      `json:"stream,omitempty"`
}

// ContentBlock は API レスポンス内のコンテンツブロックを表す。
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Usage はトークン使用量を表す。
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Response は Claude Messages API からのレスポンスを表す。
type Response struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
	Model   string         `json:"model"`
	Usage   Usage          `json:"usage"`
}

// ErrorResponse は API エラーレスポンスを表す。
type ErrorResponse struct {
	Type  string `json:"type"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// StreamEvent は SSE ストリームイベントを表す。
type StreamEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index"`
	Delta struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta"`
}
