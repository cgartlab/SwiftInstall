# AGENTS.md — SwiftInstall

> **会话约定**：开始任何工作前，先读根目录 `LESSONS.md`（本仓库从真实失误沉淀的「教训→规则」清单）并遵循其中所有规则；遇到新失误按其 §维护 追加。依据：Anthropic Claude Code memory/best practices + 社区 lessons.md 惯例。

**分层**: 产品 (Products) — 个人产品线

Cross-platform batch software installer. 作者开发的五款个人产品之一。**macOS + Homebrew 现在是一等公民**（formula + cask），Windows 用 `winget`；后端按操作系统自动选择。**Legacy scripts** 用 `winget` (Windows `.bat`) 与 `brew` (macOS `.sh`)，**Go CLI** `sis` 正在增量取代它们。

## Legacy scripts (still present, being replaced)

| Platform | Script | Manifest |
|----------|--------|----------|
| Windows | `Windows/software_install.bat` | `Windows/software_list.txt` |
| macOS | `macOS/install_packages.sh` | `macOS/packages.txt` |

Both scripts accept either a YAML manifest (`- id: xxx` lines) or a plain TXT list. The `.bat` files for proxy and USTC mirror switching were deleted when the corresponding `sis` commands were dropped; the standard `.bat` still offers the USTC source switch interactively.

## New Go CLI (`sis`)

### Build

```powershell
go build -o sis.exe ./cmd/sis/        # CLI 版：无桌面依赖，任何平台交叉编译
go vet ./...

# 桌面版（Windows 免 cgo，用系统 WebView2）：
go run ./build/assetpack internal/gui/assets.zip
go build -tags "gui,packedassets" -trimpath -ldflags "-s -w" -o sis-desktop.exe ./cmd/sis/
```

### CI/CD

- **GitHub Actions**: `.github/workflows/` — `release.yml` (发布), `ci.yml` (push/PR 触发), `argus-review.yml` (PR 评审)
- **Push 触发的 CI**（`ci.yml`）：`ubuntu-latest` 跑 `go build ./...` + `go vet ./...` + `go test ./...` + version/help 冒烟；`windows-latest` 仅验证 winget 路径仍可编译。不再 Windows-only。
- **发布触发**（`release.yml`）：tag push `v*` 自动触发，或用 `workflow_dispatch` 手动指定一个已存在的 tag（用于发布失败后重跑/补发）→ 矩阵构建 darwin/arm64、darwin/amd64、windows/amd64、linux/amd64 → 每个二进制校验 `sis version` 输出含 tag → 生成 `SHA256SUMS` 校验和并随产物一起发布到同一个 GitHub Release（softprops/action-gh-release）。
- **GOPROXY 回退**：CI 与本地下载统一 `GOPROXY=https://goproxy.cn,direct`（proxy.golang.org 在本环境常超时）。
- **一键安装**：macOS `install.sh`（架构检测 + `SIS_VERSION` / `SIS_MIRROR`），Windows `install.ps1`。

### Entrypoint

`cmd/sis/main.go` — Cobra CLI, ldflags-injected version/commit/date.

### Architecture

```
cmd/sis/main.go   Cobra entrypoint; ldflags inject Version/Commit/Date
internal/
  cli/            Cobra commands (thin orchestration layer)
                  app | web | gui | tui | install | uninstall | list | status | version | search | preset | mirror
                  helpers.go — manifest auto-discovery + renderer selection
  engine/         Batch install/uninstall orchestration
                  dedupe, skip-existing, dry-run, retry loop, progress callback
  manifest/       Manifest schema, YAML/TXT parsing, validation
                  manifest.go | parser.go | validate.go
                  Package.kind = formula | cask (Homebrew; empty = auto-detect)
  backend/        Backend interface (Name/Detect/IsInstalled/Install/Uninstall)
                  + registry.go (ForCurrentOS + ExtraBackends: darwin→homebrew, npm, github)
                  + homebrew.go (formula+cask, bulk InstalledSet, Info) | npm.go | github.go | winget.go
  mirror/         China mirror config (brew/npm/pip/ghproxy) — apply/show/restore, idempotent
  gui/            GUI: one http.Handler (pages + JSON API + SSE) over go:embed assets
                  handler.go — NewHandler(); assets_embed.go (!packedassets) / assets_packed.go (packedassets zip)
  desktop/        Desktop window behind the `gui` build tag: Wails v3 over the SYSTEM webview
                  (WebView2 / WKWebView / WebKitGTK — no bundled browser). No tag → Available()==false
  tui/            Interactive terminal UI (bubbletea/lipgloss)
  preset/         Named manifest presets (save/list/load/delete) — the only persistence sis keeps
  ui/             Renderer interface + terminal | json | silent implementations
  log/            Diagnostic log: levels, size rotation, per-run id, redaction.
                  Best-effort writes — a logging failure never breaks a command
  residue/        Leftover-data scan for uninstalled apps. Reports only: deleting
                  another program's data on a name match is not ours to do
```

### Desktop shell

`docs/ARCHITECTURE-DESKTOP.md` describes the move from "open a browser tab" to
a real desktop window, following [`yetone/magpie`](https://github.com/yetone/magpie):
one Go binary, Wails v3 over the **system** webview (WebView2 / WKWebView /
WebKitGTK — no bundled browser), the same `http.Handler` serving the native
window and `sis web`, a `gui` build tag keeping the CLI free of GUI
dependencies, and the UI packed as a zip for release builds. Measured on
Windows（2026-12-17 重新测，`go build -trimpath -ldflags "-s -w"`；桌面版再加 `-tags "gui,packedassets"`）: CLI **10.11 MB**, desktop **15.41 MB**。常驻内存约 44 MB 是 0.5.0 时的观测值，本轮没重新测。

Shipped in 0.5.0, all verified present and wired: system tray (`tray.go`,
`setupTray` in `run_gui.go`), single instance (`single_windows.go` +
`claimSingleInstance`), `sis://` import on Windows (`protocol_windows.go`), a
WebView2-missing fallback (`run_gui.go` 在开窗前先查 `webView2Installed()`，
缺了就弹框给出微软官方下载页), and `sis update` (`internal/update` +
`newUpdateCmd`). `go build -tags gui ./...` is part of CI.

Still open: macOS/Linux desktop artifacts — `release.yml` 只编
`sis-desktop-windows-amd64.exe`，macOS/Linux 拿到的是 CLI 版（macOS 上
`sis shortcut` 会在本地生成 `~/Applications/SwiftInstall.app`，但发布包里没有
.dmg）；`sis://` 在 macOS 上未实现（`protocol_other.go` 明说仅 Windows）；
代码签名。

Earlier waves also shipped `internal/config`, `internal/proxy` and the
`config`/`mirror` subcommands. They were deleted as dead weight — `sis` is
flag-driven, with no config file governing CLI behaviour.
Four pieces of persistence exist because the user explicitly asked for them:
`internal/preset` (named manifest files), `internal/mirror` (China mirror
config: one managed env file + shell-rc marker block, `sis mirror restore`
removes it), `internal/log` (re-added in 0.5.0 for diagnostics; it writes
one rotated file under the OS log directory and nothing else), and the GUI's
`%APPDATA%\sis\gui.json` (theme, shortcuts, install-behaviour defaults — the
window's preferences must survive a restart, and `sis web` changes port on
every run so localStorage is per-origin and useless here; only
`internal/gui/settings.go` reads or writes it, and it never affects CLI
behaviour). Do not
reintroduce config files, proxy state or other hidden persistence without a
concrete need.

### Development status

| Wave | Feature | Status |
|------|---------|--------|
| 1 | Foundation (CLI skeleton, types) | Done |
| 2 | Engine + winget backend | Done |
| 3 | ~~Mirror, proxy, preflight~~ | Removed (flag-driven instead) |
| 4 | CLI commands wiring (install, list, uninstall, status) | Done |
| 5 | Polish (progress, colors, UI renderers, CI) | Done |
| 6 | Homebrew backend for macOS (formula + cask) + 后端自动选择 | Done |
| 7 | 交互式 TUI（`sis tui`）+ macOS 发布产物 / `install.sh`（v0.2.3） | Done |
| 8 | 桌面窗口（`sis app`，系统 webview）+ 安装/卸载体验（计划、确认、四类汇总、流式进度、复核）+ 运行日志 + 残留检查（v0.5.0） | Done |

### Config precedence

There is no config file. Flags beat manifest settings, which beat built-in
defaults (`install.go` resolves this with `cmd.Flags().Changed`).

## Gotchas

- **`bin/` was deleted** — it held precompiled Windows binaries from an earlier attempt, with no source in this repo. `.gitignore` covers `*.exe` now.
- **The desktop window is behind the `gui` build tag** — `internal/desktop` imports Wails v3 only under `//go:build gui`, so a plain `go build ./...` stays free of GUI dependencies and cross-compiles anywhere; `sis app` then reports that this build has no window and points at `sis web`. CI compiles `-tags gui` on windows-latest so the path cannot rot.
- **Packed assets are different code, and it bit us once** — `-tags packedassets` serves files from a zip instead of `go:embed`. The zip's `Stat().Name()` was empty, so `http.FileServer` had no extension to pick a Content-Type from and served `styles.css` as `text/plain`; browsers then apply no styles, and every test still passed. `assets_packed_test.go` now asserts the types.
- **Build tags in use**: `gui` (desktop window), `packedassets` (UI as one zip, release builds). `go run ./build/assetpack internal/gui/assets.zip` writes the zip first; it is not kept in git.
- **Manifest format is decided by content, not extension** — `Windows/software_list.txt` and `macOS/packages.txt` contain YAML. `manifest.ParseManifest` sniffs for a `packages:`/`settings:` key. Do not "fix" these files by renaming without also updating the legacy scripts' expectations.
- **The legacy scripts must stay format-agnostic** — they extract `- id:` lines but still accept plain TXT lists. Either consumer breaking is a bug.
- **Docs are Chinese** — scripts and README in Simplified Chinese. USTC mirror switching lives only in `Windows/software_install.bat`.
- **Preflight/admin detection does not exist** — the only environment check is `backend.Detect()` choosing the package manager (`winget` / `brew`). DESIGN_ISSUES.md and TEST_REPORT.md still claim otherwise; treat both as historical.
- **macOS is supported now** — README/CLI docs no longer say "macOS 开发中 / not implemented". Keep them in sync with the real CLI, including `sis tui` and the manifest `kind: formula|cask` field.
- **macOS manifest tokens** — `macOS/packages.txt` must use real lowercase Homebrew tokens; GUI apps need `kind: cask`.
- **Production landing page** — `index.html` (自定义 GitHub Pages 入口)，已移除 Jekyll 主题改用纯 HTML
- **DESIGN_ISSUES.md** — 架构评审文档，位于根目录
- **Toollists are platform-tagged** — built-in catalogs in `internal/toollist/builtin/*.yaml` carry `platform: macos|windows`. All list/default entry points filter by `runtime.GOOS` (`toollist.AvailableNames` / `LoadBuiltinNamedFor` / `LoadBuiltinForPlatform`), so a Windows build never surfaces a macOS catalog, and a hand-written URL cannot bypass it. Imported catalogs without `platform` stay available everywhere.
- **Windows install IDs** — Windows catalogs use `winget:` (verified `winget search --exact` ids) instead of `brew:`; the GUI's "设为安装清单" resolves `brew || winget` via `Item.InstallID()`.
- **`/api/plan` and `/api/run` must build the same manifest and options** — the window shows the plan and then performs the run; if the two ever diverge, the dialog promises work the run does not do (or hides work it does).
- **The confirmation dialog is markup + CSS + JS that must agree** — a typo in any of the three fails silently in the browser (the button simply does nothing). `assets_wiring_test.go` asserts the six element ids, the handlers, the style classes and that the dialog starts hidden. Note `#cfBody` is a `<div>`, not a `<p>`: `askConfirm` appends a `<ul>`, and a list inside a paragraph is invalid nesting that browsers "fix" by moving it out of the box.
- **Reboot is not failure, and the codes need normalising** — winget reports `0x8A150109` / `0x8A15010B` and MSI reports `3010` / `1641` for "installed, restart to finish". Go can hand a 32-bit Windows status back as an unsigned int, so `backend.normalizeCode` folds it to signed before matching, or the negative constants in `rebootCodes` never match.
- **子进程一律走 `internal/execx`** — 桌面版是 GUI 子系统程序，没有控制台；直接 `exec.Command` 启动 cmd/winget 这类控制台程序时，Windows 会给子进程新建控制台窗口，用户看到黑框一闪。`execx.Command` 统一设置 `HideWindow` + `CREATE_NO_WINDOW`（实测：不加 1 个可见终端窗口，加上 0 个）。打开浏览器**不要**用 `cmd /c start`，改用 `ShellExecuteW`——根本不启动子进程。
- **界面不要渲染包管理器 ID** — 行内显示的是 `pkgmeta.Display()`（软件真实名字）与 `Purpose()`（一句话中文用途），ID 只出现在悬浮提示与详情里。`internal/pkgmeta/seed.go` 是人工校对的中文表，`aliases.go` 放不带发布者前缀的兜底键（发布者会变，软件名不会）。
- **`/api/info` 永远返回 200 + 有内容** — 以前只有 Homebrew 实现了 `InfoProvider`，Windows 上每行都是"无法获取详情"。现在 winget 也实现了（`winget show`），并且任何失败都会回退到内置中文资料，`live:false` 表明没拿到实时数据。
- **测试必须隔离配置目录** — Windows 上 `os.UserConfigDir()` 读 `%APPDATA%`，只设 `HOME` 无效。`internal/preset` 用 `withTempHome`、`internal/gui` 用 `isolateConfig`，两者都会断言隔离真的生效；漏了这一步，`go test` 会往用户真实配置里写预设和 `llm.json`。
- **预设名允许中间空格** — 内置清单标题本来就是中文短语（"Windows 新手上手软件清单"），校验禁止空格会让"把清单存为预设"直接失败。
- **装完必须有入口** — 没有可点的东西，对不熟悉命令行的人等于没装。`sis shortcut` 创建开始菜单 + 桌面快捷方式（指向带窗口的二进制，不是 CLI），`install.ps1` 装完自动调用。桌面用**当前用户的桌面**而不是公共桌面：写公共桌面要管理员权限，一个目录写失败不该让另一个也失败。
- **发布包必须同时带 `sis-desktop.exe` 与 `SwiftInstall.ico`** — release.yml 的 Windows leg 现在额外编 `-tags "gui,packedassets"` 的 GUI 子系统版本。只发 CLI 的话，装完 `sis shortcut` 会回"找不到带窗口的程序"。
- **单实例与前台激活** — 不做单实例，用户在开始菜单连点两次会静默多开窗口，新窗口被挡在旧窗口后面，看起来就是"点了没反应"。用命名互斥体识别已有实例，再依次尝试 `AttachThreadInput + SetForegroundWindow`、最小化-还原、`FlashWindowEx`（前台锁会拒绝跨进程抢焦点，最后这条一定生效）。
- **GUI 程序的错误必须弹框** — 桌面版是 GUI 子系统程序，stdout/stderr 没有去处；窗口启动失败时只写日志 = 用户看到"点了没反应"。`desktop.ReportFatal` 用 MessageBoxW 弹出来。
- **`scrollbar-width` / `scrollbar-color` 会让 `::-webkit-scrollbar` 整组失效** — 这两个标准属性一旦出现在 CSS 里，Chromium 就改用标准滚动条、忽略 `::-webkit-scrollbar-thumb`。我加过一行 `scrollbar-width: thin` 当回退，结果自绘滚动条与「滚动时才出现」全部没生效，类名加得对、样式一点不响应，很难查。回退要包在 `@supports not selector(::-webkit-scrollbar)` 里。
- **GUI 子进程不能用 `execx` 启动** — `execx` 为不弹控制台设了 `HideWindow` + `CREATE_NO_WINDOW`，而这个标志对 **GUI 子系统程序**的作用是让它的主窗口以 `SW_HIDE` 创建：进程起来了、窗口也有了，但永远不显示（实测 `sis app` 拉起的窗口 `IsWindowVisible=False`，直接启动同一程序是 True）。这就是用户说的「点了没反应」。拉起 GUI 程序一律用 `ShellExecuteW`。
- **Windows 退出码要按十六进制显示** — winget 用 HRESULT，直接打印是 `-1978335212`，用户拿去搜什么都搜不到；`0x8A150014` 才能对上 winget 的文档与 `winget error`。`backend.codeText` 统一处理，高位为 1 的 32 位值走十六进制。
- **非交互执行必须显式 `--yes`** — 安装与卸载保持一致：没有能回答的人（管道、CI、快捷方式）时一律拒绝，退出码 **2**（ExitUsage，含义是「这样调用在当前环境下不成立」），而不是「安装可撤销所以直接跑」。一次装 18 个软件不是无感的操作。实测 sis install -f x < NUL → exit=2 + 「非交互环境下安装需要 --yes」。（这段以前写的是退出码 1，与代码不符，按实测更正。）
- **退出码是一份契约，不是随便挑的数字** — `internal/cli/exit.go` 定义六个，脚本按它决定下一步：`0` 成功、`1` 运行时失败（可重试）、`2` 用法错误（改命令，别重试）、`3` 环境缺失（先修环境）、`4` 部分失败、`5` 全部失败。**新增码值前先想清楚调用方拿到它要做什么**——没有动作可做的区分不要加。
  - 归入 `2`（ExitUsage）的都是「换个写法就对了」：未知命令/子命令、未知参数、参数个数不对（文案要分清「缺少参数」与「参数太多」，Cobra 的 `accepts N arg(s), received M` 两个方向共用一句）、`--format` 与 `--port` 等取值非法、`sis llm set` 一个参数都没给、父命令收到未知子命令。
  - 归入 `3`（ExitEnv）的是「这台机器现在干不了」：找不到清单文件、包管理器不可用。
  - 实测过：6 个父命令里有 5 个以前对未知子命令返回 `0`——`sis preset sav work`（手滑少个 e）会让脚本以为保存成功。已在 `internal/cli/parent.go` 用 `parentRun` 统一，`completion` 因为是 Cobra 自动生成的命令仍然返回 `0`，改它要动四个能正常工作的 shell 生成器，不值当。
  - `--port 99999` 以前交给 `net.Listen`，拿到英文的 `listen tcp: address 99999: invalid port` 后按 `1` 结束；端口越界是参数写错，现在在 `guiOptionsFrom` 里先判范围，返回 `2`。
- **界面不渲染裸包 ID** — 这条以前只写在行内展示上，实际在确认弹层、进度条目、「检查更新」的提示里又犯了一遍（商店 ID `9NBLGGH4R32NV` 尤其不可读）。统一走 `app.js` 的 `displayNameOf()`，清单外的包至少去掉发布者前缀、拆开驼峰。
- **危险操作的默认焦点放在「取消」上** — 弹层刚出现就按到 Enter 不该卸载任何东西。`askConfirm({danger:true})` 会把焦点给 `#cfCancel`；破坏性提示（如「卸载不能撤销」）也不能因为「有跳过项」被顶掉。
- **Manifest keys warn, never fail** — unknown or wrongly-typed settings keys are collected into `Manifest.Warnings` and printed by `cli.loadManifest`. Refusing to run over an extra field would be worse than saying it was ignored; ignoring it silently is worse still.
- **`test/browser/` needs a real browser, so it is not in CI** — `ui-check.mjs` drives Edge over CDP to verify what static checks cannot: where focus lands, whether Tab escapes the dialog, whether clicking install actually reaches `/api/plan`. Run it before a release (`test/browser/README.md`); CI keeps the structural guard in `internal/gui/assets_wiring_test.go`.
