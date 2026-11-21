#!/usr/bin/env bash
# 干净环境演练：在一个全新的 clone 里跑发布清单的三道关。
# 用法：scripts/rehearse-release.sh [version]
# 不联网写操作、不打 tag；跑完删除临时 clone。
set -euo pipefail
src="$(cd "$(dirname "$0")/.." && pwd)"
version="${1:-$(cat "$src/VERSION")}"
norm="${version#v}"
if ! printf '%s' "$norm" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.-]+)?$'; then
  echo "✗ 版本号格式不合法: $version（期望 0.5.0 或 0.5.0-rc1）" >&2
  exit 2
fi

# 演练对象是已提交的 HEAD：未提交改动不会被 clone 带走，必须说清楚。
dirty="$(git -C "$src" status --porcelain 2>/dev/null | wc -l | tr -d ' ')"
sha="$(git -C "$src" rev-parse --short HEAD 2>/dev/null || echo unknown)"
branch="$(git -C "$src" rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)"

clean="$(mktemp -d /tmp/rehearse.XXXXXX)"
trap 'rm -rf "$clean"' EXIT

echo "== 源仓库：$src"
echo "== 演练对象：$sha（分支 $branch，仅已提交内容）"
if [ "$dirty" -gt 0 ]; then
  echo "⚠ 工作区有 $dirty 处未提交改动，不会计入演练——先 commit 再 rehearse" >&2
fi
if [ "$(cat "$src/VERSION" 2>/dev/null)" != "$norm" ]; then
  echo "⚠ 源仓库 VERSION 是 $(cat "$src/VERSION" 2>/dev/null)，目标为 $norm；" >&2
  echo "  演练里的 preflight 会按目标版本校验，请先改并提交 VERSION" >&2
fi
echo "== 干净副本：$clean"
git clone -q --local "$src" "$clean"
cd "$clean"

echo
echo "== 1/3 make verify（干净副本）=="
make verify

echo
echo "== 2/3 make simulate-release（流水线格式）=="
make simulate-release VERSION_OVERRIDE="$version"

echo
echo "== 3/3 preflight-release（发布前置 7 项；verify 已在 1/3 跑过）=="
SKIP_VERIFY=1 ./scripts/preflight-release.sh "$version"

echo
echo "✓ 干净环境演练通过：新机器按文档可以完成构建与发布前置检查。"
