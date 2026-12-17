# 发布就绪清单（Release Readiness）

> 目的：在提交/发布前，用可核验的证据确认"这个本地版本可以发"。最后更新：**2026-12-17**（版本 **0.5.1**）。

## 一、当前状态

- 版本：`VERSION = 0.5.1`，与 `CHANGELOG.md` 的 `## [0.5.1] - 2026-12-17` 一致。
- **0.5.1 记了 22 项修复**：图标渲染与缓存、macOS 实时进度与更新功能、体检认 cask、winget 大小写与版本解析、永久失败不重试、界面文案按平台、清单写入失败提示、无障碍（8 页 123 项 → 0）、键盘跳转链接、暗色对比度（100 处 → 0）、服务端 5xx 不再渲染成空结果、TUI 非终端不再挂住、终端表格 CJK 对齐、退出码契约、JSON 契约、日志一行一条、residue 保护名单、清单 ID 注入、请求体上限与服务器超时、更新下载地址校验等。
- 安装脚本：`install.sh` / `install.ps1` 指向 `cgartlab/SwiftInstall`，支持 `SIS_VERSION` / `SIS_MIRROR`。

## 二、回归结果（本轮实测，Windows/amd64 · Go 本地工具链 · 2026-12-17）

| 项目 | 结果 |
|---|---|
| `go build ./...` | ✅ 通过 |
| `go vet ./...` | ✅ 通过 |
| `gofmt -l .`（CI 用的原版命令） | ✅ 干净 |
| `go test -count=1 ./...` | ✅ 全部通过 |
| `go test -tags packedassets ./internal/gui/` | ✅ 通过（zip 资产形态的 MIME 与目录合成） |
| `go build -tags gui,packedassets` | ✅ 桌面版 **15.42 MB**（CLI 版 10.13 MB，均 `-trimpath -ldflags "-s -w"`） |
| **24 个子命令** `--help` | ✅ 全部退出码 0，均有 `Usage:` |
| `sis version` | 本地构建 `sis dev`；注入后 `sis 0.5.1`（不再谎报旧版本号） |
| `sis status`（53 包） | ✅ **1.67s**，34 已装 / 19 未装（改前 199.6s） |
| `sis install --dry-run` | ✅ 1.72s，计划「将安装 19 / 跳过·已装 34 / 共 53」，与 uninstall 预览互为镜像 |
| `sis uninstall --dry-run` | ✅ 1.62s，「将卸载 34 / 跳过·未装 19 / 共 53」 |
| 非交互 `sis uninstall`（无 `--yes`） | ✅ 退出码 **2** + 「非交互环境下卸载需要 --yes」。以前写着「本轮没有实跑」——真跑意味着机器上真有 34 个可卸的软件，守卫万一失效就真删了。现在用**假后端 + 空 stdin** 覆盖：`TestUninstallRefusesWithoutTerminalAndTouchesNothing` 断言退出码是 `ExitUsage`，**且 `Uninstall` 一次都没被调用** |
| `sis residue` | ✅ 查出 `Voidtools.Everything` 残留 53.4 MB + 20.3 KB 配置目录，**并给出匹配依据**「目录名与包 ID 末段一致（Voidtools.Everything → Everything）」 |
| `sis logs` / `--path` / `--bundle` | ✅ 日志可读（31 行）、路径正确、反馈包含日志 + 环境信息 |
| `sis doctor` | ✅ 六项全 ✓（包管理器 / 已装扫描 490 条 / 清单新鲜度 / LLM / 运行日志） |
| **22 个 GUI 端点**（8 个页面 + 6 个静态资源 + 8 个 API） | ✅ 全部 200 |
| 真实浏览器控制台 | ✅ 48 张图片全部加载，无控制台错误、无异常、无 CSP 拦截 |
| 真实浏览器交互 | ✅ `node test/browser/ui-check.mjs` 全过（焦点落点、Tab 陷阱、Esc 归还、未选中不弹层、全选弹层标题来自真实计划） |
| 无障碍 | ✅ 8 个页面 0 个无名可交互元素、0 缺 alt、0 未关联 label、0 缺 lang |
| 对比度 | ✅ 14 个「页面 × 主题」组合 0 处不达 WCAG AA（亮色 + 暗色） |
| 200% 缩放 | ✅ 7 页 × 100/150/200% 三档，0 横向溢出、0 裁切文字 |
| 加载性能 | ✅ `/` 70 请求 212 KB，FCP 36ms |
| 测试不碰用户目录 | ✅ 快照 890 个用户文件后跑全量测试，0 改动 |
| 发布矩阵交叉编译 | ✅ linux/amd64 9.55 MB、windows/amd64 10.11 MB、darwin/arm64 9.19 MB、darwin/amd64 9.77 MB，`sis version` 报 tag 正确 |
| macOS 真机 | ✅ 实时进度（0.62s/0.98s/3.46s 三条 `==>`）、更新列表 49 条与 `brew outdated --json=v2` 一致、体检认 cask |

> 详细证据见 `docs/audit/verification-2026-12-17.md`（运行时与体验验证）。


### 发布产物实测（2026-12-17，两个二进制分别验证）


### 发布结果（v0.5.1，2026-12-17）

**已发布。** https://github.com/cgartlab/SwiftInstall/releases/tag/v0.5.1

| 产物 | 大小 |
|---|---|
| `sis-windows-amd64.exe` | 10.1 MB |
| `sis-desktop-windows-amd64.exe` | 15.4 MB |
| `sis-darwin-arm64` | 9.2 MB |
| `sis-darwin-amd64` | 9.8 MB |
| `sis-linux-amd64` | 9.6 MB |
| `SwiftInstall.ico` | 61 KB |
| `SHA256SUMS` | 515 B |

发布后验证（下载已发布的二进制）：`sis version` → `sis v0.5.1 (1fb7382, 2026-12-17T15:54:56Z)`；
`Get-FileHash` 的 SHA256 与 `SHA256SUMS` 里那一行逐字符一致。

**第一次发布失败过，原因值得记：**`darwin/arm64` 那条 job 用 `macos-latest`，
排队 15 分钟没拿到 runner 就被 GitHub 取消（0 个步骤执行），「Create GitHub Release」
随之跳过，整个发布失败。同一次运行里 `macos-15-intel` 30 秒就起来了——所以不是没有
macOS runner，是 `macos-latest` 这个标签的池子在积压。改成钉死 `macos-15` 之后
重跑一次就过了。

还有一条被这次失败暴露出来：**发布失败时 tag 已经推上去了，但 Release 页不存在**。
重跑用 `gh workflow run release.yml --ref <分支> -f tag=v0.5.1`（`workflow_dispatch`
会从分支取 workflow、从 tag 取代码），不需要删 tag 重推。

发布包里有两个 Windows 产物，用途不同，**分别真起过二进制验证**：

| 产物 | 构建参数 | 体积 | 验证内容 |
|---|---|---|---|
| CLI（`sis-windows-amd64.exe`） | `-tags packedassets` | **9.91 MB** | 15 个路径 Content-Type 全对（`styles.css` = `text/css`、`app.js` = `text/javascript`）；8 个页面 200；`/api/state`、`/api/health`、`/api/toollists` 200；console-check 54 张图无错误；无障碍 0 项；对比度 0 处不达 AA |
| 桌面（`sis-desktop-windows-amd64.exe`） | `-tags "gui,packedassets"` | **15.42 MB** | 同样 15 个路径 Content-Type 全对；console-check 50 张图无错误；ui-check 焦点落点 / Tab 陷阱 / Shift+Tab / Esc 归还 / 危险弹层默认焦点全过；无障碍 0 项 |

两个都走 `-trimpath -ldflags "-s -w"`，与 `release.yml` 一致。

**这条以前只有单元测试（`go test -tags packedassets`），没真起过二进制**——而 `packedassets` 的历史 bug 恰恰是「测试全绿、样式没生效」（zip 里 `Stat().Name()` 为空，`http.FileServer` 挑不到扩展名，把 CSS 当 `text/plain` 发出去）。

## 三、发布步骤

1. **版本号已定为 `v0.5.1`**（2026-12-17 拍板：这一批都是修复、没有新功能，当前分支状态自洽、CI 全绿、真机验过 macOS 与 Windows）。合并 p1-content 的工作留给下一个大版本。
2. **合并发布 PR**（bump VERSION + CHANGELOG 把 `[Unreleased]` 改成正式版本段 + 文档同步）。
3. **打 tag 触发发布**（合并后，二选一）：
   - 自动：`git tag v0.5.1 && git push origin v0.5.1`
   - 手动重跑/补发：GitHub Actions → Release → Run workflow，输入 `v0.5.1`（tag 必须已存在）。
   `release.yml` 矩阵构建 darwin/arm64·amd64、windows/amd64、linux/amd64，逐个校验 `sis version` 含 tag，并生成 `SHA256SUMS` 随产物一起上传。
4. **发布后验证**：
   - Release 页应含 4 个平台产物 + `SHA256SUMS`。
   - 下载后校验：`sha256sum -c SHA256SUMS`（Windows 可用 `certutil -hashfile <file> SHA256` 比对）。
   - 各平台产物运行 `sis version` 应为 `sis <tag>`。

## 四、已知边界（发布说明应提及）

- **桌面窗口需要系统内核**：Windows 需 WebView2（Win11 与多数 Win10 已内置）；缺失时 `sis app` 会弹框并给出微软官方下载页，不会静默失败。Linux 需 WebKitGTK。
- **桌面产物只随 Windows 发布**：macOS/Linux 的桌面窗口尚未产出（`sis web` 可用；macOS 上 `sis shortcut` 会在本地生成 `~/Applications/SwiftInstall.app`）。
- **LLM 功能可选**：`sis explain` / GUI 的 AI 查询需 `sis llm set` 配置；未配置时有友好提示，不影响其它功能。
- **`sis search` 两个平台都支持**：macOS 走 Homebrew 全仓库（formula + cask），Windows 走 winget 源。实测 `sis search ripgrep --format json` 在 Windows 上返回 7 条命中。
- **残留检查默认只报告**：`sis residue` 按目录名匹配，默认不删任何文件；同名目录可能属于别的软件。加 `--purge` 才会删，且需要人工输入「删除残留」确认，界面上会明确写「会被真的删除，不可撤销」。
- **交互层自动化**：TUI 渲染与 GUI 交互以结构性测试覆盖；GUI 另有一个需要本机浏览器的 CDP 检查（`test/browser/`），**不进 CI**（CI 没有浏览器），发布前手动跑一次。最近一次（2026-12-17）对两个发布产物都跑过：CLI 版 console-check 54 张图无错误 + ui-check 焦点/Tab/Esc 全过 + 无障碍 0 项 + 对比度 0 处不达 AA；桌面版 console-check 50 张图无错误 + ui-check 全过 + 无障碍 0 项。
- **分支未合并**：`feat/p1-content` 与本分支是同一产品的两个形态，合并方案见 `docs/MERGE-PLAN.md`。**发布 0.5.1 不需要等合并**——本分支自洽，合并风险留给下一个大版本。
