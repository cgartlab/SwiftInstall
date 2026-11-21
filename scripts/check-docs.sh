#!/usr/bin/env bash
# 文档一致性检查：拦住"文档说改了但实际没改"和"两处口径打架"。
set -euo pipefail
fail=0
bad() { echo "✗ $1" >&2; fail=1; }

# 1) 路线图必须指向状态文件（否则读者只会看到过期数字）
grep -q "STATUS.md" docs/ROADMAP.md || bad "ROADMAP.md 没有指向 docs/STATUS.md"

# 2) 过期数字不许回流
for stale in "5 份清单 / 100 项" "27/27" "33 组已达"; do
  if grep -q "$stale" docs/ROADMAP.md; then
    bad "ROADMAP.md 仍含过期表述: $stale"
  fi
done

# 3) 状态文件里的条目数必须与内置清单一致（直接读 YAML，不依赖 CLI 的平台过滤）。
if command -v python3 >/dev/null 2>&1; then
  counts="$(python3 - <<'PYEOF'
import glob, re
mac = win = 0
for path in sorted(glob.glob("internal/toollist/builtin/*.yaml")):
    platform = ""
    items = 0
    inside = False
    for line in open(path, encoding="utf-8"):
        m = re.match(r"^platform:\s*(\w+)", line)
        if m:
            platform = m.group(1)
        if line.startswith("items:"):
            inside = True
            continue
        if inside and line.startswith("equivalences:"):
            inside = False
        if inside and re.match(r"^  - name:", line):
            items += 1
    if platform == "windows":
        win += items
    else:
        mac += items
print(mac, win)
PYEOF
)"
  mac="${counts%% *}"; win="${counts##* }"
  if [ -z "$mac" ] || [ -z "$win" ]; then
    bad "无法统计内置清单条目数（python3 解析失败）"
  else
    grep -q "${mac} 条" docs/STATUS.md || bad "STATUS.md 未写 ${mac} 条（macOS 实际 ${mac}）"
    grep -q "${win} 条" docs/STATUS.md || bad "STATUS.md 未写 ${win} 条（Windows 实际 ${win}）"
  fi
else
  echo "note: 没有 python3，跳过条目数核对" >&2
fi

# 3.5) 发布说明必须存在且与当前口径一致
version="$(cat VERSION)"
notes="docs/RELEASE-NOTES-${version}.md"
if [ ! -f "$notes" ]; then
  bad "缺少发布说明 $notes"
else
  grep -q "${version}" "$notes" || bad "$notes 未提到版本 $version"
  grep -q "SHA256SUMS" "$notes" || bad "$notes 未提校验和"
  # 发布说明里的数字必须与清单一致（与第 3 步同一套统计）
  if command -v python3 >/dev/null 2>&1; then
    note_sums="$(python3 - <<'PYEOF'
import glob, re
mac = win = eq = 0
for path in sorted(glob.glob("internal/toollist/builtin/*.yaml")):
    platform = ""
    items = eqs = 0
    inside_items = False
    for line in open(path, encoding="utf-8"):
        m = re.match(r"^platform:\s*(\w+)", line)
        if m:
            platform = m.group(1)
        if line.startswith("items:"):
            inside_items = True
            continue
        if inside_items and line.startswith("equivalences:"):
            inside_items = False
            continue
        if inside_items and re.match(r"^  - name:", line):
            items += 1
        if re.match(r"^  - from:", line):
            eqs += 1
    if platform == "windows":
        win += items
    else:
        mac += items
    eq += eqs
print(mac, win, eq)
PYEOF
)"
    set -- $note_sums
    grep -q "$1 条" "$notes" || bad "$notes 未写 macOS 条目数 $1"
    grep -q "$2 条" "$notes" || bad "$notes 未写 Windows 条目数 $2"
  fi
fi

# 4) 每轮必须有记录
if ! ls docs/rounds/ROUND-*.md >/dev/null 2>&1; then
  bad "docs/rounds/ 下没有轮次记录"
fi

if [ "$fail" -ne 0 ]; then
  echo "文档一致性检查未通过" >&2
  exit 1
fi
echo "docs: OK（ROADMAP→STATUS 指针、无过期数字、条目数一致）"
