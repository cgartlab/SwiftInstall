#!/usr/bin/env bash
# 发布前置检查：把"推 tag 之前本地能验证的"全部跑一遍。
# 用法：scripts/preflight-release.sh [version]
# 退出码 0 表示可以推 tag；非 0 表示有阻塞项。
set -euo pipefail

usage() {
  cat <<'TXT'
用法: scripts/preflight-release.sh [version]
  version  target version, e.g. 0.5.0 or 0.5.0-rc1 (default: VERSION file)
  -h, --help  show this help

本地检查 7 项，全部通过才建议推 tag；不会执行任何 git 命令。
TXT
}

case "${1:-}" in
  -h|--help) usage; exit 0 ;;
  "") ;;
esac
version="${1:-$(cat VERSION)}"
norm="${version#v}"
if ! printf '%s' "$norm" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.-]+)?$'; then
  echo "✗ 版本号格式不合法: $version（期望 0.5.0 或 0.5.0-rc1）" >&2
  usage >&2
  exit 2
fi
fail=0
step() { printf '\n== %s ==\n' "$1"; }
bad() { echo "✗ $1" >&2; fail=1; }

# 用编译好的二进制取真实退出码：go run 会把子进程 exit 2 压成 1。
SIS_BIN="$(mktemp -d)/sis"
trap 'rm -rf "$(dirname "$SIS_BIN")"' EXIT

step "1/7 版本一致性"
echo "  目标版本: $version（VERSION 文件: $(cat VERSION)）"
if [ "$(cat VERSION)" != "$norm" ]; then
  bad "VERSION 文件是 $(cat VERSION)，目标是 $norm；先改 VERSION 再发布"
fi

step "2/7 全量门禁（build / vet / test -race / regression / verify / lint / docs）"
if [ "${SKIP_VERIFY:-}" = "1" ]; then
  echo "  （已在调用方跑过，跳过）"
elif make verify >/tmp/preflight-verify.log 2>&1; then
  echo "  ✓ make verify 通过"
else
  bad "make verify 失败，见 /tmp/preflight-verify.log"
  tail -20 /tmp/preflight-verify.log >&2 || true
fi

step "3/7 内容核验（brew + winget 标识）"
if ! go build -o "$SIS_BIN" ./cmd/sis/; then
  bad "构建 sis 失败，无法核验标识"
else
  # winget 核验走 GitHub API，匿名只有 60 次/小时；有 gh 就用它的 token。
  token="${GITHUB_TOKEN:-}"
  if [ -z "$token" ] && command -v gh >/dev/null 2>&1; then
    token="$(gh auth token 2>/dev/null || true)"
  fi
  if [ -n "$token" ]; then
    GITHUB_TOKEN="$token" "$SIS_BIN" toollist tokens >/tmp/preflight-tokens.log 2>&1 && rc=0 || rc=$?
  else
    "$SIS_BIN" toollist tokens >/tmp/preflight-tokens.log 2>&1 && rc=0 || rc=$?
  fi
  case "$rc" in
    0) grep -E "brew token|winget id" /tmp/preflight-tokens.log | sed 's/^/  /' ;;
    2) echo "  ! 核验未完成（网络或限流），不是内容问题："
       grep -E "未完成核验|未能完成" /tmp/preflight-tokens.log | sed 's/^/    /' || true
       echo "    → 有 GITHUB_TOKEN 或 gh 登录后重试一次" ;;
    *) bad "有安装标识不可用（内容问题），见 /tmp/preflight-tokens.log"
       head -10 /tmp/preflight-tokens.log >&2 || true ;;
  esac
fi

step "4/7 macOS .app 与 dmg"
if make dmg >/tmp/preflight-dmg.log 2>&1; then
  dmg="$(ls -t dist/SwiftInstall-"$norm"-*.dmg 2>/dev/null | head -1 || true)"
  if [ -z "$dmg" ]; then
    bad "没有 dist/SwiftInstall-$norm-*.dmg（make dmg 可能用了别的 VERSION）"
  else
    app="dist/SwiftInstall.app"
    size="$(wc -c < "$dmg" | tr -d ' ')"
    if [ "$size" -lt 1048576 ]; then
      bad "dmg 只有 $size 字节，疑似半成品或占位文件：$dmg"
    else
      echo "  ✓ $dmg（$(du -h "$dmg" | cut -f1)）"
    fi
    plist="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$app/Contents/Info.plist" 2>/dev/null || echo "")"
    if [ "$plist" = "$norm" ]; then
      echo "  ✓ Info.plist 版本 $plist"
    else
      bad "Info.plist 版本 $plist ≠ 目标 $norm"
    fi
    # 不要用 `codesign | grep -q`：pipefail 下 grep 提前退出会让 codesign 收 SIGPIPE。
    # 本地产物校验和：只覆盖 dist 里的 dmg，避免残留旧版本记录被误用。
    ( cd dist && shasum -a 256 SwiftInstall-"$norm"-*.dmg > SHA256SUMS )
    echo "  ✓ 已重算 dist/SHA256SUMS（$(wc -l < dist/SHA256SUMS | tr -d ' ') 个文件）"
    cs_out="$(codesign -dv "$app" 2>&1 || true)"
    case "$cs_out" in
      *Signature=adhoc*) echo "  ✓ ad-hoc 签名（符合无 Developer ID 的分发策略）" ;;
      *) echo "  ! 未检出 ad-hoc 签名，确认是否需要重新 codesign" ;;
    esac
  fi
else
  bad "make dmg 失败，见 /tmp/preflight-dmg.log"
  tail -10 /tmp/preflight-dmg.log >&2 || true
fi

step "5/7 站点产物"
if [ -d docs/catalog ]; then
  n="$(find docs/catalog -type f | wc -l | tr -d ' ')"
  echo "  ✓ docs/catalog 有 $n 个文件"
  [ -f docs/catalog/sitemap.xml ] || bad "缺少 sitemap.xml"
  [ -f docs/catalog/404.html ] || bad "缺少 404.html"
  # 站点必须是当前清单生成的：重新生成到临时目录，比对页面（PNG 依赖 Chrome，不参与比对）。
  site_tmp="$(mktemp -d)"
  # 把已有分享图复制进去：页面在有图时才输出 og:image，否则会产生假差异。
  cp docs/catalog/*-og.png "$site_tmp"/ 2>/dev/null || true
  if go run ./cmd/sis toollist site --out "$site_tmp" \
      --base-url https://cgartlab.com/catalog --now 2026-11-21 >/dev/null 2>&1; then
    if diff -r -x '*.png' "$site_tmp" docs/catalog >/tmp/preflight-site.diff 2>&1; then
      echo "  ✓ 站点与当前清单一致"
    else
      bad "站点产物已过期（清单改过但没重新生成）"
      head -5 /tmp/preflight-site.diff | sed 's/^/    /' || true
      echo "    → 跑 make site-og CHROME=<path>" >&2
    fi
  else
    bad "站点产物无法重新生成，无法确认与清单一致"
  fi
  rm -rf "$site_tmp"
else
  bad "docs/catalog 不存在（make site-og 未跑过）"
fi

step "6/7 发布说明与未验证项"
if [ -f "docs/RELEASE-NOTES-$norm.md" ]; then
  echo "  ✓ docs/RELEASE-NOTES-$norm.md 存在（$(wc -l < "docs/RELEASE-NOTES-$norm.md" | tr -d ' ') 行）"
else
  bad "缺少 docs/RELEASE-NOTES-$norm.md（GitHub Release 正文）"
fi
echo "  见 docs/STATUS.md §2；发布前请人工确认没有把未验证项写成已完成。"

step "7/7 结论"
if [ "$fail" -ne 0 ]; then
  echo "✗ 有阻塞项，不能推 tag" >&2
  exit 1
fi
cat <<TXT
✓ 本地前置检查通过。接下来（需要你逐次授权后才执行）：
  git tag v$norm && git push origin v$norm
  # workflow：4 平台二进制 → 双架构 .app + dmg → SHA256SUMS → verify job

发布后验证：
  ./scripts/verify-release.sh v$norm --download
  go run ./cmd/sis update --format json
TXT
