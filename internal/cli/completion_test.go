package cli

import (
	"strings"
	"testing"
)

func TestCompletion_Bash(t *testing.T) {
	stdout, _, err := executeCmd(t, "completion", "bash")
	if err != nil {
		t.Fatalf("completion bash エラー: %v", err)
	}
	if !strings.Contains(stdout, "bash") {
		t.Errorf("bash 補完スクリプトが含まれていません: %q", stdout[:min(200, len(stdout))])
	}
}

func TestCompletion_Zsh(t *testing.T) {
	stdout, _, err := executeCmd(t, "completion", "zsh")
	if err != nil {
		t.Fatalf("completion zsh エラー: %v", err)
	}
	if len(stdout) == 0 {
		t.Error("zsh 補完スクリプトが空です")
	}
}

func TestCompletion_Fish(t *testing.T) {
	stdout, _, err := executeCmd(t, "completion", "fish")
	if err != nil {
		t.Fatalf("completion fish エラー: %v", err)
	}
	if len(stdout) == 0 {
		t.Error("fish 補完スクリプトが空です")
	}
}

func TestCompletion_PowerShell(t *testing.T) {
	stdout, _, err := executeCmd(t, "completion", "powershell")
	if err != nil {
		t.Fatalf("completion powershell エラー: %v", err)
	}
	if len(stdout) == 0 {
		t.Error("powershell 補完スクリプトが空です")
	}
}

func TestCompletion_NoArgs(t *testing.T) {
	_, _, err := executeCmd(t, "completion")
	if err == nil {
		t.Fatal("引数なしでエラーが期待されましたが nil が返されました")
	}
}

func TestCompletion_InvalidShell(t *testing.T) {
	_, _, err := executeCmd(t, "completion", "unknown-shell")
	if err == nil {
		t.Fatal("不明なシェルでエラーが期待されましたが nil が返されました")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
