package main

import "github.com/kai-kou/go-claude-code/internal/cli"

// ビルド時に ldflags で埋め込まれるバージョン情報。
// 例: -ldflags="-X main.version=v1.0.0 -X main.commit=abc1234 -X main.buildDate=2026-04-11"
var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	cli.Version = version
	cli.Commit = commit
	cli.BuildDate = buildDate
	cli.Execute()
}
