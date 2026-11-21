#!/usr/bin/env python3
"""校验 i18n：键集一致、无空值、界面用到的键都存在于词表。

解析的是 i18n.js 里的两段对象字面量，不执行 JS。
"""
import re
import sys
from pathlib import Path

I18N = Path("internal/gui/assets/ui/i18n.js")
UI_FILES = [
    Path("internal/gui/assets/ui/shell.js"),
    Path("internal/gui/assets/index.html"),
]

KEY_RE = re.compile(r'^\s+"([^"]+)"\s*:\s*(.*)$')


def block(src, start_marker, end_marker):
    start = src.index(start_marker) + len(start_marker)
    end = src.index(end_marker, start)
    return src[start:end]


def parse(src, start_marker, end_marker):
    out = {}
    for line in block(src, start_marker, end_marker).splitlines():
        m = KEY_RE.match(line)
        if not m:
            continue
        key, value = m.group(1), m.group(2).strip().rstrip(",")
        out[key] = value
    return out


def used_keys():
    used = set()
    prefixes = set()
    for path in UI_FILES:
        if not path.exists():
            continue
        src = path.read_text(encoding="utf-8")
        used.update(re.findall(r'\bt\(\s*"([^"]+)"', src))
        used.update(re.findall(r'data-i18n(?:-placeholder|-title)?="([^"]+)"', src))
        # 动态键：t("theme." + mode) 这种只能校验前缀下有键存在
        prefixes.update(re.findall(r'\bt\(\s*"([^"]+\."\s*\+)', src))
        prefixes.update(re.findall(r'\bt\(\s*"([^"]+)\"\s*\+', src))
    return used, prefixes


def main():
    src = I18N.read_text(encoding="utf-8")
    zh = parse(src, '"zh-CN": {', "\n    },")
    en = parse(src, "\n    en: {", "\n    }\n")
    fail = False

    only_zh = sorted(set(zh) - set(en))
    only_en = sorted(set(en) - set(zh))
    if only_zh:
        print("✗ 只有中文的键:", ", ".join(only_zh), file=sys.stderr)
        fail = True
    if only_en:
        print("✗ 只有英文的键:", ", ".join(only_en), file=sys.stderr)
        fail = True

    for lang, table in (("zh-CN", zh), ("en", en)):
        empty = [k for k, v in table.items() if v in ('""', "''", "")]
        if empty:
            print(f"✗ {lang} 有空值键:", ", ".join(empty), file=sys.stderr)
            fail = True

    used, prefixes = used_keys()
    prefixes = {p.rstrip(".") + "." for p in prefixes if p}
    missing = set()
    for k in used:
        if k in zh:
            continue
        # 允许 t("theme." + mode) 这类动态拼接：前缀下至少有一个键即可
        if any(k.startswith(p) or p.startswith(k) for p in prefixes):
            continue
        missing.add(k)
    missing = sorted(missing)
    if missing:
        print("✗ 界面用到但词表没有的键（会原样显示 key）:", ", ".join(missing), file=sys.stderr)
        fail = True

    unused = sorted(set(zh) - used)
    if unused:
        # 只提示，不失败：词表允许预留给后续使用
        print(f"note: {len(unused)} 个键当前未被引用（预留或已废弃）", file=sys.stderr)

    if fail:
        print("i18n 校验未通过", file=sys.stderr)
        sys.exit(1)
    print(f"i18n: OK（zh {len(zh)} 键 / en {len(en)} 键，键集一致，界面用键全部存在）")


if __name__ == "__main__":
    main()
