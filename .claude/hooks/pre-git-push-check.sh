#!/bin/bash
set -euo pipefail
# PreToolUse hook: git push / gh pr create の保護チェック
#
# 1. main/master への直接 push をブロック
# 2. gh pr create 前に未コミット・未 push の変更がないかチェック
# 許可される push ブランチ: claude/*, feat/*, fix/*, docs/*

input=$(cat)

# jq が未インストールの場合は安全側（ブロック）に倒す
if ! command -v jq &>/dev/null; then
  jq_parse() { echo ""; }
else
  jq_parse() { echo "$1" | jq -r "$2" 2>/dev/null || echo ""; }
fi

# Bash ツール以外はスキップ
tool_name=$(jq_parse "$input" '.tool_name // ""')
if [ "$tool_name" != "Bash" ]; then exit 0; fi

# コマンドを取得（取得失敗時は空文字 → チェックをスキップ）
command=$(jq_parse "$input" '.tool_input.command // ""')

# ── git push チェック ──────────────────────────────────────────────────────
if echo "$command" | grep -qE '(^|[;&|]\s*)git\s+push(\s|$)'; then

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
fi

# ── gh pr create チェック ─────────────────────────────────────────────────
if echo "$command" | grep -qE '(^|[;&|]\s*)gh\s+pr\s+create(\s|$)'; then
  repo_root=$(git rev-parse --show-toplevel 2>/dev/null || echo ".")
  messages=()

  # 未ステージの変更
  if ! git -C "$repo_root" diff --quiet 2>/dev/null; then
    messages+=("未ステージの変更があります（git add してください）")
  fi
  # ステージ済み未コミット
  if ! git -C "$repo_root" diff --cached --quiet 2>/dev/null; then
    messages+=("ステージ済みの未コミット変更があります（git commit してください）")
  fi
  # 未追跡ファイル
  untracked=$(git -C "$repo_root" ls-files --others --exclude-standard 2>/dev/null || true)
  if [ -n "$untracked" ]; then
    messages+=("未追跡ファイルがあります: ${untracked}")
  fi
  # 未 push コミット
  branch=$(git -C "$repo_root" branch --show-current 2>/dev/null || echo "")
  if [ -n "$branch" ]; then
    unpushed=$(git -C "$repo_root" rev-list "origin/${branch}..HEAD" 2>/dev/null | wc -l | tr -d ' ' || echo "0")
    if [ "$unpushed" -gt 0 ]; then
      messages+=("未 push のコミットが ${unpushed} 件あります（git push してください）")
    fi
  fi

  if [ "${#messages[@]}" -gt 0 ]; then
    msg="[pre-pr-create-check] ❌ PR 作成をブロックしました。\n\n以下の問題を解消してから再実行してください:\n"
    for m in "${messages[@]}"; do
      msg="${msg}  • ${m}\n"
    done
    jq -n --arg msg "$msg" '{"systemMessage": $msg}'
    exit 2
  fi
fi

exit 0
