#!/usr/bin/env python3
"""校验设计令牌的 WCAG AA 对比度（正文 4.5:1）。

覆盖浅色、深色与分享海报（固定浅色）三套令牌。检查的是"实际会用到的
前景/背景组合"，包括状态胶囊用的 sunken 底——上一版只查 base/surface，
漏掉了 faint on sunken（4.34），门禁给了假保证。
"""
import re
import sys
from pathlib import Path

UI = Path(__file__).resolve().parent.parent / "internal/gui/assets/ui"
MIN_RATIO = 4.5

# 只列真实会出现的组合；on-accent 只配 accent，不与浅底相乘。
PAIRS = [
    ("ink", "base"), ("ink", "surface"), ("ink", "sunken"),
    ("ink-2", "base"), ("ink-2", "surface"), ("ink-2", "sunken"),
    ("muted", "base"), ("muted", "surface"), ("muted", "sunken"), ("muted", "accent-soft"),
    ("faint", "base"), ("faint", "surface"), ("faint", "sunken"),
    ("faint", "accent-soft"), ("faint", "danger-soft"), ("faint", "warn-soft"),
    ("accent", "base"), ("accent", "surface"), ("accent", "accent-soft"),
    ("accent-ink", "base"), ("accent-ink", "surface"), ("accent-ink", "accent-soft"),
    ("on-accent", "accent"),
    ("on-warn", "warn"),
    ("danger", "base"), ("danger", "surface"), ("danger", "danger-soft"),
    ("warn", "base"), ("warn", "surface"), ("warn", "warn-soft"),
]

# 每套主题都必须具备这些令牌；改名或误删会让检查静默变少，所以显式断言。
REQUIRED = {
    "ink", "ink-2", "muted", "faint", "accent", "accent-ink",
    "on-accent", "on-warn", "danger", "warn",
    "base", "surface", "sunken", "accent-soft", "danger-soft", "warn-soft",
}

THEMES = {
    "light": ("tokens.css", ":root {"),
    "dark": ("tokens.css", ':root[data-theme="dark"] {'),
    "poster": ("components.css", "\n.poster {"),
}


def luminance(hex_color: str) -> float:
    h = hex_color.lstrip("#")
    if len(h) == 3:
        h = "".join(c * 2 for c in h)
    r, g, b = (int(h[i:i + 2], 16) / 255 for i in (0, 2, 4))

    def lin(c: float) -> float:
        return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4

    r, g, b = lin(r), lin(g), lin(b)
    return 0.2126 * r + 0.7152 * g + 0.0722 * b


def ratio(a: str, b: str) -> float:
    la, lb = luminance(a), luminance(b)
    hi, lo = max(la, lb), min(la, lb)
    return (hi + 0.05) / (lo + 0.05)


def parse_block(src: str, selector: str) -> dict:
    start = src.index(selector)
    depth = 0
    body_start = src.index("{", start)
    body = ""
    for i in range(body_start, len(src)):
        if src[i] == "{":
            depth += 1
        elif src[i] == "}":
            depth -= 1
            if depth == 0:
                body = src[body_start:i]
                break
    else:
        raise SystemExit(f"无法解析 {selector} 块")
    return {
        m.group(1).lstrip("-"): m.group(2)
        for m in re.finditer(r"(--[\w-]+)\s*:\s*(#[0-9a-fA-F]{3,8})", body)
    }


def main() -> int:
    sources = {}
    failures = []
    checked = 0
    for theme, (file, selector) in THEMES.items():
        if file not in sources:
            sources[file] = (UI / file).read_text(encoding="utf-8")
        colors = parse_block(sources[file], selector)
        missing = sorted(REQUIRED - set(colors))
        if missing:
            failures.append(f"{theme}: 缺少令牌 " + ", ".join("--" + m for m in missing))
            continue
        for fg, bg in PAIRS:
            if fg not in colors or bg not in colors:
                failures.append(f"{theme}: 无法校验 --{fg} on --{bg}（令牌缺失）")
                continue
            r = ratio(colors[fg], colors[bg])
            checked += 1
            if r < MIN_RATIO:
                failures.append(f"{theme}: --{fg} on --{bg} = {r:.2f} < {MIN_RATIO}")
            print(f"  {theme:6s} --{fg:11s} on --{bg:11s} {r:5.2f}  {'ok' if r >= MIN_RATIO else 'FAIL'}")
    if failures:
        print("\n对比度未达标：", file=sys.stderr)
        for f in failures:
            print("  ✗ " + f, file=sys.stderr)
        return 1
    expected = len(THEMES) * len(PAIRS)
    if checked != expected:
        print(f"\ncontrast: 只检查了 {checked} 对，应为 {expected} 对", file=sys.stderr)
        return 1
    print(f"\ncontrast: OK（{len(THEMES)} 套主题共 {checked} 对，全部 ≥ {MIN_RATIO}:1）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
