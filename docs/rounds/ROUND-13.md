# Round 13 · 静态站收尾：robots / 404 / 固化生成命令

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 交付

| 项 | 说明 |
|---|---|
| `robots.txt` | 始终 `Allow: /`；有 `--base-url` 时附带 `Sitemap:` 地址 |
| `404.html` | 静态 404 页（GitHub Pages / Cloudflare Pages 会自动使用），带「回到全部清单」 |
| `make site` | 固定带 `--base-url` 与 `--now`，不会再有人漏参数把 canonical 抹掉 |
| `make site-og` | 同上 + `--og-image --chrome`，一次产出页面与 14 张分享图 |

生成 32 个文件：13 份清单 + 索引 + 404 + sitemap + feed + robots + 14 张 PNG。

## 为什么把命令固化

前两轮实际踩过：

- 不带 `--base-url` 重新生成，会**抹掉 canonical**，sitemap 也不再更新；
- 不带 `--now`，页脚与 feed 的日期每天变，产物全量 diff。

`make site` 把这两个参数固定成 `BASE_URL` / `SITE_NOW` 变量（可覆盖），默认值就是线上值。
想完全复现历史产物，传 `SITE_NOW=2026-11-21`。

## 验证

```
go test ./internal/site/     通过（含 robots/404 断言）
make site-og                 32 个文件，14 张 PNG
robots.txt                   Sitemap 指向 https://cgartlab.com/catalog/sitemap.xml
404.html                     截图正常，按钮可用
go test -race ./...          14 包全绿
regression                   PASS=28 FAIL=0
```

## QA 第十三轮的修复

| 级别 | 问题 | 处理 |
|---|---|---|
| P2 | 404 页输出 `og:image=…/-og.png`（该文件不存在）、canonical 指向目录 | 404 改用专用头部：无 og、无 canonical，加 `noindex`；回链在给了 `--base-url` 时用绝对地址 |
| P2 | `make site`（不带 `--og-image`）会**删掉全部 15 页的 og:image**，PNG 变孤儿 | og 标记改为"文件存在就输出"，与本次是否渲染无关；实测 `make site` 后 av.html 仍有 og:image |
| P2 | `SITE_NOW ?= $(date +%F)` 默认每天变，"避免跨日 diff"的声明不成立 | 默认固定为 `2026-11-21`，需要新日期时显式传 |
| P3 | 没有 BaseURL 时旧 `sitemap.xml` 残留、指向生产域名 | 无 BaseURL 时删除旧 sitemap |

## 未做

- 部署（等你拍板）。
- 404 页没有搜索框（站点规模小，回索引足够）。
