#!/usr/bin/env bash
# 发布前置检查：把"推 tag 之前本地能验证的"全部跑一遍。
# 用法：scripts/preflight-release.sh [version]
#   例：scripts/preflight-release.sh 0.5.0
# 退出码 0 表示可以推 tag；非 0 表示有阻塞项。
set -euo pipefail

version="${1:-$(cat VERSION)}"
fail=0
step() { printf '\n== %s ==\n' "$1"; }
bad() { echo "✗ $1" >&2; fail=1; }

step "1/6 版本号"
echo "目标版本: $version（仓库 VERSION: $(cat VERSION)）"
case "$version" in
  *-*) echo "  预发布版本（含 -），release 页面会标记为 pre-release" ;;
esac

step "2/6 全量门禁（build / vet / test -race / regression / verify / lint / docs）"
if make verify >/tmp/preflight-verify.log 2>&1; then
  echo "  ✓ make verify 通过"
else
  bad "make verify 失败，见 /tmp/preflight-verify.log"
  tail -20 /tmp/preflight-verify.log >&2
fi

step "3/6 内容核验（brew + winget 标识）"
if go run ./cmd/sis toollist tokens >/tmp/preflight-tokens.log 2>&1; then
  grep -E "brew token|winget id" /tmp/preflight-tokens.log | sed 's/^/  /'
else
  rc=$?
  if [ "$rc" -eq 2 ]; then
    echo "  ! 核验未完成（网络或限流），不是内容问题；建议重试一次"
    bad "tokens 未完成（exit 2）"
  else
    bad "有安装标识不可用，见 /tmp/preflight-tokens.log"
    grep -E "missing|disabled|deprecated|不存在" /tmp/preflight-tokens.log | head -10 >&2
  fi
fi

step "4/6 macOS .app 与 dmg"
if make dmg >/tmp/preflight-dmg.log 2>&1; then
  dmg="$(ls -t dist/SwiftInstall-*.dmg 2>/dev/null | head -1 || true)"
  if [ -z "$dmg" ]; then
    bad "make dmg 成功但找不到 dist/*.dmg"
  else
    app="dist/SwiftInstall.app"
    echo "  ✓ $dmg（$(du -h "$dmg" | cut -f1)）"
    # 版本号必须与目标一致，否则用户下载后看到的是旧版本
    plist="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$app/Contents/Info.plist" 2>/dev/null || echo "")"
    norm="${version#v}"
    if [ "$plist" = "$norm" ]; then
      echo "  ✓ Info.plist 版本 $plist"
    else
      bad "Info.plist 版本 $plist ≠ 目标 $norm（用 make dmg VERSION=$norm 重建）"
    fi
    if codesign -dv "$app" 2>&1 | grep -q "Signature=adhoc"; then
      echo "  ✓ ad-hoc 签名（符合无 Developer ID 的分发策略）"
    else
      echo "  ! 未检出 ad-hoc 签名，确认是否需要重新 codesign"
    fi
  fi
else
  bad "make dmg 失败，见 /tmp/preflight-dmg.log"
fi

step "5/6 站点产物"
if [ -d docs/catalog ]; then
  n="$(find docs/catalog -type f | wc -l | tr -d ' ')"
  echo "  ✓ docs/catalog 有 $n 个文件"
  [ -f docs/catalog/sitemap.xml ] || bad "缺少 sitemap.xml"
  [ -f docs/catalog/404.html ] || bad "缺少 404.html"
else
  bad "docs/catalog 不存在（make site-og 未跑过）"
fi

step "6/6 结论"
if [ "$fail" -ne 0 ]; then
  echo "✗ 有阻塞项，不能推 tag" >&2
  exit 1
fi
cat <<TXT
✓ 本地前置检查全部通过。

接下来（需要你授权后才执行）：
  git tag v$version && git push origin v$version
  # 推送后 release workflow 会：构建 4 平台二进制 → 构建双架构 .app + dmg
  # → 生成 SHA256SUMS → 跑 verify job 校验两份 dmg

发布后验证：
  ./scripts/verify-release.sh v$version --download
  go run ./cmd/sis update --format json
TXT
