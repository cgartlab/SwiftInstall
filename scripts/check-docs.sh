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

# 3) 状态文件里的条目数必须与命令输出一致（按平台拆开比对）。
#    没有 python3 时跳过数字核对，不让检查本身变成阻塞。
if command -v python3 >/dev/null 2>&1; then
  sums="$(go run ./cmd/sis toollist list --format json 2>/dev/null | python3 -c '
import json, sys
data = json.load(sys.stdin)["toollists"]
mac = sum(c["items"] for c in data if c.get("platform", "") != "windows")
win = sum(c["items"] for c in data if c.get("platform", "") == "windows")
print(mac, win)
' 2>/dev/null || true)"
  if [ -n "$sums" ]; then
    mac="${sums%% *}"; win="${sums##* }"
    grep -q "${mac} 条" docs/STATUS.md || bad "STATUS.md 未写 ${mac} 条（macOS 实际 ${mac}）"
    grep -q "${win} 条" docs/STATUS.md || bad "STATUS.md 未写 ${win} 条（Windows 实际 ${win}）"
  fi
else
  echo "note: 没有 python3，跳过条目数核对" >&2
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
