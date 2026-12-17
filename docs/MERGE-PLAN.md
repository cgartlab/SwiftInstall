# 合并方案 — `feat/icon-gear-liquid-glass` × `feat/p1-content`

**写这份的原因**：两条分支从 v0.4.0（`68fde87`）分开后各自演进了很久，现在是同一产品的两个形态。不合并，产品就没有单一版本；合并怎么走需要产品决策，但**决策依据应该先摆出来**。本文只给事实和推荐，不代替拍板。

## 一句话结论

**以本分支为基底**，把 p1 的**清单内容**和**前端**搬过来，**放弃 p1 的桌面外壳代码**（它是 Wails v2，本分支是 v3，不兼容），更新器取两边的并集。

预计工作量：清单内容与前端是"搬"，更新器是"合"，桌面外壳是"重写 macOS 打包"——后者本分支其实已经有等价能力（`sis shortcut` 生成 `~/Applications/SwiftInstall.app`）。

## 分支规模

| | 本分支 | `feat/p1-content` |
|---|---|---|
| 提交数（自合并基） | 259 | 116 |
| 改动文件 | 341 | 227 |
| 自动合并 | 303 / 341（89%） | — |
| 冲突条目 | **38** | |

## 决定性差异（这几条决定了方案，不是偏好问题）

| 项 | 本分支 | p1 | 能否共存 |
|---|---|---|---|
| 桌面框架 | **Wails v3** `v3.0.0-beta.24` | **Wails v2** `v2.17.1` | ✗ 不兼容的 API，必须二选一 |
| Go 版本 | 1.25.0 | 1.26.0 | 需取 1.26 |
| 桌面外壳规模 | 19 文件（托盘、单实例、通知、WebView2 回退、控制台抑制） | 3 文件（macOS 专用壳） | 取本分支 |
| 前端结构 | 18 个扁平多页文件 | **单页 + `ui/`（`shell.js` 1512 行、`i18n.js` 627 行、`components.css` 904 行）+ 30 个 SVG 图标** | 取 p1 |
| 内置清单 | 6 份 | **13 份**（多 av / photography / privacy-pro / productivity / remote / students / writing） | 取 p1 |
| 更新器 | 跨平台资产选择 + SHA256 + 可执行文件魔数 | **DMG 资产挑选**（`download.go` 400 行 vs 223） | 取并集 |
| VERSION | 0.5.0 | 0.5.0 | 合并后 bump 到 0.6.0 |

## 38 个冲突项怎么处理

### A. modify/delete（8 个）— 取 p1 的"删除"

`internal/gui/assets/{app.js, audit.html, cmdk.js, health.html, share.html, styles.css, swap.html, toollists.html}`

p1 把这些删了，因为换成了 `ui/` 单页。**但注意**：本分支在这 8 个文件上做了大量修复（无障碍名称、对比度、错误状态、键盘跳转、图标缓存），**这些修复要在新 SPA 上重做一遍**——这是这次合并最大的隐性成本。

重做清单（都有实测依据，见 `docs/audit/verification-2026-12-17.md`）：
- 53 个复选框的 `aria-label="选择 <软件名>"`
- 命令面板输入框 `aria-label="搜索命令"`；品牌链接 `aria-label`（文字被 CSS 隐藏）
- 预设输入框 `aria-label="预设名称"`
- 「跳到操作栏」跳转链接 + `nav.js` 让它排在第一个 Tab 位
- 暗色主题下子页面的 token（`--card` / `--green` / `--red-soft` / `--green-hi` 等）
- `--on-accent` 的暗色值（白字配浅绿按钮只有 2.21:1）
- `jsonOK()`：非 2xx 必须当失败，否则 5xx 会被渲染成"空结果"
- 图标 localStorage 缓存 + 旧版本 key 清理

### B. add/add（9 个）— 逐个判定

| 文件 | 本分支 | p1 | 取 |
|---|---|---|---|
| `internal/cli/exit.go` | 72 行（完整退出码体系） | 13 行 | **本分支** |
| `internal/update/{update,version}.go` | 240 / 160 行 | 146 / 141 行 | **本分支** |
| `internal/update/download.go` | 223 行（跨平台资产 + 校验） | 400 行（DMG 挑选） | **并集** |
| `internal/cli/update.go` | 181 行 | 173 行 | **本分支**，补 p1 的 DMG 分支 |
| `internal/desktop/desktop.go` | 21 行（无 tag 时的桩） | 72 行（Wails v2 macOS 壳） | **本分支**（v3） |
| `internal/backend/winget_test.go` | 含大小写与子串回归测试 | 另一套 | **本分支**，p1 的用例若有独立价值再挑 |
| `internal/update/download_test.go` | 对应本分支实现 | 对应 p1 实现 | **本分支** |
| `internal/cli/update_test.go` | 对应本分支实现 | 对应 p1 实现 | **本分支** |

### C. content（20 个）— 按改动量判定

| 文件 | 本分支改动 | p1 改动 | 取 |
|---|---|---|---|
| `internal/backend/winget.go` | **+712/-32** | +25/-16 | 本分支 |
| `internal/audit/audit.go` | **+290/-25** | +9/-3 | 本分支 |
| `internal/gui/gui.go` | **+649/-120** | +211/-38 | 本分支 |
| `internal/cli/gui.go` | +175/-40 | +32/-6 | 本分支 |
| `internal/cli/root.go` | +148/-7 | +2/-1 | 本分支 |
| `cmd/sis/main.go` | +73/-5 | +26/-1 | 本分支 |
| `internal/toollist/toollist.go` | +18/-3 | **+82/-9** | **p1**（`Kind` / `Maintenance` / `Privacy` / `Homepage` / `InstallIDFor`） |
| `internal/cli/toollist.go` | +59/-7 | **+122/-7** | **p1**（`toollist lint`、JSON 校验报告） |
| `go.mod` / `go.sum` | +11/+40 | **+29/+76** | 取 p1 的依赖集，再叠本分支新增 |
| `internal/gui/assets/index.html` | +248/-89 | +158/-178 | **p1**（新 SPA 入口） |
| `internal/gui/{audit,gui}_test.go` | 视实现 | 视实现 | 跟实现走 |
| `.github/workflows/release.yml` | Windows 桌面产物 | **`make dmg` + `dist/*.dmg`** | 并集 |
| `AGENTS.md` / `README.md` / `CHANGELOG.md` / `LESSONS.md` / `docs/RELEASE-CHECKLIST.md` | 大量更正 | 大量新增 | 并集，冲突段人工读 |
| `scripts/regression.sh` | 视实现 | 视实现 | 跟实现走 |
| `VERSION` | 0.5.0 | 0.5.0 | 合并后 → 0.6.0 |

## p1 里值得原样搬过来的（不在冲突列表里，会直接合入）

- **13 份内置清单**（多 7 份：av / photography / privacy-pro / productivity / remote / students / writing）
- **`docs/` 一批新文档**：`DECISIONS.md`、`DEVELOPMENT-PROCESS.md`、`I18N.md`、`JSON-CONTRACTS.md`、`ROADMAP.md`、`RUNBOOK.md`、`STATUS.md`、`RELEASE-NOTES-0.5.0.md`
- **JSON 契约测试 + 金标夹具**：`internal/cli/json_contract_test.go`、`json_golden_test.go`、`testdata/json/*.json`（7 份）——本分支没有这套
- **`internal/cli/toollist_lint.go`** 与 `tokens_exit_test.go`
- **`Makefile`**（含 `dmg`、`simulate-release`、`preflight` 目标）
- **两个 CI workflow**：`links.yml`、`tokens.yml`
- **30 个 SVG 图标**（`ui/` 目录下）

## 本分支里 p1 没有的（合并时不能丢）

- winget 的 ID 大小写容错（安装 / 卸载 / `IsInstalled` 三处）
- `backend.IsPermanent`：永久失败不重试
- macOS 实时进度（`OnLine` 接进 Homebrew 后端）、`brew outdated --json=v2`、`brew upgrade`
- 体检认 cask（`brew list --cask`）
- 图标渲染 + localStorage 缓存 + 旧版本清理
- 升级路径的 `WithoutCancel`、状态缓存失效、`duration` 字段
- 全部无障碍修复（名称 / 键盘跳转 / 对比度 / 错误状态）
- 测试隔离（`internal/cli` 的 `TestMain`，不再往用户日志里写）
- 发布矩阵 4 平台交叉编译验证、`assets.zip` 内容比对守卫

## 推荐执行顺序

1. **先做内容与前端**（风险低、收益直观）：搬 13 份清单 + 新 SPA + `ui/` + 图标 + JSON 契约测试 + `docs/`。此时后端仍是本分支，前端是 p1——需要确认新 SPA 消费的 JSON 字段与本分支后端一致（p1 的 `JSON-CONTRACTS.md` 正好用来对）。
2. **再补前端修复**（上文 A 节清单）到新 SPA 上——这是最大的一块工作量，也是唯一必须重做的部分。
3. **更新器取并集**：本分支的跨平台资产选择 + p1 的 DMG 挑选，`release.yml` 加 `make dmg`。
4. **桌面外壳保持本分支的 Wails v3**，不加 p1 的 macOS v2 壳；macOS 的"能点开的东西"仍由 `sis shortcut` 生成 `~/Applications/SwiftInstall.app`，如果要发布 .dmg，在第 3 步的 `make dmg` 里打包这个 app。
5. **最后统一文档与版本号**，bump 到 0.6.0。

## 需要拍板的三个问题

1. **是否接受第 2 步的工作量**？把本分支在前端的全部修复重做到新 SPA 上，是这次合并最贵的一项。另一个选择是保留本分支的扁平多页前端、放弃 p1 的 SPA——那样省掉第 2 步，但丢掉 i18n 和更现代的架构。
2. **桌面框架确认用 v3**？p1 的 v2 壳必须放弃；如果 macOS 需要原生窗口，是在 v3 上重写，还是继续用 `sis shortcut` 的 .app 方案（不需要 Wails 也能跑）？
3. **要不要先发 0.5.x 再合并**？本分支当前状态自洽、CI 全绿、真机验过 macOS 与 Windows。先发布一次能让用户拿到已修的问题，合并风险留在 0.6.0。

## 事实来源

- 合并基 `68fde87`（`chore(release): v0.4.0 — 版本与文档对齐 (#38)`）
- 冲突面用 `git merge-tree --write-tree --name-only HEAD p1-content-backup` 得出
- 各文件改动量用 `git diff --numstat 68fde87 <ref> -- <file>`
- 版本与依赖用 `git show <ref>:go.mod`
- p1 分支已推送到 `origin/feat/p1-content`（`07bf8de`），本地另有 `p1-content-backup` 便于比对
