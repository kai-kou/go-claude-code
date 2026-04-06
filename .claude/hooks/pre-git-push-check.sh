#!/bin/bash
# PreToolUse hook: git push origin main のダイレクト push ブロック（ハードコンストレイント）
#
# Bash ツールで git push が実行される前に自動チェック。
# main ブランチへの直接 push を物理的にブロックする。
# 許可されるブランチ: claude/*, feat/*, fix/*, docs/*

input=$(cat)

# Bash ツール以外はスキップ
tool_name=$(echo "$input" | jq -r '.tool_name // ""')
if [ "$tool_name" != "Bash" ]; then exit 0; fi

# コマンドを取得
command=$(echo "$input" | jq -r '.tool_input.command // ""')

# git push コマンドでなければスキップ
if ! echo "$command" | grep -qE '(^|[;&|]\s*)git\s+push(\s|$)'; then exit 0; fi

# main/master への直接 push パターンを検出
if echo "$command" | grep -qE '(^|\s)(main|master)(\s|$)' || \
   echo "$command" | grep -qE ':(main|master)(\s|$)'; then
  jq -n \
    '{"systemMessage": "[pre-git-push-check] ❌ main/master への直接 push をブロックしました。\n\nルール: main/master ブランチへの直接 push は禁止されています（PR 経由のみ）。\n\n許可されているブランチへの push 例:\n  git push -u origin claude/feature-abc\n  git push -u origin feat/new-feature\n  git push -u origin fix/bug-fix\n  git push -u origin docs/update\n\nPR 経由でマージしてください。"}'
  exit 2
fi

# ブランチ名未指定の場合: 現在のブランチが main/master なら push をブロック
if echo "$command" | grep -qE '^git\s+push(\s+-[^ ]+)*(\s+[A-Za-z0-9._/-]+)?\s*$'; then
  current_branch=$(git branch --show-current 2>/dev/null || echo "")
  if [ "$current_branch" = "main" ] || [ "$current_branch" = "master" ]; then
    jq -n \
      '{"systemMessage": "[pre-git-push-check] ❌ main/master への直接 push をブロックしました。\n\nルール: main/master ブランチへの直接 push は禁止されています（PR 経由のみ）。\n\nPR 経由でマージしてください。"}'
    exit 2
  fi
fi

exit 0
