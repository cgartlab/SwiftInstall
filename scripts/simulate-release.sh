#!/usr/bin/env bash
# 本地模拟发布流水线：把"只有推 tag 才会暴露"的格式问题提前跑一遍。
# 不联网、不改线上、不打 tag。
#
# 用法：scripts/simulate-release.sh [version]
set -euo pipefail
cd "$(dirname "$0")/.." || exit 1
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

version="${1:-$(cat VERSION)}"
norm="${version#v}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0
bad() { echo "✗ $1" >&2; fail=1; }

echo "== 1/5 交叉编译四个平台二进制 =="
for target in darwin/arm64 darwin/amd64 windows/amd64 linux/amd64; do
  os="${target%/*}"; arch="${target#*/}"
  name="sis-${os}-${arch}"
  [ "$os" = windows ] && name="$name.exe"
  if GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.Version=$norm" -o "$work/$name" ./cmd/sis/; then
    echo "  ✓ $name"
  else
    bad "编译失败：$name"
  fi
done

echo "== 2/5 macOS .app + dmg（当前架构） =="
if make dmg VERSION="$norm" >/tmp/sim-dmg.log 2>&1; then
  dmg="$(ls -t dist/SwiftInstall-"$norm"-*.dmg 2>/dev/null | head -1 || true)"
  if [ -n "$dmg" ]; then
    cp "$dmg" "$work/"
    arch="$(basename "$dmg" | sed -E 's/.*-([a-z0-9]+)\.dmg/\1/')"
    echo "  ✓ $(basename "$dmg")（$arch）"
    plist="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' dist/SwiftInstall.app/Contents/Info.plist 2>/dev/null || echo "")"
    [ "$plist" = "$norm" ] || bad "Info.plist 版本 $plist ≠ $norm"
  else
    bad "make dmg 没产出 dmg"
  fi
else
  bad "make dmg 失败，见 /tmp/sim-dmg.log"
fi

echo "== 3/5 生成 SHA256SUMS（与 release.yml 同样格式） =="
( cd "$work" && if command -v sha256sum >/dev/null 2>&1; then sha256sum * > SHA256SUMS; else shasum -a 256 * > SHA256SUMS; fi )
sums_lines="$(wc -l < "$work/SHA256SUMS" | tr -d ' ')"
echo "  ✓ $sums_lines 行（$(head -1 "$work/SHA256SUMS" | awk '{print $2}') …）"

echo "== 4/5 校验和格式与 verify-release 的解析规则 =="
# verify-release 的判定：^[0-9a-f]{64}  <资产名>$
for f in "$work"/*.dmg; do
  base="$(basename "$f")"
  if grep -Eq "^[0-9a-f]{64}  ${base}$" "$work/SHA256SUMS"; then
    echo "  ✓ $base 的记录格式与 verify-release 一致"
  else
    bad "$base 在 SHA256SUMS 里的格式不符（verify-release 会判失败）"
  fi
done

echo "== 5/5 用户照抄的命令是否真能通过 =="
# 模拟用户只下载 dmg + SHA256SUMS
userdir="$(mktemp -d)"
cp "$work"/SHA256SUMS "$userdir/"
cp "$work"/*.dmg "$userdir/"
if ( cd "$userdir" && shasum -a 256 -c --ignore-missing SHA256SUMS >/tmp/sim-user.log 2>&1 ); then
  echo "  ✓ shasum -a 256 -c --ignore-missing SHA256SUMS 通过（只下 dmg 的场景）"
else
  bad "用户的校验命令失败，见 /tmp/sim-user.log"
  cat /tmp/sim-user.log >&2
fi
rm -rf "$userdir"

echo
if [ "$fail" -ne 0 ]; then
  echo "✗ 模拟发布失败" >&2
  exit 1
fi
cat <<'TXT'
✓ 本地模拟通过。

已知限制（本地无法覆盖，必须在 CI 验证）：
  - 另一个架构的 .app 与 dmg 需要在 macOS runner 上构建
  - Windows/Linux 二进制只验证了能编译，没有运行
  - 真实 GitHub Release 的资产命名与 API 行为
TXT
