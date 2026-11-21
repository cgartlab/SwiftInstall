#!/usr/bin/env bash
# 验收某个 release 是否真的包含可分发产物：两个架构的 dmg + SHA256SUMS，
# 并在需要时实际下载其中一个、核对其 SHA256。
#
# 用法：
#   scripts/verify-release.sh v0.4.1-rc1                 # 只检查资产与校验记录
#   scripts/verify-release.sh v0.4.1-rc1 --download      # 再下载两个架构的 dmg 并校验 SHA256
#
# 环境变量：
#   GITHUB_TOKEN     可选，提升 API 限额
#   SIS_GITHUB_API   可选，默认 https://api.github.com（测试时可指向本地假服务）
#   SIS_REPO         可选，默认 cgartlab/SwiftInstall
set -euo pipefail

tag="${1:-}"
if [ -z "$tag" ]; then
  echo "用法: $0 <tag> [--download]" >&2
  exit 2
fi
shift

want_download=0
while [ $# -gt 0 ]; do
  case "$1" in
    --download) want_download=1 ;;
    *) echo "未知参数: $1" >&2; exit 2 ;;
  esac
  shift
done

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

if command -v python3 >/dev/null 2>&1; then
  assets="$(python3 - "$tmp/release.json" <<'PYEOF'
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    data = json.load(f)
print("\n".join(a.get("name", "") for a in data.get("assets", []) if a.get("name")))
PYEOF
)"
else
  # 无 python3 时退化为只取 assets 段里的 name
  assets="$(sed -n '/"assets":/,/^  \]/p' "$tmp/release.json" \
    | grep -o '"name"[[:space:]]*:[[:space:]]*"[^"]*"' \
    | sed 's/.*"\([^"]*\)"[[:space:]]*$/\1/' | sort -u)"
fi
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

pick_dmg() { # pick_dmg <arch>
  matches="$(echo "$assets" | grep -E "SwiftInstall-.*-$1\.dmg")"
  count="$(printf '%s\n' "$matches" | grep -c . || true)"
  if [ "$count" -ne 1 ]; then
    echo "✗ $1 的 dmg 数量为 $count（期望恰好 1 个），无法确定校验哪份：$matches" >&2
    exit 1
  fi
  printf '%s\n' "$matches"
}
dmg_arm64="$(pick_dmg arm64)"
dmg_amd64="$(pick_dmg amd64)"
echo "✓ 产物齐全：$dmg_arm64 / $dmg_amd64 + SHA256SUMS"

echo "→ 下载 SHA256SUMS"
sums_url="$(grep -o '"browser_download_url"[[:space:]]*:[[:space:]]*"[^"]*SHA256SUMS[^"]*"' "$tmp/release.json" \
  | head -1 | sed -E 's/.*"(https?:\/\/[^"]*)".*/\1/' || true)"
if [ -z "$sums_url" ]; then
  sums_url="https://github.com/$repo/releases/download/$tag/SHA256SUMS"
fi
curl -fsSL --retry 3 --max-time 60 "$sums_url" -o "$tmp/SHA256SUMS"

# 两个架构都必须有格式正确的校验记录，不能只验本机那一个。
sums_fail=0
for d in "$dmg_arm64" "$dmg_amd64"; do
  if ! grep -Eq "^[0-9a-f]{64}  ${d}\$" "$tmp/SHA256SUMS"; then
    echo "✗ SHA256SUMS 缺少 ${d} 的记录，或格式不是 <64位hex>  <文件名>" >&2
    sums_fail=1
  fi
done
if [ "$sums_fail" -ne 0 ]; then
  exit 1
fi
echo "✓ SHA256SUMS 含两个架构 dmg 的校验记录"

if [ "$want_download" -eq 1 ]; then
  for d in "$dmg_arm64" "$dmg_amd64"; do
    echo "→ 下载 $d"
    dmg_url="$(grep -o '"browser_download_url"[[:space:]]*:[[:space:]]*"[^"]*'"$d"'[^"]*"' "$tmp/release.json" \
      | head -1 | sed -E 's/.*"(https?:\/\/[^"]*)".*/\1/' || true)"
    if [ -z "$dmg_url" ]; then
      dmg_url="https://github.com/$repo/releases/download/$tag/$d"
    fi
    if ! curl -fL --retry 3 --max-time 900 "$dmg_url" -o "$tmp/$d"; then
      echo "✗ 下载 $d 失败：资产可能已被删除或替换（$dmg_url）" >&2
      exit 1
    fi
    got="$(shasum -a 256 "$tmp/$d" | awk '{print $1}')"
    want="$(grep "  ${d}\$" "$tmp/SHA256SUMS" | awk '{print $1}')"
    if [ "$got" != "$want" ]; then
      echo "✗ $d 的 SHA256 不匹配：期望 $want，实际 $got" >&2
      exit 1
    fi
    echo "✓ 校验通过：$d（$(du -h "$tmp/$d" | cut -f1)）"
  done
fi

echo ""
if [ "$want_download" -eq 1 ]; then
  echo "结论：$tag 的产物可用于自动更新链路（两个架构的 dmg 均已下载并校验）。"
else
  echo "结论：$tag 的产物齐全（仅检查清单与校验记录，未下载文件；加 --download 验证完整性）。"
fi
