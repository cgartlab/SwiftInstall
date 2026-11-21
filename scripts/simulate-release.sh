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
tag="v$norm"                      # 与 CI 一致：嵌入的是带 v 的 tag
goarch="$(go env GOARCH)"
case "$goarch" in
  arm64|amd64) ;;
  *) echo "✗ 本机架构 $goarch 不在发布矩阵内" >&2; exit 2 ;;
esac

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0
bad() { echo "✗ $1" >&2; fail=1; }

echo "== 1/5 交叉编译四个平台二进制（嵌入版本 $tag） =="
for target in darwin/arm64 darwin/amd64 windows/amd64 linux/amd64; do
  os="${target%/*}"; arch="${target#*/}"
  name="sis-${os}-${arch}"
  [ "$os" = windows ] && name="$name.exe"
  if GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.Version=$tag -X main.Commit=$(git rev-parse --short HEAD 2>/dev/null || echo unknown) -X main.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
      -o "$work/$name" ./cmd/sis/; then
    echo "  ✓ $name"
  else
    bad "编译失败：$name"
  fi
done

# 本机能原生运行的那份必须真的跑起来，并包含带 v 的 tag（CI 就是这么判的）。
native="$work/sis-darwin-$goarch"
if [ -x "$native" ]; then
  actual="$("$native" version 2>/dev/null || true)"
  case "$actual" in
    *"$tag"*) echo "  ✓ 原生运行：$actual" ;;
    *) bad "原生运行输出不含 $tag：$actual" ;;
  esac
fi

echo "== 2/5 macOS .app + dmg（当前架构 $goarch） =="
# 先清掉同版本的旧 dmg：否则旧产物会让"文件存在"变成假绿。
rm -f dist/SwiftInstall-"$norm"-*.dmg
if make dmg VERSION="$norm" >"$work/dmg.log" 2>&1; then
  dmg="dist/SwiftInstall-$norm-$goarch.dmg"
  if [ -f "$dmg" ]; then
    cp "$dmg" "$work/"
    base="$(basename "$dmg")"
    # 必须是 verify-release 认得的名字：SwiftInstall-<ver>-(arm64|amd64).dmg
    if printf '%s' "$base" | grep -Eq "^SwiftInstall-[0-9A-Za-z._-]+-(arm64|amd64)\.dmg$"; then
      echo "  ✓ $base"
    else
      bad "dmg 名称不符合 verify-release 的匹配规则：$base"
    fi
    plist="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' dist/SwiftInstall.app/Contents/Info.plist 2>/dev/null || echo "")"
    [ "$plist" = "$norm" ] || bad "Info.plist 版本 $plist ≠ $norm"
  else
    bad "缺少 $dmg（make dmg 可能用了别的架构或版本）"
  fi
else
  bad "make dmg 失败，见 $work/dmg.log"
  tail -5 "$work/dmg.log" >&2 || true
fi

echo "== 3/5 生成 SHA256SUMS（与 release.yml 同样格式） =="
( cd "$work" && if command -v sha256sum >/dev/null 2>&1; then sha256sum * > SHA256SUMS; else shasum -a 256 * > SHA256SUMS; fi )
sums_lines="$(wc -l < "$work/SHA256SUMS" | tr -d ' ')"
echo "  ✓ $sums_lines 行（$(head -1 "$work/SHA256SUMS" | awk '{print $2}') …）"

echo "== 4/5 校验和格式与 verify-release 的解析规则 =="
if ! ls "$work"/*.dmg >/dev/null 2>&1; then
  bad "没有 dmg，跳过格式校验（先修第 2 步）"
else
  for f in "$work"/*.dmg; do
    base="$(basename "$f")"
    if grep -Eq "^[0-9a-f]{64}  ${base}$" "$work/SHA256SUMS"; then
      echo "  ✓ $base 的记录格式与 verify-release 一致"
    else
      bad "$base 在 SHA256SUMS 里的格式不符（verify-release 会判失败）"
    fi
  done
  have_arm64=0; have_amd64=0
  grep -Eq "^[0-9a-f]{64}  SwiftInstall-.*-arm64\.dmg$" "$work/SHA256SUMS" && have_arm64=1
  grep -Eq "^[0-9a-f]{64}  SwiftInstall-.*-amd64\.dmg$" "$work/SHA256SUMS" && have_amd64=1
  echo "  本地架构覆盖：$( [ "$have_arm64" = 1 ] && echo arm64 ) $( [ "$have_amd64" = 1 ] && echo amd64 )（1/2；另一架构必须由 CI 构建）"
fi

echo "== 5/5 用户照抄的命令是否真能通过 =="
if ls "$work"/*.dmg >/dev/null 2>&1; then
  userdir="$(mktemp -d)"
  cp "$work"/SHA256SUMS "$work"/*.dmg "$userdir/"
  if ( cd "$userdir" && shasum -a 256 -c --ignore-missing SHA256SUMS >"$work/user.log" 2>&1 ); then
    echo "  ✓ shasum -a 256 -c --ignore-missing SHA256SUMS 通过（只下 dmg 的场景）"
  else
    bad "用户的校验命令失败，见 $work/user.log"
    cat "$work/user.log" >&2
  fi
  rm -rf "$userdir"
else
  bad "没有 dmg，无法验证用户命令"
fi

echo
if [ "$fail" -ne 0 ]; then
  echo "✗ 模拟发布失败" >&2
  exit 1
fi
cat <<TXT
✓ 本地模拟通过。

已知限制（本地无法覆盖，必须在 CI 验证）：
  - 另一个架构的 .app 与 dmg 需要在 macOS runner 上构建
  - 只有当前架构的 dmg 进入了 SHA256SUMS；verify-release 要求两个架构齐全，
    所以**本脚本通过 ≠ verify-release 会通过**
  - Windows/Linux 二进制只验证了能编译，没有运行
  - 真实 GitHub Release 的资产命名与 API 行为
TXT
