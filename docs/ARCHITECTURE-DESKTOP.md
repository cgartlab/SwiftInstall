# SwiftInstall 桌面化架构设计

> 参考项目：[`yetone/magpie`](https://github.com/yetone/magpie)（MIT）· 版本基准：本文件基于 2026-11-30 的 magpie `main` 与本机实测
> 结论：**可以做。已在本机实测验证可行性与体积。** 本文给出目标架构、取舍与分阶段落地路径。

---

## 0. 结论先行

**现在的问题**：`sis gui` 起一个本地 HTTP 服务，然后 `openBrowser()` 打开用户的**系统浏览器标签页**。用户看到的是 Edge/Chrome 里多出来的一张网页——有地址栏、有书签栏、和几十个标签挤在一起、关掉浏览器就"退出"了产品。它不是"软件"，是"一个网页"。

**要做的**：一个 Go 二进制，内含**自己的原生窗口**（用系统自带的 WebView2，不打包浏览器内核），同时保留浏览器模式、TUI、CLI 三条通路，**共用同一套 HTML/CSS/JS 与同一个 `http.Handler`**。这正是 magpie 的做法，也是 VS Code / Obsidian / Slack 之外的"轻量派"做法。

**已经实测（本机 Windows/amd64，详见 §6）**：

| 事实 | 实测值 |
|---|---|
| 原生窗口能否免 cgo 交叉编译 | ✅ 能（`CGO_ENABLED=0`） |
| 带原生窗口的二进制体积 | **9.5–11 MB** |
| 对比：现在纯 CLI 裸构建 | 12.7 MB（加 `-s -w` 后 9.0 MB） |
| 运行时是否打包浏览器 | ❌ 否，用系统 `msedgewebview2.exe` |
| 窗口是否真实出现 | ✅ 标题、句柄、标准 Windows 标题栏均验证通过 |

**关键判断：加原生窗口几乎不增加体积（≈ +0.5～2 MB），因为它不打包浏览器。** 这是与 Electron（80–150 MB）的根本区别。

---

## 0.1 实施进度（2026-12-01 更新，v0.5.0 已随版本发布）

**P0 与 P1（Windows）已实现并跑通。**

| 项 | 状态 |
|---|---|
| `internal/gui/handler.go` — `NewHandler()` 单一 handler | ✅ 窗口与浏览器共用同一份 |
| 资产拆分（`assets_embed.go` / `assets_packed.go`）+ `build/assetpack` | ✅ 两种模式测试均绿 |
| 打包后 zip 体积 | 160.9 KB → **65 KB** |
| `internal/desktop`（`gui` 标签门控；无该标签时清晰降级） | ✅ |
| `sis app` / `sis web` / `sis gui`（有窗口则开窗口，否则开浏览器） | ✅ |
| 双击时隐藏多余控制台（从终端启动则不动） | ✅ |
| Windows 原生窗口渲染完整 UI | ✅ 见 [`screenshots/desktop-window.png`](screenshots/desktop-window.png) |
| 体积 | CLI 版 **9.02 MB** / 桌面版 **14.52 MB** |
| 运行时内存 | **44 MB**（含 WebView2 宿主） |
| CI 守护 | windows job 编译 `-tags gui`、校验 `packedassets`、体积预算 25 MB |

**已完成**（0.5.0）：托盘（`tray.go`）、单实例（`single_windows.go`）、Windows 的 `sis://` 导入（`protocol_windows.go`）、WebView2 缺失回退（开窗前检查 + 弹框给下载页）、`sis update` 自动更新（`internal/update`）。

**尚未做**：macOS/Linux 桌面构建（`release.yml` 只编 Windows 桌面版）、macOS 上的 `sis://`、代码签名。

> 实施中修掉一个只有打包形态才有的真实 bug：zip 条目的 `Stat().Name()` 为空，`http.FileServer` 因此拿不到扩展名，`styles.css` 以 `text/plain` 下发，浏览器拒绝应用样式——窗口里是裸 HTML，而所有测试仍然通过。已修复并有专门回归测试（`internal/gui/assets_packed_test.go`）。

---

## 1. magpie 调研结论（有据可查）

| 维度 | magpie 的做法 | 证据 |
|---|---|---|
| 桌面窗口 | **Wails v3**（`wailsapp/wails/v3`），用系统 webview：Windows=WebView2、macOS=WKWebView、Linux=WebKitGTK | `go.mod`、`internal/gui/app.go` |
| 体积 | 「一个二进制，桌面版约 30 MB，Mac 下载 15 MB；终端版不到 30 MB」 | `docs/reference.md` |
| 界面技术 | **纯 HTML/CSS/JS，不引入前端框架** | 第三方评测 + `internal/gui/assets/` |
| 多形态 | 同一个程序：托盘图标、下拉面板、主窗口、`magpie web`（浏览器）、`magpie tui`（bubbletea）、CLI | `--help` 输出 |
| 单一 handler | `application.AssetOptions{Handler: <http.Handler>}` —— 同一份 handler 既喂给原生窗口，也喂给浏览器模式 | `internal/gui/app.go` |
| 资产生成 | 发布版把 `assets/` 打成 **一个 zip 再 embed**（`build/assetpack`），「脚本和样式缩到四分之一」 | `Makefile`、`build/assetpack/main.go` |
| 构建标签 | `production` / `nogui`（终端版，`CGO_ENABLED=0` 任意交叉编译）/ `packedassets` / `gtk3` | `Makefile` |
| Windows 细节 | `-H windowsgui`（无黑框）、go-winres 注入图标/版本/**DPI manifest**、WebView2 用户数据目录区分便携/安装、**WebView2 缺失时弹系统对话框而不是静默退出**、`.com` 控制台启动器 | `Makefile`、`internal/gui/webview2*.go`、`internal/update/com.go` |
| 省内存 | 面板/主窗口**首次打开时才创建**（否则白占 ~67 MB 的 WebContent 进程） | `internal/gui/app.go` |
| 单实例 | 第二次启动把参数交给已在跑的实例并退出 | `SingleInstance:` |
| 开发体验 | UI/后端/控制分开端口，改 Go 只重启后端、窗口不关；改前端窗口自动刷新 | `Makefile` 的 `dev` |
| UI 测试 | Playwright 跑真实页面（Chromium + WebKit） | `internal/gui/tests/*.test.cjs` |
| 协议链接 | `magpie://` —— 别人发来的链接点一下就能**导入配置** | `--help`、`internal/gui/importlink.go` |

---

## 2. 现状与目标差距

| 能力 | 现状（v0.5.0） | 目标 |
|---|---|---|
| 界面 | 浏览器标签页 | **自己的原生窗口** + 托盘 |
| 进程模型 | 每次 `sis gui` 起一个服务器 | 单实例：再按一次聚焦已有窗口 |
| 浏览器模式 | 就是默认模式 | 保留，作为 **WSL / 服务器 / 局域网 / 分享** 通路 |
| TUI | 已有（bubbletea） | 保留 |
| CLI | 已有 | 保留，且**不被 GUI 依赖拖累**（`nogui` 标签） |
| 资产 | `go:embed assets`（160.9 KB） | 保留 embed，发布版加 zip 打包 |
| Windows 观感 | 双击 exe 弹黑框控制台 | 无黑框、有图标、DPI 正确、任务栏正常 |
| 分享清单 | 导出 YAML 文件 | **`sis://` 链接一键导入**（把"分享"变成传播闭环） |

**已有优势（不用重做）**：`internal/gui/gui.go` 已有 `routes(sub fs.FS) *http.ServeMux` —— 这就是接缝。把它提升成一个 `http.Handler` 工厂，原生窗口与浏览器模式即可共用，**不需要重写任何页面**。

---

## 3. 目标架构

```
                    ┌─────────────────────────────────────┐
                    │        internal/gui/handler.go      │
                    │  NewHandler(opts) http.Handler      │  ← 唯一真相
                    │   · 静态页（embed / zip）            │
                    │   · JSON API（/api/*）              │
                    │   · SSE 进度（/api/run）             │
                    └───────────┬─────────────┬───────────┘
                                │             │
                 ┌──────────────▼──┐      ┌───▼─────────────────┐
                 │ internal/desktop│      │ 浏览器模式           │
                 │  Wails v3 原生壳 │      │ sis web [--lan]     │
                 │  窗口 + 托盘     │      │ （WSL/服务器/分享）   │
                 └──────────────┬──┘      └─────────────────────┘
                                │
                    ┌───────────▼───────────┐
                    │ internal/backend/...  │  既有安装器引擎
                    │ internal/audit/...    │  既有体检
                    │ internal/toollist/... │  既有清单
                    └───────────────────────┘

     另有：internal/tui（终端）、internal/cli（Cobra 命令）——都不依赖 GUI
```

### 包结构（新增部分）

```
internal/gui/
  handler.go          ← 新：NewHandler(opts) http.Handler（从 routes() 提升）
  assets_embed.go     ← 新：//go:build !packedassets   go:embed assets
  assets_packed.go    ← 新：//go:build packedassets    解压 zip（懒加载）
  assets.zip          ← 发布构建产物（不入库）
  assets/             ← 现有页面，原样保留
internal/desktop/
  app.go              ← //go:build gui       Wails 应用、窗口、托盘
  tray.go             ← //go:build gui       托盘菜单（体检/安装/打开窗口/退出）
  window_windows.go   ← //go:build gui && windows   DPI、WebView2 检测与友好提示、用户数据目录
  noop.go             ← //go:build !gui      返回"此构建无原生窗口，请用 sis web"
build/assetpack/main.go ← 新：把 assets/ 打成 zip
```

### 构建矩阵

| 产物 | 用途 | 命令 | 预期体积 |
|---|---|---|---|
| `sis.exe`（GUI） | Windows 桌面主形态 | `CGO_ENABLED=0 GOOS=windows go build -tags production,packedassets -trimpath -ldflags="-s -w -H windowsgui"` | **≈10–12 MB** |
| `sis`（CLI 全平台） | 终端 / CI / 服务器 | `CGO_ENABLED=0 go build -tags nogui,packedassets ...` | ≈9 MB |
| `sis`（macOS 桌面） | 原生窗口 | `go build -tags production,packedassets`（cgo，WKWebView 走系统框架） | ≈12 MB |
| `sis`（Linux 桌面） | 原生窗口 | `-tags production,gtk3`（需 WebKitGTK 4.1） | ≈13 MB |
| `sis web` | 任意平台 | 同一二进制，无需 GUI 依赖 | — |

> Linux 需要系统装 WebKitGTK，故发行策略：**Windows / macOS 给桌面版；Linux 给 CLI + `sis web`**（magpie 也是这么降级的）。

---

## 4. 关键设计决策

### D1 为什么是 Wails v3，不是别的

| 方案 | 体积 | 打包浏览器 | 跨平台窗口 | 风险 |
|---|---|---|---|---|
| **Wails v3**（magpie 选它） | 小 | 否（系统 webview） | ✅ | beta 阶段 API 变动 |
| Wails v2 | 小 | 否 | ✅ | 成熟但 API 老，托盘/多窗口弱 |
| Tauri | 小 | 否 | ✅ | 需引入 Rust 工具链，与 Go 项目割裂 |
| 手写 `go-webview2` | 最小 | 否 | ⚠️ Windows 只有，mac/Linux 要自己补 | 全自己维护，不划算 |
| Electron | 大 | **是** | ✅ | 与"轻量"目标相反 |

**选 Wails v3**：唯一被大规模真实产品（magpie）验证过、且与 Go 项目天然契合的方案。它已替我们处理了 WebView2 生命周期、DPI、托盘、单实例这些坑。

### D2 版本锁定与 Go 版本（实测结论）

- `wails/v3` **最新 v3.1.0 要求 Go 1.26**；**v3.0.0-beta.24 只需 Go 1.25**。
- 本项目当前 `go 1.25.0`，本机 Go 1.25.0。
- 实测：**`beta.24` + Go 1.25 编译通过**（10.95 MB）；`v3.1.0` 会自动下载 Go 1.26 工具链（9.52 MB）。
- **建议**：先锁 `v3.0.0-beta.24`（跟 magpie 同版本，风险最低，不动 CI 的 Go 版本）；等 Go 1.26 进 CI 后再升 `v3.1.0`。

### D3 澄清：这里的"原生界面"是什么

Wails 的窗口是**真窗口**（标准 Windows 标题栏、任务栏、Alt-Tab、DPI、托盘），但**里面的内容是 HTML/CSS/JS**，用系统 WebView2 渲染。

- 它不是 Win32/WinUI 原生控件（按钮、列表都用系统控件重画）。
- 它与"浏览器标签页"的区别是**产品性的**：有自己的窗口、无地址栏、可单实例、可托盘、可从开始菜单启动、可有图标和版本信息。
- 对 SwiftInstall 这正是最优解：**现有 160 KB 页面一行不改就能变成桌面应用**，且把同一套页面继续供给 `sis web`。

### D4 CLI 优先：不能只做 `windowsgui`

SwiftInstall 本质是 CLI 工具（`sis install` / `sis audit` 是核心）。若把唯一二进制编成 `windowsgui` 子系统，**在 PowerShell 里运行 `sis install` 将没有任何输出**——这是不可接受的。

三条路，建议按顺序：

1. **v1（推荐先做）**：保持 `sis.exe` 为**控制台子系统**，`sis app` / `sis gui` 打开原生窗口。代价：双击 exe 会有一个控制台窗口（可启动后 `ShowWindow(SW_HIDE)` 隐藏，仅隐藏自己那个窗口，不影响从终端启动）。
2. **v2（成熟后）**：学 magpie 双文件——`sis.exe`（GUI 子系统，双击开窗口）+ **`sis.com`（控制台启动器，终端里 `sis` 解析到它，负责跑 CLI 并把输出交还终端）**。Windows 的 `PATHEXT` 让 `.com` 优先于 `.exe`，所以终端敲 `sis` 走 `.com`，双击图标走 `.exe`。
3. 不推荐：维护两个独立二进制（`sis.exe` CLI + `sis-app.exe` GUI）——用户需要记两个名字，且升级容易不同步。

> magpie 因为"开机托盘常驻"必须 windowsgui；SwiftInstall 是 CLI 优先，所以 v1 的折中更贴合我们的产品形态。

### D5 资产 zip 打包（照抄 magpie 的思路）

- 开发/测试：`//go:embed assets` 直接用目录（改完即生效，无构建步骤）。
- 发布：`build/assetpack` 把 `assets/` 压成一个 zip（png/ico/woff 用 store 不再压缩），`//go:build packedassets` 分支解压后**懒加载 + 缓存**。
- 收益：Windows/Linux 用户下载的是"裸二进制"，文本资产（HTML/CSS/JS ≈150 KB）压到约 1/4。
- 现在资产只有 160 KB，收益有限；但页面会继续长（截图、字体），**现在建立机制成本最低**。

### D6 单一 handler（已具备雏形）

把 `routes(sub fs.FS) *http.ServeMux` 提升为：

```go
// internal/gui
func NewHandler(opts Options) http.Handler
```

- 桌面：`application.AssetOptions{Handler: gui.NewHandler(...)}`
- 浏览器：`http.Server{Handler: gui.NewHandler(...)}` + 打开浏览器
- 两者**同一份 API、同一份页面、同一份行为**，不会出现"桌面版和网页版功能不一致"。

### D7 单实例 + `sis://` 协议（这是产品级收益）

- **单实例**：已开着窗口时再点图标 → 聚焦原窗口，而不是开第二个、第二个服务器、第二个进度状态。
- **`sis://import?url=…`**：朋友发你一条链接，点一下 → SwiftInstall 打开 → 确认导入他的清单。这让 `docs/GTM.md` 里"清单即传播物"从"导出文件"升级成"点链接即用"，是真正的传播闭环。
- 注册协议键涉及写注册表，**必须用户显式开启**（默认关闭），并在设置里可撤销。

### D8 WebView2 缺失的优雅降级

Windows 10 早期版本可能没有 WebView2 Runtime。magpie 的做法是：检测 → **弹系统原生对话框说明原因并给出安装链接** → 退出，而不是静默消失。

SwiftInstall 还要多做一层：**自动回退到 `sis web`（浏览器模式）**，让用户至少能用。

### D9 内存与懒创建

- 主窗口/托盘面板**首次打开时才建**，避免"启动即占几十 MB WebView 进程"。
- 实测 POC 进程 Working Set ≈ 69 MB（含 WebView2 宿主），与 magpie 同量级。
- 对比：Electron 同类应用通常 150–300 MB。

### D10 不引入前端框架

现有页面是原生 HTML/CSS/JS（160 KB）。**保持**。引入 React/Vue 会把资产从 160 KB 推到数 MB，并增加构建链，与"轻量"目标相悖。

---

## 5. 分阶段落地

| 期 | 内容 | 交付物 | 风险 |
|---|---|---|---|
| **P0** | 接缝重构：`routes()` → `NewHandler()`；`assets_embed.go`/`assets_packed.go` 拆分；`build/assetpack` | 纯重构，行为零变化，CI 全绿 | 低 |
| **P1** | `internal/desktop`（Wails 窗口）+ `sis app`；`nogui` 标签保证 CLI 不受影响；Windows 图标/DPI/无黑框 | Windows 原生窗口可用 | 中（Wails 引入） |
| **P2** | 托盘、单实例、`sis://` 导入、WebView2 缺失回退 | 产品级桌面体验 | 中 |
| **P3** | 三平台打包、代码签名、自动更新、Playwright UI 测试 | 可分发发行版 | 中高 |

**建议先做 P0 + P1**：P0 无风险且是基础；P1 一旦跑通，产品形态就从"网页"变成"软件"。

**每期的验证方式**（照 magpie 的严谨度）：
- `go build` + `go vet ./...` + `go test ./...`（含 `-tags nogui` 与 `-tags production` 两种）
- 交叉编译矩阵：windows/linux/darwin
- 体积预算守卫：GUI 二进制 > 20 MB 即失败（防止悄悄膨胀）
- 真机冒烟：窗口出现、页面可用、CLI 输出正常、退出干净

---

## 6. 实测证据（本机 Windows/amd64，2026-11-30）

### 6.1 环境
- Go 1.25.0 windows/amd64
- Wails v3.1.0（需 Go 1.26，自动下载工具链）与 v3.0.0-beta.24（Go 1.25）**均编译通过**

### 6.2 POC（最小可用：一个窗口 + 一个 HTML）

| 项目 | 值 |
|---|---|
| 构建方式 | `CGO_ENABLED=0 GOOS=windows go build -trimpath -ldflags="-s -w -H windowsgui"` |
| 二进制体积 | **9.52 MB**（v3.1.0）/ **10.95 MB**（beta.24） |
| 进程 Working Set | ≈ 69 MB |
| 窗口 | 标题 `SwiftInstall POC`、句柄有效、标准标题栏、最小化/最大化/关闭正常 |
| 渲染 | 系统 `msedgewebview2.exe` 子进程 |
| 控制台黑框 | 无（`-H windowsgui` 生效） |

截图：[`docs/screenshots/poc-native-window.png`](screenshots/poc-native-window.png)

### 6.3 现有项目基线

| 构建 | 体积 |
|---|---|
| `go build ./cmd/sis/`（现状） | 12.71 MB |
| `-trimpath -ldflags="-s -w"` | 9.02 MB |
| GUI 资产合计 | 160.9 KB |

**推论**：把 `-s -w` 与资产打包用上，再加原生窗口，最终 GUI 版约 **10–12 MB**——比现在的 12.71 MB 还小或持平。

---

## 7. 风险与缓解

| 风险 | 影响 | 缓解 |
|---|---|---|
| Wails v3 仍是 beta | API 可能变动 | 锁定精确版本（如 magpie 锁 beta.24）；把 Wails 接触面收敛在 `internal/desktop` 一个包里 |
| 引入 GUI 依赖拖累 CLI | CI 变慢、交叉编译变难 | `nogui` 构建标签隔离；CI 同时验两种构建 |
| Linux 需要 WebKitGTK | 分发复杂 | Linux 只发 CLI + `sis web`（已满足需求） |
| `windowsgui` 破坏 CLI 输出 | 终端里看不到 `sis install` 进度 | 走 D4 的 v1 折中（保留控制台子系统）或 v2 的 `.com` 启动器 |
| WebView2 缺失 | 窗口打不开 | D8 的检测 + 弹窗 + 回退 `sis web` |
| 体积悄悄膨胀 | 失去"轻量"卖点 | CI 加体积预算守卫 |

---

## 8. 验收标准（产品级）

1. 双击图标 → 出现**自己的窗口**（无地址栏、无浏览器标签），3 秒内可用。
2. 窗口内可完成：浏览清单 → 勾选 → 安装（含进度）→ 体检 → 导出清单，**全程不跳出浏览器**。
3. 同时 `sis install -f xxx.yaml` 在终端正常输出、退出码正确。
4. 再点一次图标 → 聚焦已有窗口，不产生第二个进程/服务器。
5. 关闭窗口后进程干净退出，无残留 `msedgewebview2`。
6. 安装包体积 ≤ 20 MB；空闲内存 ≤ 120 MB。
7. `sis web` 在无 GUI 环境（WSL/服务器）仍完全可用。

---

*本文档的事实部分（magpie 架构、体积、构建标签）均来自其仓库源码与文档；SwiftInstall 侧数据为 2026-11-30 本机实测。*
