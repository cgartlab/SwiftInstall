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

## 未做

- 部署（等你拍板）。
- 404 页没有搜索框（站点规模小，回索引足够）。
