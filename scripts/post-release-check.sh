#!/usr/bin/env bash
# 发布后验证：确认线上产物真的可用。推 tag 并等到 workflow 变绿之后运行。
# 用法：scripts/post-release-check.sh v0.5.0
set -euo pipefail

cd "$(dirname "$0")/.." || exit 1   # 允许从任意目录调用

usage() { echo "用法: $0 v0.5.0（可加 -rc1 等预发布后缀）" >&2; exit 2; }
[ "$#" -eq 1 ] || usage
tag="$1"
case "$tag" in
  v[0-9]*) ;;
  *) echo "tag 需要 v 前缀加数字，例如 v0.5.0" >&2; usage ;;
esac
prerelease=0
case "$tag" in *-*) prerelease=1 ;; esac

fail=0
step() { printf '\n== %s ==\n' "$1"; }

step "1/3 产物与校验和"
if ./scripts/verify-release.sh "$tag" --download; then
  echo "  ✓ release 产物可用"
else
  echo "  ✗ 产物不可用——对照 docs/RUNBOOK.md 的排查表" >&2
  fail=1
fi

step "2/3 应用内更新检查"
# 与 preflight 一致：优先用 gh 的 token，避免匿名 60 次/小时被限流误判。
token="${GITHUB_TOKEN:-}"
if [ -z "$token" ] && command -v gh >/dev/null 2>&1; then
  token="$(gh auth token 2>/dev/null || true)"
fi
if [ -n "$token" ]; then
  upd="$(GITHUB_TOKEN="$token" go run ./cmd/sis update --format json 2>/dev/null || true)"
else
  upd="$(go run ./cmd/sis update --format json 2>/dev/null || true)"
fi
latest="$(printf '%s' "$upd" | sed -n 's/.*"latest":"\([^"]*\)".*/\1/p')"
if [ -z "$latest" ]; then
  echo "  ! 更新检查未完成（网络/限流），不代表发布有问题；稍后重试或在浏览器里确认"
elif [ "$prerelease" -eq 1 ]; then
  echo "  预发布版本不参与 GitHub latest（当前 latest: $latest），跳过一致性判断"
elif [ "$latest" = "$tag" ]; then
  echo "  ✓ latest 指向 $tag"
else
  echo "  ! latest 是 $latest，与 $tag 不一致（刚发布可能有缓存，等几分钟再看）"
fi

step "3/3 收尾清单"
cat <<'TXT'
  以下必须人工确认（脚本无法代劳）：
  - [ ] Release 页面正文是中文整理稿，且**没有**英文 "What's Changed" 追加
  - [ ] 下载 dmg，按「如何打开.txt」放行（macOS 15+ 走系统设置），**能进主界面**
  - [ ] 首启引导三步可见（体检 → 挑清单 → 勾选安装）
  - [ ] docs/STATUS.md：P2 改为"已验证"，附本次输出与实机结果
  - [ ] docs/ROADMAP.md：P2 标记完成
  - [ ] docs/rounds/：记录发布动作与验证结果
TXT

if [ "$fail" -ne 0 ]; then
  echo "" >&2
  echo "发布后检查未通过，先不要对外宣传" >&2
  exit 1
fi
echo ""
echo "结论：$tag 的线上产物通过检查（实机首启仍需人工确认）。"
