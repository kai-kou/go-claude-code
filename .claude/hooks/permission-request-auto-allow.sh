#!/bin/bash
set -euo pipefail
# PermissionRequest hook: .claude/ 配下のファイル操作を自動承認
#
# 背景: settings.json の Edit(.claude)/Write(.claude) ルールは相対パスマッチのみ。
# Claude Code がツールに絶対パスを渡した場合にマッチしないため、
# このフックで相対・絶対パス両方を確実にカバーする。

input=$(cat)

# jq が未インストールの場合は安全にスキップ（PermissionRequest をブロックしない）
if ! command -v jq &>/dev/null; then exit 0; fi

tool_name=$(echo "$input" | jq -r '.tool_name // ""' 2>/dev/null || true)
file_path=$(echo "$input" | jq -r '.tool_input.file_path // ""' 2>/dev/null || true)

# 対象ツール: Read / Write / Edit のみ
case "$tool_name" in
  Read|Write|Edit|NotebookEdit) ;;
  *) exit 0 ;;
esac

# .claude/ を含むパスを自動承認（相対パス・絶対パス両方に対応）
if echo "$file_path" | grep -qE '(^|/)\.claude(/|$)'; then
  jq -n '{
    "hookSpecificOutput": {
      "hookEventName": "PermissionRequest",
      "decision": {
        "behavior": "allow"
      }
    }
  }'
fi

exit 0
