#!/usr/bin/env bash
# 干净环境演练：在一个全新的 clone 里跑发布清单的三道关。
# 用法：scripts/rehearse-release.sh [version]
# 不联网写操作、不打 tag；跑完删除临时 clone。
set -euo pipefail
src="$(cd "$(dirname "$0")/.." && pwd)"
version="${1:-$(cat "$src/VERSION")}"
clean="$(mktemp -d /tmp/rehearse.XXXXXX)"
trap 'rm -rf "$clean"' EXIT

echo "== 源仓库：$src"
echo "== 干净副本：$clean"
git clone -q --local "$src" "$clean"
cd "$clean"
git checkout -q HEAD

echo
echo "== 1/3 make verify（干净副本）=="
make verify

echo
echo "== 2/3 make simulate-release（流水线格式）=="
make simulate-release VERSION_OVERRIDE="$version"

echo
echo "== 3/3 preflight-release（发布前置 7 项）=="
./scripts/preflight-release.sh "$version"

echo
echo "✓ 干净环境演练通过：新机器按文档可以完成构建与发布前置检查。"
