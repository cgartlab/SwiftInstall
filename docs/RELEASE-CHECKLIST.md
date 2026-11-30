# 发布就绪清单（Release Readiness）

> 目的：在提交/发布前，用可核验的证据确认“这个本地版本可以发”。最后更新：2026-11-30（版本 0.4.1）。

## 一、当前状态

- 版本：`VERSION = 0.4.1`，与 `CHANGELOG.md` 的 `## [0.4.1] - 2026-11-30` 一致；`[Unreleased]` 为空。
- 本版本为 **Windows 修复 + 文案 + 发布基础设施** 的补丁版本；功能面与 v0.4.0 一致。
- 安装脚本：`install.sh` / `install.ps1` 仓库指向 `cgartlab/SwiftInstall`，支持 `SIS_VERSION` / `SIS_MIRROR`。

## 二、回归结果（本轮实测，Windows/amd64）

| 项目 | 结果 |
|---|---|
| `go build ./...` | ✅ 通过 |
| `go vet ./...` | ✅ 通过 |
| `go test -count=1 ./...` | ✅ 12 个包全部通过 |
| `sis doctor` | 包管理器 winget ✓ · 已装扫描 ✓ 识别到数百应用 |
| `sis toollist show <不存在>` | 报错为「未找到内置软件清单」（文案已修正） |
| `sis search --help` | 「在当前后端的软件仓库中搜索软件包」 |

> 说明：完整的 CLI/GUI 交互矩阵属 v0.4.0 基线（见历史记录）；本次为补丁级改动（Windows 扫描 / `.bat` / 文案 / CI），已由上述自动门禁 + 定向冒烟覆盖。

## 三、发布步骤

1. **合并发布 PR**：`chore/release-v0.4.1`（bump VERSION + CHANGELOG）。
2. **打 tag 触发发布**（合并后，二选一）：
   - 自动：`git tag v0.4.1 && git push origin v0.4.1`
   - 手动重跑/补发：GitHub Actions → Release → Run workflow，输入 `v0.4.1`（tag 必须已存在）。
   `release.yml` 矩阵构建 darwin/arm64·amd64、windows/amd64、linux/amd64，逐个校验 `sis version` 含 tag，并生成 `SHA256SUMS` 随产物一起上传。
3. **发布后验证**：
   - Release 页应含 4 个平台产物 + `SHA256SUMS`。
   - 下载后校验：`sha256sum -c SHA256SUMS`（Windows 可用 `certutil -hashfile <file> SHA256` 比对）。
   - 各平台产物运行 `sis version` 应为 `sis v0.4.1`。

## 四、已知边界（发布说明应提及）

- **LLM 功能可选**：`sis explain` / GUI 的 AI 查询需 `sis llm set` 配置；未配置时有友好提示，不影响其它功能。
- **`sis search` 仅 macOS/Homebrew**：Windows 的 winget 后端暂不支持仓库搜索，会明确提示。
- **交互层自动化**：TUI/GUI 以真机冒烟为主，核心逻辑与 handler 有单测。
