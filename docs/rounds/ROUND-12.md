# Round 12 · 分享图（1200×630）

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 做法

不引入 Go 绘图依赖，也不需要内嵌中文字体：把同样的 HTML 卡片交给本机已有的 Chrome/Chromium
用 headless 截图成 PNG。字体用系统字体，中文渲染自然。

- `sis toollist site --og-image`：为每份清单额外渲染 `<id>-og.png`（1200×630）；
- `--chrome <path>` 或 `SIS_CHROME`：指定浏览器；不指定则依次查 PATH 与 macOS 常见安装路径；
- 页面在 `--og-image` 模式下自动带 `og:image`（有 `--base-url` 时是绝对地址）。

卡片内容：品牌名、清单标题、受众、前 6 个软件（名称 + 用途）、条目/平替数量与更新月份。

## 两个实现细节

- **file URL 必须绝对**：第一版拼 `"file://"+相对路径`，Chrome 直接报 `ERR_INVALID_URL`，
  一张图都没生成。改用 `url.URL{Scheme:"file"}` 生成 `file:///...` 才对。
- **渲染后删除中间 HTML**：`<id>.og.html` 只是给 Chrome 的输入，生成完就删，不留在产物目录。

## 验证

```
go test ./internal/site/     通过（含 ogHTML 转义、无效 SIS_CHROME、真实渲染）
site --og-image              13 张 PNG，约 800 KB；docs/catalog 总计 1.0 MB
og:image                     av.html 等页面已带
```

## QA 第十二轮修复

| 级别 | 问题 | 处理 |
|---|---|---|
| P1 | 没 Chrome 时会先写出带 `og:image` 的页面，再在渲染阶段报错 | 先探测浏览器，确认可用后才落盘；实测无 Chrome 时目录里 0 个文件 |
| P1 | 索引页引用 `index-og.png`，但该文件从不生成 | 新增 `OGIndexImage`，索引页现在有自己的分享图（含清单数量与前 6 份清单标题） |
| P2 | 长标题在 630px 下被裁，底部统计消失 | 标题限 3 行、超出省略；列表区域 `overflow:hidden`；实测 4 行标题仍能看到统计行 |
| P2 | 显式 `--chrome` 非法路径仍先写页面 | `--chrome` 也做 `os.Stat` 校验，且在落盘前；实测 0 个文件 |
| P2 | 长标题在 flex 列里被压出"半截字" | `h1{flex:0 0 auto}`，重新渲染确认 3 行完整+省略号 |
| P3 | PNG 写入绕过符号链接防护 | 渲染前对目标 PNG 也做 `Lstat` 检查 |
| P3 | 分享图缺尺寸声明与 twitter 卡片 | 加 `og:image:width/height` 与 `twitter:card` |

## 未做 / 限制

- 需要本机有 Chrome/Chromium；没有时命令直接报错（不静默生成缺图页面）。
- 图片没有做平台专属裁切（Twitter 大图、微信分享卡的尺寸略有差异）。
- 没有把渲染接进 CI：CI 装 Chrome 会拖慢流水线，等真正需要自动更新图片时再加。
