#!/usr/bin/env bash
# 发布后验证：确认线上产物真的可用。推 tag 并等到 workflow 变绿之后运行。
# 用法：scripts/post-release-check.sh v0.5.0
set -euo pipefail

tag="${1:-}"
if [ -z "$tag" ]; then
  echo "用法: $0 v0.5.0" >&2
  exit 2
fi
case "$tag" in
  v*) ;;
  *) echo "tag 需要 v 前缀，例如 v0.5.0" >&2; exit 2 ;;
esac

fail=0
step() { printf '\n== %s ==\n' "$1"; }

step "1/3 产物与校验和"
if ./scripts/verify-release.sh "$tag" --download; then
  echo "  ✓ release 产物可用"
else
  echo "  ✗ 产物不可用——看上面的具体缺项，对照 docs/RUNBOOK.md 的排查表" >&2
  fail=1
fi

step "2/3 应用内更新检查"
if out="$(go run ./cmd/sis update --format json 2>&1)"; then
  echo "$out" | sed 's/^/  /'
  latest="$(echo "$out" | sed -n 's/.*"latest":"\([^"]*\)".*/\1/p')"
  if [ "$latest" = "$tag" ]; then
    echo "  ✓ latest 指向 $tag"
  else
    echo "  ! latest 是 $latest，与 $tag 不一致（刚发布时可能有缓存，等几分钟再看）"
  fi
else
  echo "  ✗ 更新检查失败：$out" >&2
  fail=1
fi

step "3/3 收尾清单"
cat <<'TXT'
  以下需要人工确认（脚本无法代劳）：
  - [ ] 在浏览器打开 Release 页面，确认正文是中文说明而不是自动生成的 commit 列表
  - [ ] 下载 dmg，按说明放行（macOS 15+ 走系统设置），能进主界面
  - [ ] docs/STATUS.md：P2 从"端到端未验证"改为"已验证"，附本次输出
  - [ ] docs/ROADMAP.md：P2 标记完成
  - [ ] docs/rounds/：记录发布动作与验证结果
TXT

if [ "$fail" -ne 0 ]; then
  echo "" >&2
  echo "发布后检查未通过，先不要对外宣传" >&2
  exit 1
fi
echo ""
echo "结论：$tag 的线上产物通过检查。"
