#!/usr/bin/env python3
"""静态清单页的完整性检查（docs/catalog）。

站点是纯静态、无 JS、无外部资源，部署前最怕的是：页面漏生成、内部链接指空、
分享图不存在、meta/标题缺失。这里逐页校验，接进 make verify。
"""
import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

SITE = Path(__file__).resolve().parent.parent / "docs/catalog"
HOST = "https://cgartlab.com/catalog"
CATALOG_PAGES = sorted(p for p in SITE.glob("*.html") if p.name not in {"index.html", "404.html"})
failures = []
titles = {}
PNG_MAGIC = b"\x89PNG\r\n\x1a\n"


def fail(msg: str) -> None:
    failures.append(msg)


def check_page(page: Path) -> None:
    html = page.read_text(encoding="utf-8")
    name = page.name

    if "<html" not in html or 'lang="zh-CN"' not in html:
        fail(f"{name}: 缺少 <html lang=\"zh-CN\">")
    if not re.search(r'<meta name="description" content="[^"]{10,}"', html):
        fail(f"{name}: meta description 缺失或过短")
    if len(re.findall(r"<h1[ >]", html)) != 1:
        fail(f"{name}: <h1> 数量不是 1")
    if "<script" in html:
        fail(f"{name}: 站点应为无 JS")

    ids = re.findall(r'\sid="([^"]+)"', html)
    dup = sorted({i for i in ids if ids.count(i) > 1})
    if dup:
        fail(f"{name}: 重复 id {dup}")

    # 标题不能两页撞车
    title_match = re.search(r"<title>([^<]+)</title>", html)
    if not title_match:
        fail(f"{name}: <title> 缺失")
    elif page.name != "404.html":
        title = title_match.group(1)
        if title in titles:
            fail(f"{name}: 标题与 {titles[title]} 重复")
        titles[title] = name

    # canonical：每页恰好一条，且指向本域本页
    canon = re.findall(r'<link rel="canonical" href="([^"]+)"', html)
    if page.name != "404.html":
        if len(canon) != 1:
            fail(f"{name}: canonical 数量为 {len(canon)}，应为 1")
        elif canon[0] != f"{HOST}/{page.name}":
            fail(f"{name}: canonical 指向 {canon[0]}，应为 {HOST}/{page.name}")

    # 站点承诺"无 JS、无外部资源"
    if re.search(r'<script\b', html) or re.search(r'\son\w+=', html):
        fail(f"{name}: 出现脚本或内联事件处理器")
    for tag in re.findall(r'<(?:script|img|iframe|object|embed|video|source|audio)\b[^>]*>', html):
        if re.search(r'(?:src|data|srcset)="(?:https?:)?//', tag):
            fail(f"{name}: 出现外部资源 {tag[:80]}")
    for tag in re.findall(r'<link\b[^>]*>', html):
        # canonical 是元数据，允许绝对地址；样式表等资源不允许外链
        if 'rel="stylesheet"' in tag and re.search(r'href="(?:https?:)?//', tag):
            fail(f"{name}: 样式表外链 {tag[:80]}")

    # 内部链接/资源必须存在；根相对路径按站点根解析
    for attr in re.findall(r'(?:href|src)="([^"]*)"', html):
        if attr == "":
            fail(f"{name}: 存在空链接")
            continue
        if attr.startswith(("mailto:", "data:")):
            continue
        if attr.startswith("http://") or attr.startswith("https://"):
            continue
        if attr.startswith("#"):
            anchor = attr[1:]
            if anchor and f'id="{anchor}"' not in html:
                fail(f"{name}: 页内锚点 #{anchor} 没有对应 id")
            continue
        if attr.startswith("//"):
            continue  # 协议相对地址属于外部资源
        path = attr.split("#")[0].split("?")[0]
        if path == "":
            continue  # href="?x=1" 指向本页
        if path.startswith("/"):
            # 站点部署在 <host>/catalog/ 下：/catalog/x → docs/catalog/x，
            # 其它根路径（/x）在线上不属于本目录，直接判为站外。
            if path == "/catalog" or path == "/catalog/":
                target = SITE / "index.html"
            elif path.startswith("/catalog/"):
                target = SITE / path[len("/catalog/"):]
            else:
                fail(f"{name}: 根相对链接不在 /catalog/ 部署目录内 {attr}")
                continue
        else:
            target = page.parent / path
        target = target.resolve()
        if target != SITE and SITE not in target.parents:
            fail(f"{name}: 链接解析到站点目录之外 {attr}")
            continue
        if not target.exists():
            fail(f"{name}: 内部链接指向不存在的文件 {attr}")

    # OG 图必须与页面同名存在
    # 404 是 noindex，按既有测试约定不放 og:image。
    og = re.search(r'property="og:image" content="([^"]+)"', html)
    if page.name == "404.html":
        og = None
    if og:
        raw = og.group(1)
        if raw.startswith("http") and not raw.startswith(HOST + "/"):
            fail(f"{name}: og:image 指向站外 {raw}")
        img = raw.rsplit("/", 1)[-1]
        path = SITE / img
        if not path.exists():
            fail(f"{name}: og:image 文件不存在 {img}")
        else:
            data = path.read_bytes()
            if len(data) < 1024 or not data.startswith(PNG_MAGIC):
                fail(f"{name}: og:image 不是有效 PNG（{len(data)} 字节）")
    elif page.name != "404.html":
        fail(f"{name}: 缺少 og:image")


def main() -> int:
    if not SITE.exists():
        print("docs/catalog 不存在，先跑 make site", file=sys.stderr)
        return 1

    htmls = sorted(SITE.glob("*.html"))
    if len(CATALOG_PAGES) < 13:
        fail(f"清单页只有 {len(CATALOG_PAGES)} 个，应为 13")
    for page in htmls:
        check_page(page)

    index = (SITE / "index.html").read_text(encoding="utf-8")
    for page in CATALOG_PAGES:
        if f'href="{page.name}"' not in index:
            fail(f"index.html 未链接 {page.name}")

    # sitemap 覆盖全部页面，且指向本域
    sitemap = SITE / "sitemap.xml"
    if not sitemap.exists():
        fail("sitemap.xml 缺失")
    else:
        tree = ET.parse(sitemap)
        locs = [u.text or "" for u in tree.iter("{http://www.sitemaps.org/schemas/sitemap/0.9}loc")]
        expected_pages = [SITE / "index.html"] + CATALOG_PAGES
        if len(locs) != len(expected_pages):
            fail(f"sitemap 有 {len(locs)} 条，应为 {len(expected_pages)} 条（不含 404）")
        for loc in locs:
            if not loc.startswith(HOST + "/"):
                fail(f"sitemap URL 不在 {HOST}: {loc}")
        for page in expected_pages:
            if f"{HOST}/{page.name}" not in locs:
                fail(f"sitemap 缺少 {page.name}")

    # feed 的链接必须真实存在
    feed = SITE / "feed.xml"
    if not feed.exists():
        fail("feed.xml 缺失")
    else:
        tree = ET.parse(feed)
        links = [el.get("href", "") for el in tree.iter("{http://www.w3.org/2005/Atom}link")]
        links = [l for l in links if l.startswith(HOST)]
        if not links:
            fail("feed 没有指向站点的条目")
        for link in links:
            if not (SITE / link.rsplit("/", 1)[-1]).exists():
                fail(f"feed 链接指向不存在的页面 {link}")

    # robots 必须指向 sitemap
    robots = SITE / "robots.txt"
    if not robots.exists():
        fail("robots.txt 缺失")
    elif "Sitemap:" not in robots.read_text(encoding="utf-8"):
        fail("robots.txt 未声明 Sitemap")

    if failures:
        print("站点检查未通过：", file=sys.stderr)
        for f in failures:
            print("  ✗ " + f, file=sys.stderr)
        return 1
    print(f"site: OK（{len(htmls)} 页 + sitemap/feed/robots，内部链接与分享图齐全）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
