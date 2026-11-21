#!/usr/bin/env python3
"""逐个访问清单里的 homepage，报告死链与可疑跳转。

退出码：0 全部可达；1 有死链；2 网络问题导致无法完成。
不修改文件，只报告。
"""
import glob
import json
import re
import sys
import urllib.error
import urllib.parse
import urllib.request
from concurrent.futures import ThreadPoolExecutor

UA = "SwiftInstall-link-check/1.0 (+https://github.com/cgartlab/SwiftInstall)"
BAD_HOSTS = ("macupdate.com", "softpedia.com", "filehippo.com", "uptodown.com",
             "download.com", "cnet.com", "majorgeeks.com", "snapfiles.com",
             "portableapps.com", "apkpure.com", "alternativetoo.net", "alternativeto.net")


def collect():
    """收集条目官网与平替目标的官网——两处都要检查，平替也是用户会点开的东西。"""
    urls = {}
    for path in glob.glob("internal/toollist/builtin/*.yaml"):
        name = token = None
        in_eq = in_to = False
        to_name = None
        for line in open(path, encoding="utf-8"):
            m = re.match(r"^  - name: (.+)$", line)
            if m:
                name, token = m.group(1).strip(), None
                in_eq = in_to = False
                continue
            if re.match(r"^  - from:", line):
                in_eq, in_to, to_name = True, False, None
                continue
            if in_eq and re.match(r"^    to:\s*$", line):
                in_to, to_name = True, None
                continue
            if in_eq and in_to:
                m = re.match(r"^      name: (.+)$", line)
                if m:
                    to_name = m.group(1).strip()
                    continue
                m = re.match(r"^      homepage: (\S+)$", line)
                if m:
                    urls.setdefault(m.group(1), set()).add(to_name or "平替")
                    in_to = False
                    continue
                if re.match(r"^    \S", line):
                    in_to = False
            m = re.match(r"^    (?:brew|winget): (\S+)", line)
            if m:
                token = m.group(1)
                continue
            m = re.match(r"^    homepage: (\S+)$", line)
            if m:
                urls.setdefault(m.group(1), set()).add(name or token or "?")
    return urls


def probe(url):
    # 超时/连接失败不等于死链：重试后仍失败就记为"未核实"，避免把网络问题当内容问题。
    last = ""
    for attempt in range(3):
        req = urllib.request.Request(url, headers={"User-Agent": UA}, method="GET")
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                return r.status, r.geturl(), ""
        except urllib.error.HTTPError as e:
            if e.code in (403, 405, 429):
                return e.code, e.geturl() or url, f"HTTP {e.code}"
            if e.code in (404, 410):
                return e.code, e.geturl() or url, f"HTTP {e.code}"
            last = f"HTTP {e.code}"
        except Exception as e:
            last = str(e)
    return 0, url, last


def main():
    urls = collect()
    print(f"检查 {len(urls)} 个官网（去重后）", file=sys.stderr)
    results = []
    with ThreadPoolExecutor(max_workers=10) as ex:
        for url, status, final, err in ex.map(lambda u: (u, *probe(u)), urls):
            results.append((url, status, final, err))

    dead, blocked, unverified, moved, suspicious = [], [], [], [], []
    for url, status, final, err in results:
        fhost = urllib.parse.urlparse(final).hostname or ""
        if status == 0 or status >= 500:
            unverified.append((url, status, err))
        elif status in (403, 405, 429):
            blocked.append((url, status))
        elif status in (404, 410):
            dead.append((url, status, "not found"))
        elif status >= 400:
            dead.append((url, status, err))
        else:
            if final.rstrip("/") != url.rstrip("/"):
                moved.append((url, final))
            for bad in BAD_HOSTS:
                if fhost == bad or fhost.endswith("." + bad):
                    suspicious.append((url, final))

    for url, final in suspicious:
        print(f"✗ 跳转到第三方下载站: {url} → {final}", file=sys.stderr)
    for url, status, err in dead:
        users = ", ".join(sorted(collect()[url])[:2])
        print(f"✗ 死链 [{status}] {url}  ({users}) {err}", file=sys.stderr)
    for url, status, err in unverified:
        print(f"? 未核实（网络失败）{url}: {err}", file=sys.stderr)
    for url, final in moved:
        print(f"note: 重定向 {url} → {final}", file=sys.stderr)

    ok = len(results) - len(dead) - len(blocked) - len(unverified) - len(suspicious)
    print(f"可达 {ok} · 封爬虫 {len(blocked)} · 死链 {len(dead)} · 未核实 {len(unverified)} · 可疑 {len(suspicious)}", file=sys.stderr)
    if dead or suspicious:
        return 1
    if unverified:
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
