#!/bin/bash

# License
# 本项目受 GNU General Public License v3.0 约束
# 详见 LICENSE 文件或 https://www.gnu.org/licenses/gpl-3.0.html

# 这个脚本是 `sis install` 出现之前的遗留入口，仍然保留给已经习惯它的人。
# 它必须做到两件事：认得清单里的 `kind: formula|cask`，以及**失败要说出来**
# 并以非零退出码结束。以前 43 项里 24 个 GUI 应用每次都装失败，最后还打印
# 「所有软件安装完成！」并以 0 退出——用户完全看不到出了问题。
#
# 注意不要加 `set -e`：单个包失败要能继续装下一个，最后统一汇报。

set -uo pipefail

say() { printf '%s\n' "$*"; }

# ---- Homebrew 镜像（幂等） -------------------------------------------------
# 以前每次运行都往 ~/.bash_profile 追加两行，跑三次就有六行。
# 也只在第一次需要时 update-reset：它会把 brew 仓库重置回远端，耗时且没必要每次都做。
add_line_once() {
    local line="$1" file="$HOME/.bash_profile"
    touch "$file"
    grep -qxF "$line" "$file" 2>/dev/null || printf '%s\n' "$line" >> "$file"
}

first_time_mirror=0
if ! grep -q 'HOMEBREW_BREW_GIT_REMOTE' "$HOME/.bash_profile" 2>/dev/null; then
    first_time_mirror=1
fi
add_line_once 'export HOMEBREW_BREW_GIT_REMOTE="https://mirrors.ustc.edu.cn/brew.git"'
add_line_once 'export HOMEBREW_CORE_GIT_REMOTE="https://mirrors.ustc.edu.cn/homebrew-core.git"'
if [ "$first_time_mirror" = "1" ]; then
    say "首次切换到国内镜像源，正在重置 Homebrew 仓库（只需一次，可能要几分钟）…"
    brew update-reset || say "提示：brew update-reset 失败，继续用当前源安装。"
fi
# shellcheck disable=SC1090
source "$HOME/.bash_profile" 2>/dev/null || true

script_dir=$(dirname "$0")
software_list="${script_dir}/packages.txt"

if [ ! -f "$software_list" ]; then
    say "软件列表文件 $software_list 不存在!"
    exit 1
fi

# 从清单中提取「类型 \t 包 ID」，兼容两种格式：
#   - YAML manifest：`- id: xxx` 行，紧跟的 `kind: cask|formula` 是它的类型
#   - 纯 TXT 列表：每行一个 ID（类型留空 = 自动判断）
#
# 以前只取 `- id:` 行、把 kind 整行丢掉，于是 24 个 cask 全被当成 formula：
# `brew list --versions <cask>` 恒失败 → 判定「未安装」→ `brew install <cask>`
# 报 "No available formula"。现在把 kind 一起带出来。
list_packages() {
    awk '
        function flush() {
            if (has && id != "") print kind "\t" id
            id = ""; kind = ""; has = 0
        }
        /^[[:space:]]*#/ { next }
        /^[[:space:]]*$/ { next }
        /^[[:space:]]*-[[:space:]]*id[[:space:]]*:/ {
            flush()
            line = $0
            sub(/^[[:space:]]*-[[:space:]]*id[[:space:]]*:[[:space:]]*/, "", line)
            sub(/[[:space:]]*$/, "", line)
            id = line; kind = ""; has = 1
            next
        }
        /^[[:space:]]*kind[[:space:]]*:/ {
            if (has) {
                line = $0
                sub(/^[[:space:]]*kind[[:space:]]*:[[:space:]]*/, "", line)
                sub(/[[:space:]]*$/, "", line)
                kind = tolower(line)
            }
            next
        }
        /:/ { next }
        { sub(/[[:space:]]*$/, ""); print "\t" $0; next }
        END { flush() }
    ' "$software_list"
}

ok=0
failed=0
failed_ids=()

while IFS=$'\t' read -r kind id; do
    [ -n "$id" ] || continue

    case "$kind" in
        cask)
            if brew list --cask "$id" >/dev/null 2>&1; then
                say "  ✓ $id 已安装（cask），跳过。"
                ok=$((ok + 1))
                continue
            fi
            say "  正在安装 $id（cask）…"
            if brew install --cask "$id"; then ok=$((ok + 1)); else failed=$((failed + 1)); failed_ids+=("$id"); fi
            ;;
        formula)
            if brew list --formula "$id" >/dev/null 2>&1; then
                say "  ✓ $id 已安装，跳过。"
                ok=$((ok + 1))
                continue
            fi
            say "  正在安装 $id…"
            if brew install "$id"; then ok=$((ok + 1)); else failed=$((failed + 1)); failed_ids+=("$id"); fi
            ;;
        *)
            # 清单没写 kind：先按 formula 试，装不上再按 cask 试一次。
            # 这与 `sis` 后端的自动探测是同一套取舍。
            if brew list --formula "$id" >/dev/null 2>&1 || brew list --cask "$id" >/dev/null 2>&1; then
                say "  ✓ $id 已安装，跳过。"
                ok=$((ok + 1))
                continue
            fi
            say "  正在安装 $id…"
            if brew install "$id"; then
                ok=$((ok + 1))
            elif brew install --cask "$id"; then
                ok=$((ok + 1))
            else
                failed=$((failed + 1))
                failed_ids+=("$id")
            fi
            ;;
    esac
done < <(list_packages)

say ""
say "成功 $ok 项，失败 $failed 项。"
if [ "$failed" -gt 0 ]; then
    say "失败的包：${failed_ids[*]}"
    say "下一步：单独重试 brew install <包名> 看具体报错；"
    say "        或者改用 sis install —— 它会按 kind 自动区分 formula / cask，并汇总失败项。"
    # 以前这里一律打印「所有软件安装完成！」并以 0 退出，等于把失败藏起来。
    exit 1
fi
say "所有软件安装完成！"
