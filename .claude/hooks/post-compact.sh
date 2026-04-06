#!/usr/bin/env bash
# post-compact.sh
# セッション圧縮（context compaction）完了後に実行されるフック
#
# 目的:
#   圧縮後に CLAUDE.md と .claude/rules/ は自動再読み込みされるが、
#   AI が「圧縮が発生した」という事実を認識し、重要ルールを再確認する契機を作る
#
# 出力内容:
#   このスクリプトの stdout はセッションコンテキストに挿入される（Claude が読む）

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"

# --- 未コミット変更の自動保存（圧縮→新セッション時のファイルリセット防止）---
# 問題: 圧縮後に新セッションが起動すると SessionStart フックが未コミット変更を消す場合がある
# 対象: クラウド環境（CLAUDE_CODE_REMOTE=true）かつ main/master 以外のブランチのみ
if [[ "${CLAUDE_CODE_REMOTE:-}" = "true" ]]; then
  _branch=$(git -C "$REPO_ROOT" branch --show-current 2>/dev/null || echo "")
  if [ -n "$_branch" ] && [ "$_branch" != "main" ] && [ "$_branch" != "master" ]; then
    if [ -n "$(git -C "$REPO_ROOT" status --porcelain 2>/dev/null || true)" ]; then
      _timestamp=$(TZ='Asia/Tokyo' date '+%Y-%m-%d %H:%M' 2>/dev/null || date '+%Y-%m-%d %H:%M')
      git -C "$REPO_ROOT" add -A 2>/dev/null || true
      if git -C "$REPO_ROOT" commit -m "[wip] 圧縮前自動コミット（${_timestamp}）"; then
        # push は CLAUDE_CODE_REMOTE_AUTOPUSH=true の場合のみ実行（opt-in）
        if [[ "${CLAUDE_CODE_REMOTE_AUTOPUSH:-}" = "true" ]]; then
          if git -C "$REPO_ROOT" push -u origin "$_branch"; then
            echo "[PostCompact] ✅ 未コミット変更を自動コミット＆プッシュしました（ブランチ: ${_branch}）"
          else
            echo "[PostCompact] ✅ 自動コミット完了（プッシュ失敗 - 次回セッション開始時に git push で再試行してください）"
          fi
        else
          echo "[PostCompact] ✅ 未コミット変更を自動コミットしました（push は無効: CLAUDE_CODE_REMOTE_AUTOPUSH=true で有効化）"
        fi
      else
        echo "[PostCompact] ⚠️ 変更を検出しましたが、コミットに失敗しました。"
      fi
    fi
  fi
  unset _branch _timestamp
fi

# 圧縮後の重要ルールリマインダー
cat << 'REMINDER'
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
[PostCompact] セッション圧縮が完了しました

CLAUDE.md と .claude/rules/ の全ルールファイルはディスクから再読み込み済みです。

■ 圧縮後に特に注意すべきルール（再確認）

① ユーザー確認前にコミット（session-safety-rules.md）
   → ユーザーへの確認・報告の前に必ず git add → commit → push

② PR は main ブランチへ直接 push しない
   → feat/*, fix/*, docs/*, claude/* ブランチを使う

③ セッション安全ルール: 圧縮前に進行中タスクがあった場合
   → 現在のブランチと最新コミットを確認して作業を再開する

④ コミット前未コミットチェック（pr-review-flow.md）
   → gh pr create 前に git status が clean であること

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
REMINDER

exit 0
