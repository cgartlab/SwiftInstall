# Round 39 · 静态清单页的完整性门禁

> 日期：2026-11-21

## 为什么

`docs/catalog` 是唯一要公开部署的产物，之前的护栏只有"生成数量对不对"（`check-docs` 数文件）。
真正会坏的是：某页漏生成、内部链接指空、分享图丢了、meta 缺失——这些部署后才被发现。

## 新增 `scripts/check-site.py`

逐页校验：

- `<html lang="zh-CN">`、`<title>`、meta description、唯一 `<h1>`、无 `<script>`；
- 无重复 `id`；
- 所有内部 `href`/`src` 指向的文件真实存在；
- `og:image` 指向的文件存在（404 按既有约定豁免）；
- 索引页链接全部 13 个清单页；
- `sitemap.xml` 覆盖索引 + 13 页（不含 404），且 URL 都在 `cgartlab.com/catalog`；
- `feed.xml` 的 Atom `link href` 都能落到真实页面；
- `robots.txt` 声明 sitemap。

已接进 `make verify`。

## 顺手修的两处

| 问题 | 处理 |
|---|---|
| 404 页没有 meta description | 补上（仍保持 noindex，按 `Test404Head` 的既有约定不放 og:image） |
| 检查器初版把 404 算进 sitemap、用 RSS 方式读 Atom | 按实际结构修正：sitemap = 索引 + 13 页；feed 读 `link href` |

## 验证

```
python3 scripts/check-site.py   site: OK（15 页 + sitemap/feed/robots）
make verify                     全绿（site 检查已包含）
make site-og                    产物重新生成、与检查器一致
```
