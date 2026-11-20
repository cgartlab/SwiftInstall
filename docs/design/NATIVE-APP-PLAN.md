# 原生 macOS 应用：技术选型决策

> 状态：**待你决策**，不动手。
> 输入：Magpie 反向解剖（本机 0.1.4240）+ 我们现有代码（Go CLI + 零依赖 web 外壳）+ `UI-REFERENCES.md`（HIG 精确值）。
> 目标：把现在的「Go CLI + 浏览器 GUI」变成一个**双击就开的原生 macOS 应用**，同时保留 CLI 与可维护性。

---

## 一、先给结论

**推荐：Wails v2（Go + 系统 WebKit），一个仓库、一个二进制、双身份（GUI / CLI）。**
先做「外壳级原生」（阶段 A：原生窗口 + 菜单 + 拖拽 + 深链接 + 通知 + 公证 + 自更新），
再按需要做「原生增强」（阶段 B：菜单栏常驻、原生设置面板），**不建议**现在用 SwiftUI 重写。

理由一句话：我们的核心资产是 **Go 引擎 + 已经成型的 web 外壳**；Wails 恰好把这两样原样搬进原生窗口，
而 Electron 会多塞一个 Chromium 运行时、Tauri 会逼我们换 Rust 或挂 sidecar、SwiftUI 会让 UI 重写一遍并失去 Windows。

---

## 二、Magpie 到底是怎么做的（本机实测，不是传闻）

| 项 | 结论 | 证据 |
|---|---|---|
| UI 框架 | **Wails v2** | 二进制内含 `wails.io`、`wails.autostart`、`common:LowMemory`、`mac:MenuWillOpen` 等 Wails 运行时串；`strings` 命中 `Wails v2` |
| 语言/版本 | **Go 1.26.8** | 二进制含 `go1.26.8` |
| 架构 | arm64，单可执行文件 **87 MB** | `file`、`ls -la` |
| WebView | **系统 WebKit**（不打包 Chromium） | `otool -L` 链接 `WebKit.framework` |
| 应用形态 | **菜单栏应用**（无 Dock 图标） | `Info.plist` `LSUIElement = true` |
| 最低系统 | **macOS 12.0** | `LSMinimumSystemVersion` |
| 签名/公证 | **Developer ID + 已公证** | `codesign`: `Developer ID Application: … (LY7MVTUDZG)`；`spctl`: `accepted, source=Notarized Developer ID` |
| 深链接 | `magpie://`、`ccswitch://` | `CFBundleURLTypes` |
| CLI | **与 GUI 同一个二进制** | `~/.local/bin/magpie` → `/Applications/magpie.app/Contents/MacOS/magpie`，`magpie --version` → `0.1.4240` |
| 本地服务 | 本地 HTTP **gateway** | `~/.config/magpie/gateway.json` 键：`addr / pid / serves / started / version` |
| 内容层 | **文件化 library**（用户可改、agent 可改） | `~/.config/magpie/library/{skills,instruction-sets}`，**84 个 skill 目录**；`library.json` 索引；`icons/`、`backups/` |
| 更新 | **GitHub `/releases/latest` + 自建 AutoUpdate**（不用 Sparkle） | 二进制串命中 `/releases/latest`、`AutoUpdate`；无 `SUFeedURL`；`~/.config/magpie/last-version` |

### 值得抄的 6 个模式

1. **单二进制双身份**：双击 = GUI，带参数 = CLI。用户不用再区分「客户端」和「命令行」。
2. **文件化 library**：能力以文件形式存在用户目录，可被用户/别的 agent 读写 → 生态与可迁移性。
3. **本地 HTTP gateway**：GUI 之外留一个 loopback 接口，自动化/别的工具能接（我们已有 `/api/*`）。
4. **深链接**：`app://toollist/xxx` 能把一份清单直接分享给别人打开。
5. **Developer ID + 公证 + 自建更新**：不依赖 App Store 也能让用户放心双击。
6. **系统 WebKit，不打包 Chromium**：包体小、启动快，代价是兼容面跟着 Safari 走。

### 不该抄的

- `LSUIElement=true`（纯菜单栏、无主窗口）：我们的产品有大量列表/详情，需要主窗口；菜单栏只做「快捷入口」。
- 87 MB：那是它内置了大量能力（MCP、skills、模型网关）；我们目标应显著更小。

---

## 三、方案对比

| 方案 | 迁移成本 | 包体 | 原生度 | 跨平台 | 长期维护 | 判断 |
|---|---|---|---|---|---|---|
| **A. Wails v2（Go + WebKit）** | **低**（Go 核心与 web 外壳零改写） | ~20–30 MB | 中高：原生窗口/菜单/托盘/拖拽/对话框/深链接；通知需少量原生桥 | macOS / Windows(WebView2) / Linux | 单仓库单语言（Go + 前端），CI 简单 | **推荐** |
| B. Electron 壳 | 中（要打包 Go 子进程 + IPC） | 120–180 MB | 中：窗口/菜单/通知齐，但多一个运行时 | 三平台 | 双运行时、双升级通道 | 不推荐（为一个 8 MB 的工具背 150 MB 运行时） |
| C. Tauri 2 | 高（Rust 重写后端，或 Go sidecar） | ~10 MB + sidecar | 高（Rust + 系统 WebView，原生能力最多） | 三平台 | 两套语言 + 进程间协议 | 不推荐（现在） |
| D. SwiftUI 全原生 | **很高**（UI 全部重写，且要维护两套 UI 或放弃 web） | ~5–10 MB | 最高 | 仅 macOS | Swift 团队才划算 | 阶段性可做（见阶段 B） |
| E. 保持浏览器 GUI（现状） | 0 | ~8 MB | 低：无 Dock/菜单/拖拽/通知 | 三平台 | 最省 | 作为回退与调试态保留 |

### 为什么 Wails 对我们特别合适

1. 我们的 Go 代码已经分层（`cmd/sis` + `internal/*`），Wails 只是加一个 `main` 分支：无参数 → 起 GUI，有子命令 → 走 Cobra。**magpie 就是这么做的**。
2. 我们的前端是 `go:embed` 的静态资源，Wails 的 `AssetServer` 可以直接接（还能顺手把 `sis gui --browser` 保留给调试）。
3. brew/winget 是长任务 + 流式输出：Wails 的 Go 后端跑子进程、用 Events 推给前端，比 Electron 的 IPC 更直接。
4. 打包就是 `wails build` → 一个 `.app`，签名、公证、dmg、cask 与 magpie 同一条路。

---

## 四、目标架构

```
cmd/sis/main.go
  ├─ 无子命令 / 有 --gui   → wails.Run(app.Options)      ← 双击 .app 走这里
  └─ 其它（install/list/audit/…）→ 现有 Cobra            ← 终端里走这里

internal/
  gui/            现有：HTTP handler + SSE + AssetsServer（保留）
  desktop/        新增（薄）：Wails App 结构体、窗口/菜单/托盘、绑定、原生桥
    app.go        Run()、窗口尺寸、标题栏样式、深链接处理
    menu.go       应用菜单（关于/设置/退出 + 视图切换）
    bridge.go     通知、打开 Finder、拖拽 .yaml、外部链接、打开文件
    updater.go    检查 GitHub releases/latest、下载 dmg、校验、重启
  …（engine / backend / toollist / audit / manifest 全部不动）
```

**关键决策：GUI 与 CLI 共用同一套 `internal/*`，Wails 只做「窗口与系统集成」这一薄层**，避免出现两套业务逻辑。

**前端**：现有 `index.html + ui/*` 直接复用；把 `fetch('/api/...')` 换成可切换的 transport（`wails://` 绑定 or HTTP），
这样同一份前端既能跑在 Wails 里，也能跑在 `sis gui --browser` 里。

---

## 五、WKWebView 兼容性（必须先解决，否则原生里会掉样式）

WKWebView 跟随系统 Safari 版本，**不是** Chrome：

| 我们用的 | 最低 Safari | 对应 macOS | 现状 |
|---|---|---|---|
| `color-mix()` ×3（描边/遮罩色） | 16.2 | **13.2** | ⚠️ 若支持 macOS 12 必须换成预计算 `rgba()` token |
| `dvh` | 15.4 | 12.3 | ⚠️ 加 `100vh` 回退 |
| `inset` | 14.1 | 11 | ✅ |
| `backdrop-filter` | — | — | ✅ 已全部移除 |
| `prefers-reduced-transparency` | 18 | 15 | ✅ 仅增强，可降级 |

**结论**：最低系统建议 **macOS 13.0**（覆盖 Safari 16.4+，`color-mix` 与 `dvh` 都可用），
若要照顾 macOS 12（和 magpie 一致），就得把那 3 处 `color-mix` 与 `dvh` 改成兼容写法——工作量约 1 小时。

---

## 六、分发、签名与更新（照 magpie 的路）

1. **签名**：`codesign` with `Developer ID Application` + Hardened Runtime（`--options runtime`）。
2. **公证**：`notarytool submit --wait` + `stapler staple`。`spctl -a -vv` 必须 `accepted`。
3. **产物**：`SwiftInstall-<ver>-arm64.dmg`（+ 可选 universal）。
4. **安装渠道**：官网直下 + `brew install --cask swiftinstall`（自建 tap）。
5. **更新**：启动查 `api.github.com/repos/<owner>/<repo>/releases/latest` → 比对版本 → 下载 dmg → 校验 SHA256 → 替换并重启。顺带补上 issue #29 要的 `SHA256SUMS`。
6. **App Store：不做**。MAS 沙箱不允许调用 `brew` 安装任意软件，这是产品能力的根，不是配置问题。

---

## 七、风险与缓解

| 风险 | 影响 | 缓解 |
|---|---|---|
| WebKit 与 Chrome 渲染差异 | 样式/布局细微偏差 | 最低 macOS 13 + 在真机 WKWebView 里逐页截图回归（已有流程） |
| 公证后仍要跑 `brew` 子进程 | 可能被 Gatekeeper 质疑 | 不启用沙箱；Hardened Runtime 允许子进程；实测验证 |
| Wails v2 生态成熟度 | 某些原生能力要自己写桥 | 通知/托盘/拖拽都有社区方案；阶段 B 才需要 |
| Wails v3 尚在 alpha | 未来迁移成本 | 现在 v2（magpie 同款，已验证）；v3 稳定再评估 |
| 双身份二进制的参数歧义 | `sis` 无参数行为变化 | 保留 `sis --help` 明确、`sis gui` 仍可用；`--browser` 保留浏览器模式 |
| 签名证书成本 | 每年 $99 | 若你没有账号：先做未签名本地版（只能自用），发布前再决定 |

---

## 八、里程碑（只列路线，未开工）

| 阶段 | 内容 | 预估 |
|---|---|---|
| M0 | 本文决策定稿（你拍板） | — |
| M1 | Wails 外壳跑通：`wails build` 出 `.app`，现有 shell 正常渲染，CLI 不受影响 | 1–2 天 |
| M2 | 原生集成：菜单、拖拽 `.yaml` 到窗口、`sis://` 深链接、通知、打开 Finder | 2–3 天 |
| M3 | 签名 + 公证 + dmg + cask + 自更新 + SHA256SUMS | 2–3 天 |
| M4 | Windows 验证（WebView2）+ 平台差异修正 | 2 天 |
| M5 | 按 `UI-REFERENCES.md` 收口视觉/键盘/动效（顺带修现有三处偏差） | 2–3 天 |

> 现有外壳按研究文档还需要三处校正（**与原生化独立**，可并行）：
> ① 视图切换 300ms → **180ms**，且横向滑动改为**交叉淡入 + 4px 纵向**；
> ② 详情抽屉 → **右侧并置列 340px**（不遮挡列表）；
> ③ 空态判定顺序改为 **执行中 → 加载中 → 查询空 → 无匹配 → 真空态**。

---

## 九、待你决策（带我的建议）

| # | 决策 | 选项 | 我的建议 |
|---|---|---|---|
| D1 | **原生度** | A 外壳级（Wails 包现有 UI）／B 混合分阶段（先 A，再原生增强）／C SwiftUI 全重写 | **B** |
| D2 | **平台范围** | 仅 macOS／macOS + Windows | **macOS 优先，Windows 跟随**（Wails 一套代码两端出） |
| D3 | **最低系统** | 12 / 13 / 14 | **13**（免改 `color-mix`，覆盖 Safari 16.4+） |
| D4 | **前端技术** | 继续零依赖 vanilla／引入 Vite + TS + 组件化 | **先 vanilla**（已成型、无构建链）；组件化留到 M5 后评估 |
| D5 | **签名分发** | Developer ID + 公证 + dmg/cask／先未签名本地版 | 取决于你**是否已有 $99 开发者账号** |
| D6 | **更新机制** | GitHub releases + 自建检查（同 magpie）／Sparkle | **自建**（少一个依赖，且能顺带做 SHA256 校验） |
| D7 | **浏览器 GUI** | 保留 `sis gui --browser`／只留原生 | **保留**（调试、远程、无 GUI 环境都用得上） |
| D8 | **菜单栏常驻** | 常驻（像 magpie）／仅 Dock 应用 | **仅 Dock**，菜单栏作为可选开关（M2 之后） |
| D9 | **应用名/标识** | `sis`／`SwiftInstall`／新名 | 应用名 **SwiftInstall**，可执行名仍 `sis`（CLI 肌肉记忆不变） |
| D10 | **App Store** | 上架／不上 | **不上**（沙箱会禁掉 brew，等于砍掉核心能力） |

---

## 十、需要你回答的（最影响架构的 5 个）

1. 原生度：A / **B** / C
2. 平台：只 macOS / **macOS+Windows**
3. 最低系统：12 / **13** / 14
4. 开发者账号：**有** / 没有（决定是否现在做公证与自更新）
5. 前端：**继续 vanilla** / 上 Vite+TS

其余（D6–D10）如果你不特别说，我按上表建议执行。
