#!/usr/bin/env python3
"""统计文档里需要核对的关键数字，输出一行：mac_cat win_cat mac_eq win_eq mac_pb win_pb zh_keys en_keys site_files tested_pkgs"""
import glob
import os
import re
import subprocess
import sys


def count_catalogs():
    mac_cat = win_cat = mac_eq = win_eq = mac_pb = win_pb = 0
    for path in sorted(glob.glob("internal/toollist/builtin/*.yaml")):
        platform = ""
        eq = pb = 0
        for line in open(path, encoding="utf-8"):
            m = re.match(r"^platform:\s*(\w+)", line)
            if m:
                platform = m.group(1)
            if re.match(r"^  - (from:|\{ *from:)", line):
                eq += 1
            if re.match(r"^(  |    )playbook:", line):
                pb += 1
        if platform == "windows":
            win_cat += 1
            win_eq += eq
            win_pb += pb
        else:
            mac_cat += 1
            mac_eq += eq
            mac_pb += pb
    return mac_cat, win_cat, mac_eq, win_eq, mac_pb, win_pb


def count_keys(marker):
    src = open("internal/gui/assets/ui/i18n.js", encoding="utf-8").read()
    start = src.index(marker) + len(marker)
    end = -1
    for end_marker in ("\n    },", "\n    }\n"):
        idx = src.find(end_marker, start)
        if idx != -1:
            end = idx
            break
    if end == -1:
        raise SystemExit("找不到语言块结束位置: " + marker)
    # 键允许转义引号：" ... 也要算进去，否则"两边都漏算"会伪装成一致。
    return len(re.findall(r'^\s+(?:"(?:[^"\\]|\\.)*"|[\w.-]+)\s*:', src[start:end], re.M))


def main():
    mac_cat, win_cat, mac_eq, win_eq, mac_pb, win_pb = count_catalogs()
    zh = count_keys('"zh-CN": {')
    en = count_keys('\n    en: {')
    site = 0
    if os.path.isdir("docs/catalog"):
        site = sum(
            1
            for _, _, files in os.walk("docs/catalog")
            for f in files
            if not f.startswith(".")
        )
    tested = total = 0
    try:
        out = subprocess.run(
            ["go", "list", "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}", "./..."],
            capture_output=True, text=True, timeout=120,
        )
        tested = len([ln for ln in out.stdout.splitlines() if ln.strip()])
        allout = subprocess.run(["go", "list", "./..."], capture_output=True, text=True, timeout=120)
        total = len([ln for ln in allout.stdout.splitlines() if ln.strip()])
    except Exception:
        pass
    print(mac_cat, win_cat, mac_eq, win_eq, mac_pb, win_pb, zh, en, site, tested, total)


if __name__ == "__main__":
    sys.exit(main())
