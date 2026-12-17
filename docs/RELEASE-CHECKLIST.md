# 发布就绪清单（Release Readiness）

> 目的：在提交/发布前，用可核验的证据确认"这个本地版本可以发"。最后更新：2026-12-01（版本 0.5.0）。

## 一、当前状态

- 版本：`VERSION = 0.5.0`，与 `CHANGELOG.md` 的 `## [0.5.0] - 2026-12-01` 一致；`[Unreleased]` 为空。
- 本版本为**体验版本**：桌面窗口、安装/卸载体验（计划→确认→执行→汇总→复核）、运行日志、残留检查；同时修掉若干"看起来正常、其实不对"的问题（已装匹配大小写、清单字段静默失效、本地构建谎报版本）。
- 安装脚本：`install.sh` / `install.ps1` 指向 `cgartlab/SwiftInstall`，支持 `SIS_VERSION` / `SIS_MIRROR`。

## 二、回归结果（本轮实测，Windows/amd64 · Go 本地工具链）

| 项目 | 结果 |
|---|---|
| `go build ./...` | ✅ 通过 |
| `go vet ./...` | ✅ 通过 |
| `go test -count=1 ./...` | ✅ 全部通过 |
| `go test -tags packedassets ./internal/gui/` | ✅ 通过（zip 资产形态的 MIME 与目录合成） |
| `go build -tags gui,packedassets` | ✅ 桌面版 **14.78 MB**（CLI 版 9.22 MB） |
| 20 个子命令 `--help` | ✅ 全部退出码 0，均有 Usage |
| `sis version` | 本地构建 `sis dev`；注入后 `sis 0.5.0`（不再谎报旧版本号） |
| `sis status`（53 包） | ✅ **1.54s**，35 已装 / 18 未装（改前 199.6s） |
| `sis install --dry-run` | ✅ 1.68s，计划「装 18 / 跳过 35」与 status 一致 |
| `sis uninstall --dry-run` | ✅ 如实显示「将卸载 35 / 跳过·未装 18」 |
| 非交互 `sis uninstall`（无 `--yes`） | ✅ 退出码 **1** 并给出说明 |
| `sis residue` | ✅ 查出 `Voidtools.Everything` 卸载后残留 53.4 MB + 配置目录 |
| `sis logs` / `--path` / `--bundle` | ✅ 日志可读、反馈包含日志 + 环境信息 + 说明 |
| `sis doctor` | ✅ 包管理器 / 已装扫描 / 清单新鲜度 / LLM / **运行日志** |
| GUI 端点（`/`、`/styles.css`、`/app.js`、`/audit`、`/toollists`、`/api/state`、`/api/plan`、`/api/health`） | ✅ 全部 200 |
| 确认弹层视觉 | ✅ 渲染验证：标题/副标题/说明/列表/按钮对齐，暗色主题正常 |
| 真实浏览器交互 | ✅ `node test/browser/ui-check.mjs` 10 项全过（焦点落点、Tab 陷阱、Esc 归还、未选中不弹层、全选弹层标题来自真实计划） |

## 三、发布步骤

1. **合并发布 PR**（bump VERSION + CHANGELOG + 文档同步）。
2. **打 tag 触发发布**（合并后，二选一）：
   - 自动：`git tag v0.5.0 && git push origin v0.5.0`
   - 手动重跑/补发：GitHub Actions → Release → Run workflow，输入 `v0.5.0`（tag 必须已存在）。
   `release.yml` 矩阵构建 darwin/arm64·amd64、windows/amd64、linux/amd64，逐个校验 `sis version` 含 tag，并生成 `SHA256SUMS` 随产物一起上传。
3. **发布后验证**：
   - Release 页应含 4 个平台产物 + `SHA256SUMS`。
   - 下载后校验：`sha256sum -c SHA256SUMS`（Windows 可用 `certutil -hashfile <file> SHA256` 比对）。
   - 各平台产物运行 `sis version` 应为 `sis 0.5.0`。

## 四、已知边界（发布说明应提及）

- **桌面窗口需要系统内核**：Windows 需 WebView2（Win11 与多数 Win10 已内置）；缺失时 `sis app` 会报错并提示 `sis web`，不会静默失败。Linux 需 WebKitGTK。
- **桌面产物只随 Windows 发布**：macOS/Linux 的桌面窗口尚未产出（`sis web` 可用）。
- **LLM 功能可选**：`sis explain` / GUI 的 AI 查询需 `sis llm set` 配置；未配置时有友好提示，不影响其它功能。
- **`sis search` 两个平台都支持**：macOS 走 Homebrew 全仓库（formula + cask），Windows 走 winget 源。实测 `sis search ripgrep --format json` 在 Windows 上返回 7 条命中。（这段以前写着「Windows 的 winget 后端不支持仓库搜索」，已过时。）
- **残留检查只报告**：`sis residue` 按目录名匹配，不删除任何文件；同名目录可能属于别的软件。
- **交互层自动化**：TUI 渲染与 GUI 交互以结构性测试 + 真机冒烟覆盖；GUI 另有一个需要本机浏览器的 CDP 检查（`test/browser/`），发布前手动跑一次，不进 CI。
