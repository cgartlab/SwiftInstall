#!/usr/bin/env bash
# 验收某个 release 是否真的包含可分发产物：两个架构的 dmg + SHA256SUMS，
# 并在需要时实际下载其中一个、核对其 SHA256。
#
# 用法：
#   scripts/verify-release.sh v0.4.1-rc1                 # 只检查资产是否齐全
#   scripts/verify-release.sh v0.4.1-rc1 --download      # 再下载 arm64 dmg 并校验
#   scripts/verify-release.sh v0.4.1-rc1 --arch amd64 --download
#
# 环境变量：
#   GITHUB_TOKEN     可选，提升 API 限额
#   SIS_GITHUB_API   可选，默认 https://api.github.com（测试时可指向本地假服务）
#   SIS_REPO         可选，默认 cgartlab/SwiftInstall
set -euo pipefail

tag="${1:-}"
if [ -z "$tag" ]; then
  echo "用法: $0 <tag> [--download] [--arch arm64|amd64]" >&2
  exit 2
fi
shift

want_download=0
arch="arm64"
while [ $# -gt 0 ]; do
  case "$1" in
    --download) want_download=1 ;;
    --arch) arch="${2:-}"; shift ;;
    *) echo "未知参数: $1" >&2; exit 2 ;;
  esac
  shift
done
case "$arch" in
  arm64|amd64) ;;
  *) echo "--arch 只支持 arm64 / amd64，得到: $arch" >&2; exit 2 ;;
esac

repo="${SIS_REPO:-cgartlab/SwiftInstall}"
api="${SIS_GITHUB_API:-https://api.github.com}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

api_get() { # api_get <url> <out>
  if [ -n "${GITHUB_TOKEN:-}" ]; then
    curl -fsSL --retry 3 --max-time 60 -H "Authorization: Bearer ${GITHUB_TOKEN}" "$1" -o "$2"
  else
    curl -fsSL --retry 3 --max-time 60 "$1" -o "$2"
  fi
}

echo "→ 查询 $repo 的 release: $tag"
if ! api_get "$api/repos/$repo/releases/tags/$tag" "$tmp/release.json"; then
  echo "✗ 取不到 release $tag（不存在、未发布，或 API 受限）" >&2
  exit 1
fi

assets="$(grep -o '"name"[[:space:]]*:[[:space:]]*"[^"]*"' "$tmp/release.json" \
  | sed 's/.*"\([^"]*\)"[[:space:]]*$/\1/' | sort -u)"
if [ -z "$assets" ]; then
  echo "✗ release 没有任何资产" >&2
  exit 1
fi
echo "  资产："
echo "$assets" | sed 's/^/    - /'

fail=0
for a in arm64 amd64; do
  if ! echo "$assets" | grep -Eq "SwiftInstall-.*-${a}\.dmg"; then
    echo "✗ 缺少 ${a} 的 dmg（期望 SwiftInstall-*-${a}.dmg）" >&2
    fail=1
  fi
done
if ! echo "$assets" | grep -qx "SHA256SUMS"; then
  echo "✗ 缺少 SHA256SUMS" >&2
  fail=1
fi
if [ "$fail" -ne 0 ]; then
  echo "" >&2
  echo "这个 release 不具备自动更新所需的产物。常见原因：发布时用的 workflow 还没有 dmg/校验和步骤。" >&2
  exit 1
fi

dmg="$(echo "$assets" | grep -E "SwiftInstall-.*-${arch}\.dmg" | head -1)"
echo "✓ 产物齐全：两个架构 dmg + SHA256SUMS（本机架构候选：$dmg）"

echo "→ 下载 SHA256SUMS"
sums_url="$(grep -o '"browser_download_url"[[:space:]]*:[[:space:]]*"[^"]*SHA256SUMS[^"]*"' "$tmp/release.json" \
  | head -1 | sed -E 's/.*"(https?:\/\/[^"]*)".*/\1/' || true)"
if [ -z "$sums_url" ]; then
  sums_url="https://github.com/$repo/releases/download/$tag/SHA256SUMS"
fi
curl -fsSL --retry 3 --max-time 60 "$sums_url" -o "$tmp/SHA256SUMS"

if ! grep -q "  ${dmg}\$" "$tmp/SHA256SUMS"; then
  echo "✗ SHA256SUMS 里没有 $dmg 的记录" >&2
  exit 1
fi
echo "✓ SHA256SUMS 含有 $dmg 的记录"

if [ "$want_download" -eq 1 ]; then
  echo "→ 下载 $dmg"
  dmg_url="$(grep -o '"browser_download_url"[[:space:]]*:[[:space:]]*"[^"]*'"$dmg"'[^"]*"' "$tmp/release.json" \
    | head -1 | sed -E 's/.*"(https?:\/\/[^"]*)".*/\1/' || true)"
  if [ -z "$dmg_url" ]; then
    dmg_url="https://github.com/$repo/releases/download/$tag/$dmg"
  fi
  curl -fL --retry 3 --max-time 900 "$dmg_url" -o "$tmp/$dmg"
  got="$(shasum -a 256 "$tmp/$dmg" | awk '{print $1}')"
  want="$(grep "  ${dmg}\$" "$tmp/SHA256SUMS" | awk '{print $1}')"
  if [ "$got" != "$want" ]; then
    echo "✗ SHA256 不匹配：期望 $want，实际 $got" >&2
    exit 1
  fi
  echo "✓ 下载并校验通过：$dmg（$(du -h "$tmp/$dmg" | cut -f1)）"
fi

echo ""
echo "结论：$tag 的产物可用于自动更新链路。"
