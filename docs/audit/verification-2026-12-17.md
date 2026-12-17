# 运行时与体验验证 — SwiftInstall

**基线**：`HEAD 194aa35`（分支 `feat/icon-gear-liquid-glass`，main + 118 提交）
**方式**：不用静态阅读，而是**从用户视角真跑一遍**——CDP 驱动真实 Chromium 抓无障碍树、量对比度、模拟键盘、切主题与缩放；CLI 用隔离的用户目录真跑命令；macOS 由另一台机器上的会话在真机上验。
**与 `docs/audit/*.md` 的区别**：那 7 份是代码审计（读代码推结论）。本文是运行时验证——**下面每一项都附了实测数字**，修前修后都量过。

## 整体判断

代码审计这条线已经收敛：连续多轮只能挖到文案、注释、守卫精度这一级的问题。但**换到运行时视角，每个新维度都有真问题**——四轮里分别测出 123 个无名控件、100 多次 Tab 才到操作栏、100 处对比度不达标、服务端错误被渲染成空结果。静态审查有天花板：它看得见「代码在做什么」，看不见「用户实际看到什么」。

## 已验证干净（无问题，仅记录结论）

| 维度 | 方法 | 结果 |
|---|---|---|
| 200% 缩放（WCAG 1.4.10） | 7 页 × 100/150/200% 三档，用 `setDeviceMetricsOverride` 缩视口 | **0 横向溢出、0 裁切文字**；200% 下侧边栏收起、按钮换行，`#install`/`#uninstall`/`#search` 仍在视口内 |
| 加载性能 | CDP `Network` + `Performance` | `/` 70 请求 212 KB **FCP 36ms**；`/store` 20 请求 166 KB FCP 40ms；`/toollists` 31 请求 115 KB FCP 28ms |
| 安装计划响应 | 选中全部 53 项打 `/api/plan` | **1.5s**（就是一次 `winget list`），配合「正在生成计划…」等待态可接受 |
| SSRF（`/api/toollist/import-url`） | 8 种向量实测 | 全部 400：`http://` / `file://` 按协议拦；`127.0.0.1`、`localhost`、`169.254.169.254`（云元数据）、`10.0.0.1`、`[::1]`、`192.168.1.1` 按内网拦；重定向二次校验 |
| 焦点陷阱 | 现有 `ui-check.mjs` | Tab 循环、Shift+Tab 反向、Esc 关闭、危险弹层默认焦点在取消、Enter 不确认——都已覆盖并通过 |
| 并发保护 | `go test -race ./...`（CI ubuntu job） | CI 绿 = 无数据竞争 |
| 交叉编译 | 4 平台 `-trimpath -ldflags "-s -w"` | linux/amd64 9.55 MB、windows/amd64 10.11 MB、darwin/arm64 9.19 MB、darwin/amd64 9.77 MB，`sis version` 报 tag 正确 |
| 用户目录污染 | 快照 `%APPDATA%\sis`、`%LOCALAPPDATA%\sis` 等 890 个文件后跑全量测试 | **0 改动** |

## 已发现并修复

每一项都记录了修前实测、修后实测，以及（多数情况下）反向验证。

### 无障碍：8 个页面的问题项 123 → 0

`Accessibility.getFullAXTree` 找「可交互但无可访问名称」的节点。

| 根因 | 修前 | 修法 |
|---|---|---|
| 清单里 53 个复选框无任何名称 | 读屏器只念「复选框」 | `aria-label="选择 <软件名>"` |
| 命令面板输入框只有 placeholder | placeholder 不是可靠名称 | `aria-label="搜索命令"` |
| 品牌链接名称是空的 | 文字被 CSS `display:none`、图片 `alt=""` | `aria-label="SwiftInstall 首页"` |
| 预设名称输入框只有 placeholder | 同上 | `aria-label="预设名称"` |

复测：8 页全 0（无名控件 / 缺 alt / 未关联 label / 缺 lang）。修前 123 项的构成：/ 页 54 个无名控件 + 55 个未关联 label 的复选框，其余 7 页各 2 项。

### 键盘：从复选框到「安装所选」要按 100 多次 Tab

Tab 顺序本身正确（品牌 → 导航 → 工具 → 搜索 → 每行复选框 + 整行）。但 53 个包每个占两个停靠点，而操作栏在列表**之后**（`#list` 186 行、`.actions` 197 行）。实测 40 次 Tab 内到不了。

按 WCAG 2.4.1 加跳转链接 `<a class="skip-link" href="#actionbar">跳到操作栏</a>`。

坑：`nav.js` 用 `insertBefore(header, body.firstChild)` 把导航插到 body 最前面，跳转链接被挤到第二位——第一版实测第 1 个 Tab 停在品牌链接上，功能等于没用。改成插在 `.skip-link` 之后才生效。

### 对比度：100 处不达 WCAG AA，最差 1.16:1

逐页量文本与其**真实背景**（逐层混合祖先背景），亮/暗两套主题 × 7 页。

```
dark /health  1.16:1 (需 4.5)  "平台"  fg=rgb(236,231,220) bg=rgb(251,248,241)
```

浅色文字压在浅色卡片上，基本看不见。两层根因：

1. **5 个子页面各自硬编码浅色调色板**（`audit`/`health`/`share`/`swap`/`toollists` 在各自 `<style>` 里写 `:root{--card:#FBF8F1; …}`），而 `styles.css` 的暗色块里没有这些名字 → 深底 + 浅卡片 + 暗色主题文字。
2. **页面里的暗色覆盖用 `@media (prefers-color-scheme: dark)`**，认系统设置、不认手动选的主题。全仓库 15 处这种写法。

修法：两套值都收进 `styles.css`；补 `--on-accent` 的暗色值（白字配浅绿按钮 2.21:1）；`--faint`/`--muted` 微调。

复测：**14 个「页面 × 主题」组合全部 0 处不达 AA**。

> 仓库里本来就有 `contrast_test.go` 和 `palette_test.go`，但它们是「值固定」型的——`palette_test` 甚至规定「页面取值必须出自 styles.css」，这条规矩正好把缺失的名字点了出来。静态测 token 值测不出「浅卡片 + 深文字」的组合，这是静态审查的盲区。

### 错误状态：服务端 5xx 被渲染成「空结果」

用 CDP `Fetch` 域拦截 `/api/state` 返回 500：

```
列表区: (空)     backend: 未识别     0 总数 0 已安装
```

和「清单本来就是空的」一模一样，**没有任何提示**。但错误处理代码本身写得很好（有「安装清单没加载出来 + 原因 + 重新加载 + 打开系统自检」的空状态），只是它挂在 `catch` 上——而 5xx 的响应体是合法 JSON，`r.json()` 不抛。根因一句话：**没检查 `r.ok`**。

全站 20 处 `.then(r => r.json())` 同病，最误导的三处：`/api/status` 挂了显示「全都未安装」、`/api/outdated` 挂了显示「没有可更新」、`/api/search` 挂了显示「没搜到」。

修法：`jsonOK(resp)` 非 2xx 抛出，改了 7 个关键调用点。其余 13 处自己检查了 JSON 里的 `r.error`（本仓库的约定是业务错误 → 200 + `{error}`，基础设施错误 → 5xx），或失败无害。

### 图标：冷启动一张都不显示

两个问题叠加：① 批量接口被少数需联网解析的图标拖住——缓存命中一条 42ms，53 条整批 **19.7 秒**；② 客户端按 `isConnected` 判断要不要贴图，而这 19.7 秒里列表已被重绘、元素已脱离文档，**整批结果全丢**。

实测改前 `imgs=0 / mono=53`，改后 `imgs=52 / mono=26`。再加 localStorage 持久化后，连开三次 `mono = 26 / 18 / 13`（改前 53/53/53）。

### winget：ID 大小写敏感，装和卸都受影响

`winget --exact` 是大小写敏感的，而清单写法常和 winget 记的不一样（清单 `Filosottile.Mkcert`、winget `FiloSottile.mkcert`）。实测 3 个对照全对不上：卸载报「找不到与输入条件匹配的已安装程序包」，安装报「找不到与输入条件匹配的包」——**这两个包在 Windows 上从来装不上**。

`IsInstalled` 也有同样问题，且顺带修掉「查 `git` 被 `git-lfs` 命中」的子串误判。修复后用 `--dry-run` 端到端验证（无副作用）：大小写不一致的两个判为「重新安装」，不存在的判为「安装」。

### macOS：真机验证的三件事

| 项 | 修前（真机） | 修后（真机） |
|---|---|---|
| 安装实时进度 | 5.3 秒中间一行输出都没有 | 0.62s / 0.98s / 3.46s 三条 `==>` 逐条出现，ESC 字节 0 |
| 更新功能 | 列不出可用版本、点升级报「当前后端不支持升级」 | 49 条（45 formula + 4 cask）与 `brew outdated --json=v2` 逐条一致 |
| 体检认 cask | `brew list` 只列 formula，cask 应用全被当成未安装 | 分两个渠道查询，cask 全部识别 |

### 其他

| 项 | 内容 |
|---|---|
| 测试污染用户目录 | `internal/cli` 测试一直在往用户真实诊断日志里写（`%LOCALAPPDATA%\sis\logs`），日志里出现过测试进程写的 `sis llm set --api-key sk-TESTLEAK…`。加 `TestMain` 全包隔离后实测 0 增长 |
| 断言陈旧的 assets.zip | `packedassets` 测试会因 zip 陈旧报出「命令面板会消失」这类假故障。加内容比对（CRC32）守卫 |
| 重试不判永久失败 | 「源里没有这个包」仍在重试，用户白等 `RetryCount × RetryDelay` 秒。新增 `backend.IsPermanent` |
| 同 id 不同 source 被静默丢弃 | 清单里两条同 id 不同 source 时第二条无声消失。改为解析阶段给出警告 |
| `residue --purge` 前的误导文案 | 表尾无条件写「SwiftInstall 不会删除任何文件」，而 `--purge` 紧接着就要删 |
| 升级中断 / 缓存不刷新 / 字段名不符 | 升级路径漏了 `WithoutCancel`、状态缓存失效、`duration` 字段名 |
| 文档与实际不符 | 退出码 1→2、二进制体积、still-open 清单（六项里五项其实已做完）、「winget 不支持仓库搜索」（实测能搜） |
| 无障碍/对比度之外的文案 | 界面文案只对 Windows 成立（「只搜 winget」「随 Windows 的浅色/深色变化」「开始菜单与桌面快捷方式」） |

## 仍然开着的口子

| 项 | 状态 |
|---|---|
| 字号全是 px（149 处，0 处 rem） | 浏览器缩放已验干净（WCAG 1.4.4 由此满足），但用户在浏览器里调大**默认字号**不会生效。改 rem 是全局重构，需要逐页视觉复验，未做 |
| `sis://` 在 macOS 未实现 | `protocol_other.go` 明说仅 Windows |
| macOS / Linux 桌面产物 | `release.yml` 只编 `sis-desktop-windows-amd64.exe`；macOS 靠 `sis shortcut` 本地生成 `.app`，发布包里没有 .dmg |
| 代码签名 | 用户明确说暂时不做 |
| `@media (prefers-color-scheme)` 15 处 | **查下来基本不是问题**：`:root[data-theme="dark"]` 的优先级（0,2,0）高于页面 `:root`（0,1,0），那些 media 块在手动深色下被 styles.css 盖住了。实测「系统深色 + 手动深色」vs「系统浅色 + 手动深色」，逐元素比 backgroundColor / color / borderColor / boxShadow 等 11 个属性，`/`、`/store`、`/health`、`/settings`、`/swap` 全 0 差异。真正漏的只有两个 token：`--red-soft` 与 `--green-hi`（暗色值只在页面的 media 块里），已补进 styles.css |
| 分支未合并 | `feat/p1-content`（116 提交，Mac 上开发）与本分支（231 提交）从 v0.4.0 分开，冲突 32 个文件。**需要产品方向决策** |

## 复现方式

所有探测脚本都是 CDP 驱动，没有留在仓库里（一次性验证工具）。核心手法：

- 无障碍：`Accessibility.enable` + `getFullAXTree`，按 role 过滤交互型节点、看 `name.value` 是否为空
- 对比度：读 `getComputedStyle().color` 与逐层混合的祖先 `backgroundColor`，按 WCAG 相对亮度公式算比值
- 缩放：`Emulation.setDeviceMetricsOverride` 缩视口宽度模拟 100/150/200%
- 键盘：`Input.dispatchKeyEvent` 发 Tab/Space/Enter，每步读 `document.activeElement`
- 错误状态：`Fetch.enable` + `Fetch.fulfillRequest` 注入 4xx/5xx
