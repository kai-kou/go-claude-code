package claude

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// LocalClient はローカルの claude CLI コマンドをラップするクライアント。
// ANTHROPIC_API_KEY が未設定の場合のフォールバックとして使用する。
type LocalClient struct {
	// Logger はデバッグログの出力先。デフォルトは io.Discard。
	Logger io.Writer
}

// NewLocalClient は新しい LocalClient を生成する。
func NewLocalClient() *LocalClient {
	return &LocalClient{Logger: io.Discard}
}

// IsLocalClaudeAvailable は claude コマンドが PATH に存在するかを返す。
func IsLocalClaudeAvailable() bool {
	_, err := exec.LookPath("claude")
	return err == nil
}

// Send はローカル claude CLI を使ってリクエストを送信し、レスポンスを返す。
func (c *LocalClient) Send(req Request) (*Response, error) {
	args := buildLocalArgs(req)

	cmd := exec.Command("claude", args...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr := strings.TrimSpace(string(exitErr.Stderr))
			msg := "claude コマンドが失敗しました"
			if stderr != "" {
				msg += ": " + stderr
			}
			return nil, &APIError{Code: exitErr.ExitCode(), Message: msg, Retryable: false}
		}
		return nil, fmt.Errorf("claude コマンドの実行に失敗しました: %w", err)
	}

	text := strings.TrimRight(string(out), "\n")
	return &Response{
		Model:   req.Model,
		Content: []ContentBlock{{Type: "text", Text: text}},
	}, nil
}

// SendStreamCtx はローカル claude CLI を使ってストリーミングレスポンスを送信する。
// ctx がキャンセルされるとプロセスを終了する。
func (c *LocalClient) SendStreamCtx(ctx context.Context, req Request, handler StreamHandler) error {
	args := buildLocalArgs(req)

	cmd := exec.CommandContext(ctx, "claude", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout パイプの作成に失敗しました: %w", err)
	}

	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("claude コマンドの起動に失敗しました: %w", err)
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if err := handler(scanner.Text() + "\n"); err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		_ = cmd.Wait()
		return fmt.Errorf("stdout の読み込みに失敗しました: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("claude コマンドが失敗しました: %w", err)
	}

	return nil
}

// buildLocalArgs は claude CLI への引数リストを生成する。
// 注意: ローカル claude CLI は単一プロンプト形式のため、最後のユーザーメッセージのみを渡す。
// --output-format text を常に付与することで、ストリーミング時も ANSI エスケープや
// Markdown レンダリングを含まないプレーンテキストを取得する。
func buildLocalArgs(req Request) []string {
	args := []string{"--print", "--output-format", "text"}

	if req.System != "" {
		args = append(args, "--system-prompt", req.System)
	}

	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}

	// 最後のユーザーメッセージをプロンプトとして渡す
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			args = append(args, req.Messages[i].Content)
			break
		}
	}

	return args
}
