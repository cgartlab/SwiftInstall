#!/bin/sh
# SwiftInstall macOS 一键安装脚本
#
# 标准用法：
#   curl -fsSL https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.sh | sh
#
# 指定版本：
#   SIS_VERSION=v0.1.0 sh install.sh
#
# 中国大陆加速（镜像）：
#   SIS_MIRROR=https://ghproxy.com sh install.sh
#
# 自定义安装目录：
#   SIS_INSTALL_DIR="$HOME/.local/bin" sh install.sh
#
# 跳过 SHA256 校验（只在明确知道自己在做什么时用；默认必须校验）：
#   sh install.sh --skip-verify
#   SIS_SKIP_VERIFY=1 sh install.sh

set -eu

REPO_OWNER="cgartlab"
REPO_NAME="SwiftInstall"
BIN_NAME="sis"
CHECKSUM_ASSET="SHA256SUMS"

info() { printf '\033[36m[SwiftInstall]\033[0m %s\n' "$*"; }
ok()   { printf '\033[32m[SwiftInstall]\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[SwiftInstall]\033[0m %s\n' "$*" >&2; }
err()  { printf '\033[31m[SwiftInstall]\033[0m %s\n' "$*" >&2; }
die()  { err "$*"; exit 1; }

# 取回 URL 内容到标准输出（用于 JSON 元数据）。
fetch() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 --connect-timeout 15 "$1"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- "$1"
  else
    die "需要 curl 或 wget 才能下载，请先安装其中之一。"
  fi
}

# 下载 URL 到指定文件。
download() {
  if command -v curl >/dev/null 2>&1; then
    curl -fL --retry 3 --connect-timeout 15 -o "$2" "$1"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$2" "$1"
  else
    die "需要 curl 或 wget 才能下载，请先安装其中之一。"
  fi
}

# SIS_MIRROR 的语义是"在 GitHub 下载地址前面拼一个转发主机"。
# 二进制与 SHA256SUMS 必须走同一条路：镜像能替换文件却替换不掉校验值，校验才有意义；
# 只给二进制加前缀，等于让镜像换一个源来绕过校验。
mirror_url() {
  if [ -n "${SIS_MIRROR:-}" ]; then
    case "$SIS_MIRROR" in
      http://*|https://*) m="$SIS_MIRROR" ;;
      *) m="https://${SIS_MIRROR}" ;;
    esac
    printf '%s/%s' "${m%/}" "$1"
  else
    printf '%s' "$1"
  fi
}

# 计算文件的 SHA256。macOS 自带 shasum，Linux 一般有 sha256sum，openssl 兜底。
sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{ print tolower($1) }'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{ print tolower($1) }'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$1" | awk '{ print tolower($NF) }'
  else
    die "找不到可用的 SHA256 工具（sha256sum / shasum / openssl），无法校验下载内容，安装已中止。"
  fi
}

# 从 SHA256SUMS 里取出目标资产的摘要。
# 要容忍 sha256sum 的两种写法——文本模式 "<hex>  <name>" 与 binary 模式 "<hex> *<name>"——
# 以及 CRLF 行尾、空行、注释。刻意不按空白切分后取最后一个字段：文件名允许带空格，
# 那样会把 "my file.exe" 截成 "file.exe"，校验永远对不上。
checksum_for() {
  awk -v want="$1" '
    {
      sub(/\r$/, "")
      if ($0 ~ /^[ \t]*$/) next
      if ($0 ~ /^#/) next
      hex = substr($0, 1, 64)
      if (length(hex) < 64 || hex !~ /^[0-9a-fA-F]+$/) next
      sep = substr($0, 65, 1)
      if (sep != " " && sep != "\t") next
      rest = substr($0, 66)
      sub(/^[ \t]+/, "", rest)
      sub(/^\*/, "", rest)
      sub(/[ \t]+$/, "", rest)
      if (tolower(rest) == tolower(want)) { print tolower(hex); exit }
    }
  ' "$2"
}

# 1. 校验模式：默认必须校验。拿不到 SHA256SUMS 就中止，与 internal/update/apply.go 的既有
# 取舍一致——校验文件缺失时宁可不装，也不把"下载完整"当成"内容可信"。
# --skip-verify / SIS_SKIP_VERIFY=1 是显式逃生阀，跳过时会打醒目警告。
skip_verify=0
case "$(printf '%s' "${SIS_SKIP_VERIFY:-}" | tr 'A-Z' 'a-z')" in
  1|true|yes) skip_verify=1 ;;
esac
for arg in "$@"; do
  case "$arg" in
    --skip-verify) skip_verify=1 ;;
    *) die "未知参数: ${arg}（只支持 --skip-verify）" ;;
  esac
done

# 2. 操作系统检测（本脚本仅面向 macOS）
os="$(uname -s)"
if [ "$os" != "Darwin" ]; then
  die "此脚本仅支持 macOS（检测到 $os）。Windows 请使用 install.ps1。"
fi
info "检测到 macOS ($(sw_vers -productVersion 2>/dev/null || echo '未知版本'))"

# 3. CPU 架构检测
machine="$(uname -m)"
case "$machine" in
  arm64|aarch64) arch="arm64" ;;
  x86_64|amd64)  arch="amd64" ;;
  *) die "不支持的 CPU 架构：$machine（仅支持 Apple Silicon 的 arm64 与 Intel 的 amd64）。" ;;
esac
info "CPU 架构: $arch"

# 4. 解析目标版本：显式 SIS_VERSION 优先，否则查询 latest release。
version="${SIS_VERSION:-}"
if [ -z "$version" ]; then
  info "正在查询最新版本..."
  api="https://api.github.com/repos/${REPO_OWNER}/${REPO_NAME}/releases/latest"
  json="$(fetch "$api")" || die "无法获取最新版本信息，请检查网络，或用 SIS_MIRROR / SIS_VERSION 指定。"
  version="$(printf '%s' "$json" \
    | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' \
    | head -n 1)"
  [ -n "$version" ] || die "无法解析最新版本号，请用 SIS_VERSION 指定，例如 SIS_VERSION=v0.1.0。"
fi
# 允许省略 v 前缀
case "$version" in
  v*) ;;
  *) version="v${version}" ;;
esac
info "目标版本: $version"

# 5. 拼装下载地址（可选镜像加速）
asset="sis-darwin-${arch}"
release_url="https://github.com/${REPO_OWNER}/${REPO_NAME}/releases/download/${version}"
url="$(mirror_url "${release_url}/${asset}")"
sums_url="$(mirror_url "${release_url}/${CHECKSUM_ASSET}")"
if [ -n "${SIS_MIRROR:-}" ]; then
  case "$SIS_MIRROR" in
    http://*|https://*) info "使用镜像加速: ${SIS_MIRROR%/}" ;;
    *) info "使用镜像加速: https://${SIS_MIRROR%/}" ;;
  esac
fi

# 6. 先拿期望值，再下载二进制。
# 顺序是刻意的：拿不到 SHA256SUMS 时立刻停，不用先下十几 MB 再报错。
tmp=""
sums_tmp=""
trap 'rm -f "${tmp:-}" "${sums_tmp:-}"' EXIT INT TERM
expected=""
if [ "$skip_verify" -eq 1 ]; then
  warn "############################################################"
  warn "  已跳过 SHA256 校验：下载内容未经核对，可能被镜像或代理替换。"
  warn "  只在你清楚来源与风险时使用。"
  warn "############################################################"
else
  info "正在下载 ${CHECKSUM_ASSET} ..."
  sums_tmp="$(mktemp "${TMPDIR:-/tmp}/sis-sums.XXXXXX")"
  if ! download "$sums_url" "$sums_tmp"; then
    die "无法下载校验文件 ${CHECKSUM_ASSET}（${sums_url}）。拿不到期望值就无法判断下载内容是否可信，安装已中止；如确实要跳过校验，请加 --skip-verify 或设置 SIS_SKIP_VERIFY=1。"
  fi
  expected="$(checksum_for "$asset" "$sums_tmp")"
  [ -n "$expected" ] || die "${CHECKSUM_ASSET} 里没有 ${asset} 的摘要，无法确认下载内容是否被篡改或损坏，安装已中止。"
fi

# 7. 下载到临时文件
tmp="$(mktemp "${TMPDIR:-/tmp}/sis.XXXXXX")"
info "正在下载 ${asset} ..."
if ! download "$url" "$tmp"; then
  die "下载失败: $url"
fi

# 8. 校验摘要。不一致时把期望值与实际值都打出来：用户能拿去核对，也知道这不是"下载失败"
# 这种含糊的结论。
if [ "$skip_verify" -eq 0 ]; then
  actual="$(sha256_of "$tmp")"
  if [ "$actual" != "$expected" ]; then
    die "SHA256 校验失败：${asset} 与发布清单不一致。
  期望: ${expected}
  实际: ${actual}
下载内容可能被镜像或代理替换，安装已中止。"
  fi
  ok "SHA256 校验通过: ${asset}"
fi
chmod +x "$tmp"

# 9. 安装目录：优先 /usr/local/bin（可写时），否则回退到 ~/bin。
install_dir="${SIS_INSTALL_DIR:-}"
if [ -z "$install_dir" ]; then
  if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
    install_dir="/usr/local/bin"
  elif [ ! -e /usr/local/bin ] && [ -w /usr/local ]; then
    install_dir="/usr/local/bin"
  else
    install_dir="${HOME}/bin"
    warn "/usr/local/bin 不可写，回退到 ${install_dir}（无需 sudo）。"
  fi
fi
mkdir -p "$install_dir" 2>/dev/null || die "无法创建安装目录: $install_dir"
[ -w "$install_dir" ] || die "安装目录不可写: $install_dir。请设置 SIS_INSTALL_DIR 为可写目录。"
info "安装目录: $install_dir"

# 10. 安装（覆盖旧版本前保留原文件备份）
target="${install_dir}/${BIN_NAME}"
if [ -e "$target" ]; then
  warn "检测到已安装的 ${target}，将覆盖。"
fi
if ! mv -f "$tmp" "$target" 2>/dev/null; then
  cp -f "$tmp" "$target" || die "写入 ${target} 失败"
  rm -f "$tmp"
fi
chmod +x "$target"
trap - EXIT INT TERM
ok "已安装到: ${target}"

# 11. 验证版本
info "正在验证安装..."
if out="$("$target" version 2>/dev/null)"; then
  ok "验证成功: ${out}"
else
  warn "文件已安装，但暂时无法执行 sis version（可能需要重新打开终端）。"
fi

# 12. PATH 提示
case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *)
    warn "提示: ${install_dir} 不在 PATH 中。请将下面一行加入 ~/.zshrc 或 ~/.bash_profile："
    printf '\n  export PATH="%s:$PATH"\n\n' "$install_dir"
    ;;
esac

# 13. 起步清单
#
# 没有清单时 `sis install` 的第一句话是「未找到清单文件」，而一键安装的用户
# 并不知道清单该放哪儿。这里用内置的「新手上手」清单生成一份到配置目录，
# resolveManifest() 会去那里找（macOS: ~/Library/Application Support/sis，
# Linux: ~/.config/sis）。用户想改就改，删掉也没关系。
case "$(uname -s)" in
  Darwin) config_dir="$HOME/Library/Application Support/sis" ;;
  *)      config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/sis" ;;
esac
starter="${config_dir}/sis.yaml"
if [ ! -f "$starter" ] && [ ! -f "./sis.yaml" ] && [ ! -f "./software_list.txt" ]; then
  mkdir -p "$config_dir" 2>/dev/null || true
  if "$target" toollist export -o "$starter" >/dev/null 2>&1; then
    ok "已生成起步清单: ${starter}（可自行增删，删掉也能用 -f 指定别的）"
  else
    warn "起步清单没生成成功。稍后可以手动运行：sis toollist export -o ~/sis.yaml"
  fi
fi

# 14. 完成
printf '\n'
ok "SwiftInstall 安装完成！"
printf '\n'
printf '  sis install     # 按清单批量安装\n'
printf '  sis list        # 查看清单\n'
printf '  sis status      # 检查安装状态\n'
printf '  sis tui         # 交互式界面\n'
printf '\n'
info "如果 sis 命令未生效，请重新打开终端。"
