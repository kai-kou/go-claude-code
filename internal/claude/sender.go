package claude

import "context"

// Sender は Claude にリクエストを送信できる共通インターフェース。
// *Client（API経由）と *LocalClient（ローカル claude CLI 経由）の両方が実装する。
type Sender interface {
	Send(req Request) (*Response, error)
	SendStreamCtx(ctx context.Context, req Request, handler StreamHandler) error
}
