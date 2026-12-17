#!/bin/bash
# Go ファイル編集直後のチェックを行う PostToolUse フック（Edit / Write / MultiEdit）。
#   1. goimports（無ければ gofmt）で整形する
#   2. 編集したファイルのパッケージに go vet をかける
# 構文エラーや vet の指摘があれば exit 2 で stderr を Claude に返す（ツール自体は実行済みで、取り消しはしない）。
# go が無い環境や対象外のファイルでは何もせず終了する。
input=$(cat)
[ -z "$input" ] && exit 0

if command -v jq >/dev/null 2>&1; then
  file=$(printf '%s' "$input" | jq -r '.tool_input.file_path // empty' 2>/dev/null)
else
  # 最初に現れる "file_path" を取る（.* の貪欲マッチで Write の本文中の文字列を拾わない）
  file=$(printf '%s' "$input" | grep -oE '"file_path" *: *"([^"\\]|\\.)*"' | head -1 | sed -E 's/^"file_path" *: *"(.*)"$/\1/')
fi

case "$file" in
  *.go) ;;
  *) exit 0 ;;
esac
[ -f "$file" ] || exit 0
# プロジェクト外の .go（スクラッチや別リポジトリ）は対象外
proj=${CLAUDE_PROJECT_DIR:-$(git -C "$(dirname "$file")" rev-parse --show-toplevel 2>/dev/null)}
[ -n "$proj" ] || exit 0
proj=${proj%/}
rel=${file#"$proj"/}
[ "$rel" = "$file" ] && exit 0
# 自動生成物は手編集禁止のため対象外（.claude/settings.json の Edit deny と同じ範囲）
case "$rel" in
  infrastructure/database/gen_model/* | infrastructure/database/gen_query/* | pb/* | mock/* | di/wire_gen.go) exit 0 ;;
esac
command -v go >/dev/null 2>&1 || exit 0

PATH="$PATH:$(go env GOPATH 2>/dev/null)/bin"
problems=""
formatted=""

before=$(shasum -a 256 "$file" 2>/dev/null | cut -d' ' -f1)
if command -v goimports >/dev/null 2>&1; then
  # 自プロジェクトの import を別グループにする（.golangci.yml の local-prefixes と揃える）
  fmt_out=$(goimports -local github.com/Code0716/stock-price-repository -w "$file" 2>&1) || problems="goimports でエラー（構文エラーの可能性）:
$fmt_out"
else
  fmt_out=$(gofmt -w "$file" 2>&1) || problems="gofmt でエラー（構文エラーの可能性）:
$fmt_out"
fi
after=$(shasum -a 256 "$file" 2>/dev/null | cut -d' ' -f1)
[ "$before" != "$after" ] && formatted=1

# 構文エラー時は vet しても同じエラーが重なるだけなので省略する
if [ -z "$problems" ]; then
  vet_cmd=(go vet .)
  command -v timeout >/dev/null 2>&1 && vet_cmd=(timeout 90 go vet .)
  vet_out=$(cd "$(dirname "$file")" && "${vet_cmd[@]}" 2>&1)
  vet_rc=$?
  if [ "$vet_rc" -eq 124 ]; then
    : # タイムアウトはコード起因ではないため報告しない
  elif [ "$vet_rc" -ne 0 ]; then
    problems="go vet の指摘（$(dirname "$file")）:
$(printf '%s\n' "$vet_out" | head -30)
生成物（mock / pb / wire_gen.go 等）が古いことが原因なら、CLAUDE.md の順序（make gen → make mock → make di）で再生成してください。"
  fi
fi

if [ -n "$problems" ]; then
  {
    [ -n "$formatted" ] && echo "※ $file を整形しました。以降の Edit は再読込してから行ってください。"
    printf '%s\n' "$problems"
  } >&2
  exit 2
fi

if [ -n "$formatted" ]; then
  msg="$file を goimports/gofmt で整形しました。以降の Edit は再読込してから行ってください。"
  if command -v jq >/dev/null 2>&1; then
    jq -n --arg m "$msg" '{hookSpecificOutput: {hookEventName: "PostToolUse", additionalContext: $m}}'
  fi
fi
exit 0
