# Round 11 · 静态站补 SEO 基建与跨清单推荐

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 交付

| 项 | 说明 |
|---|---|
| `sitemap.xml` | 传了 `--base-url` 才生成（没有域名时 `<loc>` 是假地址，宁可不生成） |
| `feed.xml` | Atom，每份清单一条 entry，`updated` 取清单里的月份补成 1 号 |
| OG / canonical | 每页有 `og:title` / `og:description` / `og:type`；有 `--base-url` 时加 `canonical` |
| 跨清单推荐 | 同一软件出现在多份清单时，条目下显示「也出现在：X · Y」，最多 3 个 |
| 文件名碰撞 | 净化后同名的清单加 `-2` 后缀，不互相覆盖 |

生成量：16 个文件（13 份清单 + 索引 + sitemap + feed），移动端 390px 渲染正常。

## 一个被截图抓出来的 bug

第一版跨清单推荐里，几乎每个条目都写着「也出现在：本清单」。

原因是在 `renderCatalog` 里，分类名用了 `name := cat`，**遮蔽了函数参数 `name`（清单文件名）**，
于是"排除自己"时比较的是分类名（如「开发」），永远不相等。

修法：分类变量改名 `catName`，并新增 `TestGenerateNoSelfCrossLink`——单清单页不允许出现「也出现在」。

这类 bug 单测不容易想到，是**打开截图看一眼**发现的。

## 验证

```
go test ./internal/site/     通过（含单清单无自指、跨清单推荐、sitemap/feed 生成、文件名碰撞）
go test ./...                14 包全绿
regression                   PASS=28 FAIL=0
verify / lint                0 问题
site --base-url              16 个文件生成
```

## QA 第十轮的修复

| 级别 | 问题 | 处理 |
|---|---|---|
| P2 | 长 token（winget id、URL）在 360px 撑破布局 | `overflow-wrap:anywhere` 加到 body 与列表项；用 110 字符 token 在 360px 截图验证已换行 |
| P3 | 清单 id 叫 `index` 会覆盖索引页 | `index / feed / sitemap` 列为保留名，冲突时加 `-catalog` |
| P3 | `updated` 未转义可能写出非良构 XML | sitemap/feed 全部走 `xml.EscapeText`，并加特殊字符测试 |
| P3 | `playbook.summary` 没渲染 | 折叠标题优先用 summary，没有才退回 why |
| P3 | 平台标签只认 Windows/macOS | 加 `platformLabel()`，未知值原样输出 |
| P3 | 无 BaseURL 时 feed 链接是根绝对路径 | 无 BaseURL 时用相对文件名 |
| P3 | 产物跨日不可复现 | 加 `--now` 与 `SOURCE_DATE_EPOCH`；`docs/catalog` 固定用 2026-11-21 生成 |
| P3 | 输出目录预置 symlink 可写到目录外 | 写文件前 `Lstat`，遇到符号链接拒绝 |

## 重新生成（务必带 base-url）

```bash
go run ./cmd/sis toollist site --out docs/catalog \
  --base-url https://cgartlab.com/catalog --now 2026-11-21
```

不带 `--base-url` 会抹掉 canonical、sitemap 也不会更新。

## 未做

- **分享图**（社交平台要 PNG，需要另做渲染）。
- 部署（没改 GitHub Pages 配置）。
- feed 里没有「本次新增了哪些软件」的差异，只有清单更新时间。
