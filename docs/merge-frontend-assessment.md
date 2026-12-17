
## 前端合并的实测评估（2026-12-17 补）

「搬 p1 的新前端」这句在纸面上是「换一套前端」，实测下来不是等价替换——**p1 的 SPA 是另一种设计，不是本分支前端的超集**。下面是把两边的 `index.html` / `ui/shell.js` 读过之后量出来的差距。

### 结构

| | 本分支 | p1 |
|---|---|---|
| 形态 | 多页：7 个 HTML 路由 | 单页：`index.html` + 客户端视图切换 |
| 文件 | 19 个（`app.js` / `styles.css` / 各页 `<style>` / `nav.js` / `cmdk.js` / `keys.js` / `updates.js`） | 5 个（`index.html` 169 行 + `shell.js` 1512 + `i18n.js` 627 + `components.css` 904 + `tokens.css` 104） |
| 路由 | 服务端 `mux.HandleFunc("/store")` 等 7 条 | 单条 `/{$}`，视图在客户端切 |
| 国际化 | 无（文案写死在 HTML/JS 里） | 有（`i18n.js`，`data-i18n` 属性驱动） |

### 视图对照

| p1 视图 | 本分支页面 | 说明 |
|---|---|---|
| `library` | `index` | 清单 |
| `discover` | `store` | 软件库 |
| `scan` | `audit` | 环境体检 |
| `decide` | `swap` | 平替决策 |
| `health` | `health` | 系统自检 |
| `share` | `share` | 分享 |
| — | **`toollists`** | **p1 没有这一页**：精选清单的浏览 / 导入 / 导出 |
| — | **`settings`** | p1 有 14 处 `settings` 字样，但没有独立视图 |

### 会丢的三件事

1. **精选清单页（`toollists`）**。导入 / 浏览 / 导出内置与第三方清单的入口。p1 的 `shell.js` 里有 10 处 `toollist` 调用，但只用于 `library` 视图的数据来源，没有独立的浏览/导入界面。
2. **AI 补全（`explain` / `ai_desc`）**。p1 的 `shell.js` 里 `explain` 与 `ai_desc` 出现 **0 次**，`/api/explain` 完全没被调用。
3. **动态图标**。本分支走 `/api/icon`（运行时从 npm / GitHub 解析，带 7 天 HTTP 缓存 + localStorage，第 88 轮专门修过「19.7 秒批量接口 + 重绘丢结果」）。p1 改用 **30 个静态 SVG**（`/icons/<slug>.svg`）+ 一张手写的 `ICONS` 映射表。**覆盖范围从「任意包」缩到「映射表里这 30 个」**。

### 换过去的代价

本分支在这一套前端上做的修复，全部要在新 SPA 上重做：

- 无障碍：53 个复选框 `aria-label`、命令面板 / 预设输入框的名称、品牌链接名称（8 页 123 项 → 0）
- 键盘：「跳到操作栏」跳转链接（100 多次 Tab → 1 次）+ `nav.js` 插入顺序那个坑
- 对比度：暗色主题 100 处不达 AA（最差 1.16:1）→ 0；`--on-accent`、`--red-soft`、`--green-hi` 那批暗色令牌
- 错误态：`jsonOK()`（5xx 被渲染成「空结果」的那 20 处）
- 图标缓存：localStorage + 旧版本 key 清理 + 单条 800ms 上限

### 建议的两条路

**A. 整块换 SPA（原决定）**：拿到 i18n 和更现代的架构，代价是上面三件事要补回来 + 五类修复重做，工作量大，且静态图标是**功能缩水**不是重构。

**B. 保留多页前端，只搬 i18n**：把 p1 的 `i18n.js` 与 `data-i18n` 机制接到现有 7 个页面上。拿不到单页架构，但**不丢任何功能**，工作量小得多，五类修复一条都不用重做。

> 实测依据：`git show p1-content-backup:internal/gui/assets/ui/shell.js` 与 `.../index.html` 的视图列表、API 调用清单、关键词计数。
