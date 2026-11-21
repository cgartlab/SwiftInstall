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

## QA 第四十一轮后的加固

QA 用六类真实故障做变异（删页、断链、删分享图、删 sitemap 条、改坏 feed、删 robots 声明），
全部 exit 1，无误报，preflight 站点一致性未回归。它列出的覆盖漏洞里，这轮补了便宜且要紧的：

| 新增检查 | 变异验证 |
|---|---|
| canonical 恰好一条且等于 `cgartlab.com/catalog/<page>` | 改成 `example.com` → exit 1 |
| 标题两页不得重复 | — |
| og:image 若是绝对地址必须在本域；文件须是有效 PNG 且 >1KB | 0 字节/白图会被拦住 |
| 根相对链接按 `/catalog/` 前缀解析（`/catalog/x` → `docs/catalog/x`，其它根路径判为站外） | `/catalog/av.html` 通过；`/av.html` exit 1 |
| 页面内锚点必须有对应 id | — |
| 禁止 `<script src>` / 外部样式表 / 内联事件处理器 | — |

## QA 第四十二轮：我上一版把根相对路径修错了

第一版把 `/x` 直接拼到 `docs/catalog`，于是 `/catalog/av.html` 被解析成
`docs/catalog/catalog/av.html` ——合法链接被误拦，而 `/av.html`（线上不存在）反而通过。
这是**注释与实现不符**，谢谢 QA 抓住。

已改为按部署前缀解析：

- `/catalog/x` → `docs/catalog/x`
- `/catalog` → `docs/catalog/index.html`
- `/x` → 判为"站点之外"（线上不属于本目录）

同轮还修：缺 `<title>` 时给可读错误而不是 traceback；协议相对地址 `//cdn/x` 不再重复报两条；
外部资源检查扩到 `iframe/object/embed/video/source/audio`；CI 补 `toollist lint --all`。

## QA 第四十三轮：五项非阻塞项

QA 双向验到了修复（`/catalog/av.html` 通过、`/av.html` 失败），并列出五个 P3，一并收掉：

- 缺 `<title>` 时只报一条可读错误，且不再短路本页其余检查；
- `href=""` 判为错误；`href="?x=1"` 视为本页、跳过；
- 外部资源检查纳入 `srcset`；
- 解析结果必须落在 `docs/catalog` 内（`/catalog/../../x` 不能被放行）；
- 措辞改为「不在 `/catalog/` 部署目录内」，不再用容易误解的"站点之外"。

## 接进 CI

`.github/workflows/ci.yml` 新增一步，跑 `check-docs.sh`、`i18n-check.py`、
`check-contrast.py`、`check-site.py`。此前 PR 只改 `docs/catalog` 不会被 CI 拦。

## 验证

```
python3 scripts/check-site.py   site: OK（15 页 + sitemap/feed/robots）
make verify                     全绿（site 检查已包含）
make site-og                    产物重新生成、与检查器一致
```
