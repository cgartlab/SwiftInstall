#!/usr/bin/env python3
"""校验设计令牌的 WCAG AA 对比度（正文 4.5:1）。

暗色是后加的，--faint / --warn 这类小字最容易不达标；这里把两套主题都钉住，
改色时直接失败，而不是等用户看不清。
"""
import re
import sys
from pathlib import Path

TOKENS = Path("internal/gui/assets/ui/tokens.css")

# 前景/背景必须在正文对比度上可读。
PAIRS = [
    ("ink", "base"), ("ink", "surface"),
    ("ink-2", "base"), ("ink-2", "surface"),
    ("muted", "base"), ("muted", "surface"),
    ("faint", "base"), ("faint", "surface"),
    ("accent", "base"), ("accent", "surface"),
    ("accent-ink", "base"), ("accent-ink", "surface"),
    ("on-accent", "accent"),
    ("danger", "danger-soft"),
    ("warn", "warn-soft"),
]
MIN_RATIO = 4.5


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
    return {m.group(1).lstrip("-"): m.group(2) for m in re.finditer(r"(--[\w-]+)\s*:\s*(#[0-9a-fA-F]{3,8})", body)}


def main() -> int:
    src = TOKENS.read_text(encoding="utf-8")
    themes = {
        "light": parse_block(src, ":root {"),
        "dark": parse_block(src, ':root[data-theme="dark"] {'),
    }
    failures = []
    for theme, colors in themes.items():
        for fg, bg in PAIRS:
            if fg not in colors or bg not in colors:
                failures.append(f"{theme}: 缺少令牌 --{fg} 或 --{bg}")
                continue
            r = ratio(colors[fg], colors[bg])
            status = "ok" if r >= MIN_RATIO else "FAIL"
            if status == "FAIL":
                failures.append(f"{theme}: --{fg} on --{bg} = {r:.2f} < {MIN_RATIO}")
            print(f"  {theme:5s} --{fg:11s} on --{bg:11s} {r:5.2f}  {status}")
    if failures:
        print("\n对比度未达标：", file=sys.stderr)
        for f in failures:
            print("  ✗ " + f, file=sys.stderr)
        return 1
    print(f"\ncontrast: OK（{len(themes)} 套主题 × {len(PAIRS)} 对，全部 ≥ {MIN_RATIO}:1）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
