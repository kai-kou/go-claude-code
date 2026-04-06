# PR レビューフロー

すべての PR は以下のフローで進める。

```
実装完了
  → コミット＆push
  → PR 作成（gh pr create）
  → AI レビュー依頼（Gemini / Copilot）
  → 自動監視 → 指摘対応 / 催促 / 問題なし判定
  → ユーザーに最終レビュー依頼
  → マージ
```

## PR 作成前の未コミットチェック（必須・自動ゲート）

`gh pr create` の実行前に `PreToolUse` フックが自動チェックする。
未コミット・未 push の変更があると PR 作成がブロックされる。

```
確認項目:
- [ ] 未ステージの変更がないこと（git diff --quiet）
- [ ] ステージ済み未コミットの変更がないこと（git diff --cached --quiet）
- [ ] 未追跡ファイルがないこと（git ls-files --others --exclude-standard）
- [ ] 未 push のコミットがないこと（git rev-list origin/BRANCH..HEAD）
```

## PR 作成手順

```bash
# 1. 変更をコミット
git add -A
git commit -m "feat: {変更内容}"

# 2. push
git push -u origin {ブランチ名}

# 3. PR 作成
gh pr create \
  --head {ブランチ名} \
  --base main \
  -R kai-kou/go-claude-code \
  --title "{PR タイトル}" \
  --body "{PR 説明文}"
```

## PR 説明文テンプレート

```markdown
## 変更内容
- {変更点1}
- {変更点2}

## テスト
- [ ] `go test ./...` パス
- [ ] `go vet ./...` パス

## 設計意図・既知の警告
（AI レビュアーの誤検知を防ぐため、意図的な設計はここに記載する）
```

## AI レビュー（Gemini / Copilot）

PR 作成後、AI レビュアーに依頼する。

```bash
# Gemini にレビュー依頼（PR コメントで）
gh api repos/kai-kou/go-claude-code/issues/{pr_number}/comments \
  --method POST -f body="/gemini review"

# Copilot にレビュー依頼（gh CLI v2.88+）
gh pr edit {pr_number} --add-reviewer @copilot -R kai-kou/go-claude-code
```

## AI レビュー監視タイムライン

| 経過時間 | 対応 |
|---------|------|
| 0〜14 分 | レビュー待ち（`subscribe_pr_activity` でイベント購読） |
| 15 分 | 未応答レビュアーに催促コメント |
| 25 分 | 催促後も未応答 → 「問題なし判定」コメントを投稿 |
| 30 分 | タイムアウト → ユーザーに現状報告 |

## レビュー指摘への対応

1. **修正すべき指摘**: ファイル編集 → `git add` → `git commit` → `git push`
2. **対応不要な指摘**: PR コメントで理由を説明してスキップ
3. 対応完了後、コメントスレッドを Resolve 済みにする

## 自動マージ条件

以下がすべて満たされた場合のみ自動マージ可:

- [ ] AI レビューの全指摘を解消済み（対応 or スキップ理由あり）
- [ ] `go test ./...` パス
- [ ] `go vet ./...` パス

**自動マージを行う場合は必ずユーザーに報告してから実行すること。**
