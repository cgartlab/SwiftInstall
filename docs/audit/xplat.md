# 跨平台一致性审计（macOS / Linux vs Windows）

- 审计日期：2026-12-16（北京时间）
- 范围：只读审计，**未修改任何源码**。产物只有这一份文档。
- 环境：Windows 10/11 + go1.25.0 windows/amd64，`GOPROXY=https://goproxy.cn,direct`，`GOTOOLCHAIN=local`（与 CI 一致）
- 依据：`AGENTS.md`、`LESSONS.md`、全部 `_windows.go` / `_other.go` 文件、`internal/backend/homebrew.go`、`internal/mirror/`、`internal/shortcut/`、`internal/desktop/`、`internal/residue/`、`macOS/packages.txt`、`macOS/install_packages.sh`、`.github/workflows/`
- 行号口径：以下行号对应 **2026-12-16 23:35 的工作区快照**。审计期间工作区里存在他人未提交的改动（`ci.yml`、`release.yml`、`internal/gui/settings.go`、`internal/gui/gui.go`、`internal/desktop/run_gui.go` 等被改动，另新增 `internal/gui/guard.go` 等未跟踪文件），行号会随这些改动漂移——每条都附了锚点文本，以文本为准。这些改动没有触及本报告的任何一条缺陷（它们加的是 gofmt/race 门禁、发布前 verify job、界面守卫），但**仍然没有 macOS job**。

---

## 一、整体判断（先回答"发的产物到底能不能用"）

| 问题 | 结论 |
|------|------|
| 发布矩阵里的产物**能构建**吗？ | **能**。darwin/arm64、darwin/amd64、linux/amd64、windows/amd64 四份 `CGO_ENABLED=0` 的 CLI 在本机交叉编译全部 `exit=0`，产物头部是真正的 Mach-O（`cf fa ed fe`）/ ELF（`7f 45 4c 46`），体积 9.5–10.5 MB。 |
| **能启动**吗？ | **能**（有 CI 证据）。`release.yml` 的 verify 步骤在四个与 GOOS 原生匹配的 runner 上真跑了 `./sis-<os>-<arch> version` 并校验输出含 tag；本机无法执行非 Windows 二进制，因此"能启动"依赖这条 CI 证据，不是我在本机实测的。 |
| macOS 产物**能干活**吗？ | **半能**。CLI 的安装主路径（`sis install -f macOS/packages.txt`，formula 走 `brew install`、cask 走 `brew install --cask`）在代码层面是通的；但**没有桌面窗口**（README 承诺的 WKWebView 窗口不存在，且当前流水线编不出来）、**没有快捷方式/入口**（`sis shortcut` 在 macOS 是硬错误）、**没有实时进度**（只有 winget 后端实现流式输出）、`.pkg` 类 cask 会卡在 sudo、`sis mirror` 对 sis 自己发起的 brew 调用不生效。 |
| Linux 产物**能干活**吗？ | **不能**。`backend.ForCurrentOS()` 对 linux 直接返回 error，`install` / `uninstall` / `status` / `search` / `tui` / `app` / **`web`** 全部硬报错；linux 产物只剩 `list` / `audit` / `toollist` / `doctor` / `logs` / `preset` / `version` 这类只读命令。而 README 恰恰把 `sis web` 推荐给 "WSL、服务器"。 |
| 一句话 | **Windows 是唯一被完整验证的平台；macOS 是"能装包、但没有壳"；Linux 是"能跑、但不能装包，连 web 界面都进不去"。** |

补充事实：仓库里**没有任何 `_darwin.go` 和 `_linux.go` 文件**——macOS 与 Linux 共用 10 个 `*_other.go`，这些文件是按"非 Windows 兜底"写的，不是按"macOS 一等公民"写的。这是本审计里绝大多数 macOS 缺陷的共同根因。

---

## 二、缺陷清单（按严重度排序）

| ID | 严重度 | 平台 | 位置 | 问题 | 证据 | 建议修法 |
|----|--------|------|------|------|------|----------|
| X1 | P0 | Linux | `internal/cli/gui.go:48-54`、`internal/backend/registry.go:20-24` | `sis web` / `sis gui` 在 Linux/WSL 上必定启动失败：`guiOptionsFrom` 先取后端，Linux 无后端 → 直接 return error。而 README 把 web 模式定位为 "WSL、服务器" 的路径。 | 交叉编译 `GOOS=linux GOARCH=amd64 go build ./...` 通过（产物可用），但 `ForCurrentOS()` 的 `default:` 分支返回 `当前平台 (linux) 暂不支持`，该 error 被 `guiOptionsFrom` 原样上抛，`runWeb` 在 `gui.Run` 之前就退出。Linux 发布产物因此没有任何图形入口。 | 让 GUI 的 backend 变成**可选**：`guiOptionsFrom` 拿不到后端时以只读模式启动（plan/status 显示"当前平台无包管理器"），把 error 留在执行安装的那一刻。至少让 `/`、`/audit`、`/toollists` 可访问。 |
| X2 | P0 | macOS | `internal/desktop/run_gui.go:1`、`.github/workflows/release.yml:108,121-130`、`README.md:68,222` | README 承诺 `sis app` 用 macOS 的 WKWebView 开窗口，但 **darwin 从未带 `gui` tag 构建过**，且以发布流水线的 `CGO_ENABLED=0` 也**编不出来**。 | `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags gui ./cmd/sis/` → `exit=1`，11 条错误（`undefined: macosApp`、`undefined: fatalHandler`、`undefined: newPlatformApp`、`undefined: mac.GetBundleID`、`undefined: smAppServiceRegister` …），均来自 `wails/v3@v3.0.0-beta.24/pkg/application`。darwin/amd64 同样 11 条。`release.yml` 的 desktop 步骤带 `if: matrix.goos == 'windows'`，darwin leg 只有 CLI。 | 二选一：① 给 darwin 加独立 leg（macos runner + `CGO_ENABLED=1`）产出 `sis-desktop-darwin-*`；② 从 README/CLI 帮助里删掉 macOS 桌面窗口承诺，明确"macOS 只有 `sis web`"。在此之前不要在任何文档里提 WKWebView。 |
| X3 | P1 | macOS | `macOS/install_packages.sh:49-54` | 遗留脚本用 `brew install <token>` 装所有包，完全不看清单的 `kind: cask`：43 项里有 **24 个 cask**（VS Code、iTerm2、Figma、Krita、Blender、Unity Hub、5 个字体、Telegram、微信、Notion、Obsidian、uTools、Raycast、Loop、Mos、Rectangle、Stats、Steam、SFM、鼠须管）全部会以 `Error: No available formula with the name "…"` 失败。同一行的 `brew list --versions <token>` 只对 formula 有效，cask 恒判定"未安装"，所以每次运行都会把 24 个 GUI 应用重装一遍。 | 脚本第 30-43 行的 awk 只提取 `- id:`，丢弃 `kind:`；第 49 行 `brew list --versions`、第 53 行 `brew install` 都没有 `--cask` 分支。清单里的 cask 条目见 `macOS/packages.txt:75-170`。 | awk 同时输出 `kind`，已装判定改 `brew list --formula/--cask <token>`，安装改 `brew install [--cask] <token>`；或直接把这脚本标为 deprecated 并在 README 移除"传统脚本"入口。 |
| X4 | P1 | macOS | `internal/shortcut/shortcut_other.go:9-15`、`internal/cli/shortcut.go:107-118`、`install.sh:153-161` | "装完必须有入口"（AGENTS.md 硬规则）在 macOS 上不成立：`shortcut.Create` 对 `!windows` 一律返回 `此平台暂不支持自动创建快捷方式`；`install.sh` 装完也不创建任何入口。且 `sis app` 的报错文案指向 `sis-desktop.exe`。 | `shortcut_other.go` 两个函数都只 `return nil, fmt.Errorf(...)`。`resolveShortcutTarget` 在 darwin 上先找 `sis-desktop.exe`/`SwiftInstall.exe`，都找不到 → 报错文案 `找不到带窗口的程序（sis-desktop.exe）`。`install.sh` 只做 `mv` 二进制 + PATH 提示。 | macOS 的入口是 `~/Applications/SwiftInstall.app`（一个薄 .app 壳，`Contents/MacOS/` 里放符号链接或启动脚本）或至少 `/Applications` 下的别名；无窗口版就生成一个 `open -a Terminal sis web` 的启动器。`shortcut` 命令在 darwin 上应实现而不是报错。 |
| X5 | P1 | macOS | `install.sh:98-134`、`internal/cli/helpers.go:19-44` | 一键装完，`sis install` 立刻失败：`install.sh` 只下载二进制，不下载/不落盘任何清单；`resolveManifest` 只在 cwd 和二进制所在目录找 `sis.yaml/sis.yml/software_list.txt/packages.txt`，`/usr/local/bin` 或 `~/bin` 下没有。安装脚本自己的最后一行提示就是 `sis install # 按清单批量安装`。 | `install.sh` 第 124-134 行只处理 `target="${install_dir}/sis"`；`resolveManifest` 的候选列表见 helpers.go:20-25，两个搜索位置都不含内置清单。仓库里也没有内置 manifest 落盘逻辑（内置清单在 `internal/toollist/builtin/*.yaml`，是 audit 用的 toollist，不是 manifest）。 | 让 `install.sh` 同时下载 `macOS/packages.txt` 到 `~/Library/Application Support/sis/` 并让 `resolveManifest` 把它作为兜底；或让 `sis install` 在无清单时提示"用 `sis toollist export` 生成一份"。 |
| X6 | P1 | macOS | `internal/backend/homebrew.go:495-525`、`internal/execx/execx.go:18-27`、`macOS/packages.txt:157-160` | 带 `.pkg` 安装器的 cask 需要管理员权限（`brew` 内部调 `sudo installer`），而 `execBrew` 从不设置 `cmd.Stdin`（nil → 子进程从 `/dev/null` 读），`sudo` 无法提问密码，直接失败。清单里的 `sfm` 就是 `.pkg` 分发的 cask。 | `execx.Command` 只调 `hideWindow(cmd)`，没有 `cmd.Stdin = os.Stdin`；`homebrew.go:497` 只设了 `Env/Stdout/Stderr`。`https://formulae.brew.sh/api/cask/sfm.json` 的 `url` 是 `.../SFM-1.14.9-Universal.pkg`（pkg 安装需要 root）。失败信息会是 sudo 的英文报错，用户读不懂"为什么装不上"。 | 交互终端下把 `Stdin` 接到 `os.Stdin`（`canAsk()` 为真时）；非交互时给 `brew` 加 `NONINTERACTIVE=1` 让失败信息可读，并在 UI 上明确"这个包需要管理员密码"。更好的做法：cask 的 `kind` 里区分 `pkg` 型，提前提示。 |
| X7 | P2 | macOS | `internal/backend/backend.go:38-42`、`internal/backend/homebrew.go:495-525`、`internal/backend/winget.go:542-543` | `InstallOptions.OnLine` 只有 winget 后端实现；Homebrew 后端把 stdout/stderr 收进 `bytes.Buffer`，**一行都不流**。macOS 上装一个大的 cask（Blender、Unity Hub、Steam）时界面/终端长时间没有任何输出，看起来像卡死。 | `grep OnLine` 只命中 `winget.go:462,519,542-543` 与 `stream.go` 的 `teeWriter`；`execBrew` 用 `cmd.Stdout = &stdout`（buffer），没有 `newTeeWriter`。 | `execBrew` 照 winget 的写法接 `brewInvocation.OnLine` + `teeWriter`；`InstallOptions` 已有字段，改后端即可，不用动 engine。 |
| X8 | P2 | macOS | `internal/engine/engine.go:251-262`、`internal/engine/plan.go:151-185` | 计划阶段已经用 `InstalledSet` 一次性拿到全部已装集合，但真正执行时 `installOne` **逐包**再问一次 `be.IsInstalled`；Homebrew 的 `IsInstalled` 是两次 `brew` 进程（formula + cask）。43 项清单 = 最多 86 次 `brew` 启动（每次 0.3–1 s），在装第一个包之前就要多等 1–2 分钟。 | `plan.go:162-169` 走 `InstalledSetProvider` 批量；`engine.go:252-262` 无条件 `be.IsInstalled(ctx, pkg.ID)`，没有任何批量路径。 | `Engine` 记住 `BuildPlan` 算出的 `installed` 映射（或把 `installedLookup` 结果放进 `Options`），`installOne` 优先查它，查不到才逐包探测。 |
| X9 | P2 | macOS / 全平台 | `internal/mirror/mirror.go:33-71,140-189`、`internal/cli/mirror.go:25-36` | `sis mirror apply` 只是往 `~/.zshrc` / `~/.bash_profile` 注入 `HOMEBREW_*` 与 `SIS_GH_PROXY`，**sis 进程自己从不读取 `mirror.env`**：`homebrew.go` 的 `env()` 只有 `os.Environ()` + 4 个 `HOMEBREW_NO_*`。后果：从 Finder/桌面图标启动的 GUI 不经过 shell rc，镜像完全不生效；`SIS_GH_PROXY` 只有 `github` 后端（`github.go:241-247`）读，`update` 包下载不走它；而 macOS 上并没有 GUI 可执行文件，所以"镜像"只在"用户从终端启动 sis"时才有一半效果。 | `grep HOMEBREW_` 在非测试代码里只命中 `homebrew.go:438-441`（4 个 `NO_*`）；`mirror.go` 的 5 个 `HOMEBREW_*` 只出现在 `envContent()` 写文件的那一行。 | 在 `homebrew.go` 的 `env()` 里先读 `<configdir>/sis/mirror.env` 解析出 KEY=VALUE 并注入（与 shell rc 注入二选一，或两边都做），这样 CLI 和 GUI 一致；`SIS_GH_PROXY` 同样读一次文件而不是只读环境变量。 |
| X10 | P2 | macOS | `internal/toollist/toollist.go:19-32`、`internal/gui/manifest_add.go:83`、`internal/backend/homebrew.go:384-412` | 内置清单项（`Item`）**没有 `kind` 字段**，GUI 里"把清单项加入安装清单"生成的 `manifest.Package.Kind` 恒为空 → 每个 cask 都先执行一次注定失败的 `brew install <token>`，靠解析 brew 的英文错误串（`no available formula`）再重试 `--cask`。brew 一旦改措辞，所有 GUI 加进来的 cask 全坏。 | `Item` 结构体只有 `Brew/Winget/...`，无 `Kind`；`Install` 的 `case "":` 分支依赖 `isFormulaUnavailable()` 的子串匹配（`homebrew.go:482-492`）。 | 给 `toollist.Item` 加 `kind`，或让 `InstallID()` 返回 `(id, kind)`；cask 判断用 `brew info --json=v2` 的 `casks` 字段而不是错误文本。 |
| X11 | P2 | macOS | `internal/backend/homebrew.go:435-454` | 无条件设 `HOMEBREW_NO_AUTO_UPDATE=1`：brew 永不更新 formula 索引，一台几个月没手动 `brew update` 的机器会认为新 token "不存在"（`Error: No available formula`），叠加 X10 的错误串回退，会把"索引旧"误判成"该走 cask"。同时 `HOMEBREW_NO_INSTALL_CLEANUP` 让旧版本残留不被清理，磁盘只涨不降。 | `env()` 里四个 `HOMEBREW_NO_*` 是硬编码常量，没有开关也没有"索引过期多久"的判断。 | 保留 `NO_ANALYTICS` / `NO_ENV_HINTS`；`NO_AUTO_UPDATE` 改为"索引超过 N 天则允许更新一次"（读 `$(brew --repo)/.git/FETCH_HEAD` 的 mtime），或加 `--auto-update` flag。 |
| X12 | P2 | macOS / Linux | `internal/gui/settings.go:362-373`、`internal/log/log.go:102-121`、`internal/bootlog/bootlog.go:20-28` | 设置页显示的"日志位置"在 macOS 上是错的：`loggerPath()` 用 `LOCALAPPDATA` → `os.UserCacheDir()`（macOS = `~/Library/Caches`），而真实日志目录是 `~/Library/Logs/sis`（`log.DefaultDir()` 的 darwin 分支）。Linux 同样错（`~/.cache` vs `~/.local/state`）。`bootlog` 又用了第三种约定。用户按设置页给的路径去打包日志会拿到空目录。 | `settings.go:363-372` 与 `log.go:103-119` 两套独立实现，没有共享函数。 | 让 `gui` 调 `logger.DefaultPath()`（导出已有），删掉 `loggerPath()` 里的重复逻辑。 |
| X13 | P3 | macOS | `internal/gui/assets/keys.js:7-13,44-48`、`internal/gui/settings.go:54-68` | 快捷键默认值是 Windows 写法（`Ctrl+K` / `Ctrl+A`），而 `combo()` 把 Cmd 编码成 `Meta+K`，字面比较永远不相等 → macOS 上 Cmd+K、Cmd+A **不生效**（Cmd+K 只是因为 `index.html:381` / `cmdk.js:168` 另写了一条 `metaKey\|\|ctrlKey` 的硬编码判断才碰巧能用）。设置页展示的也是 `Ctrl+K`。 | `matches` = `combo(e) === want`，`want` 来自服务端默认值 `"Ctrl+K"`；darwin 上没有把默认值换成 `Meta+K` 的逻辑（`settings.go:54-68` 不区分平台）。 | `DefaultSettings()` 按 `runtime.GOOS` 给 `Meta+K`/`Meta+A`，`keys.js` 的 `matches` 在 darwin 上把 `Ctrl` 与 `Meta` 视作等价；设置页文案跟着平台变。 |
| X14 | P3 | Linux | `internal/toollist/toollist.go:225-230` | `DefaultNameFor("linux")` 落到 `BuiltinName`（`mac-designers.yaml`）——Linux 上 `sis audit` 用的是**macOS 设计师清单**，建议里全是 `brew install`。 | `DefaultNameFor` 只在 `windows` 时切到 `windows-essentials.yaml`，其余一律返回 macOS 默认；`AvailableFor` 对 linux 放行所有清单（`toollist.go:128-130`）。 | Linux 上默认改为"无内置清单"并提示用 `--toollist` 指定，或增加一份 `linux-essentials.yaml`。 |
| X15 | P3 | CI | `.github/workflows/release.yml:142-156` | "嵌入 ldflags 校验"这一步**永远不会成功**：Go 1.25 的 build info 里根本不记录 `-ldflags`（只记 `-trimpath`、`CGO_ENABLED`、`GOOS/GOARCH`），所以 `go version -m … \| grep -q -- "-ldflags=.*main.Version=${tag}"` 恒不匹配，`Embedded ldflags OK` 永远不打印。真正的门禁只剩"在原生 runner 上跑 `version`"。 | 本机实测：`go build -trimpath -ldflags "-s -w -X main.Version=v9.9.9-test" -o t.exe .` 后 `go version -m t.exe` 只有 `build -trimpath=true`，`-ldflags` 行数为 0。 | 改成跑 `./sis-<os>-<arch> version \| grep <tag>`（当前已在做，保留即可），删掉 ldflags 那条死检查；或改校验 `vcs.revision`/`vcs.time`。 |
| X16 | P3 | macOS | `internal/backend/homebrew.go:90-116,138-149,163` | `Detect()` 只判断 `brew` 文件存在，不判断版本；后端直接依赖 `brew list --formula` / `brew list --cask`（`brew cask list` 之后的写法）。老机器上的旧 brew 会在"是否已安装"这一步失败，而失败被 `errors.As(*brewExitError) → false, nil` 吞成"未安装"，表现为"全都未安装、全都重装"。 | `installedInChannel` 把所有非零退出都当成"没装"（`homebrew.go:140-146`），没有任何版本/能力探测。 | `Detect()` 里跑一次 `brew --version` 解析主版本号，低于支持线时给出明确中文错误；或先 `brew list --formula` 探一次能力。 |
| X17 | P3 | macOS | `internal/cli/mirror.go:34`、`internal/mirror/mirror.go:33-49` | `sis mirror apply` 结束后提示 `source ~/.config/sis/mirror.env`，但 macOS 上 `os.UserConfigDir()` 返回 `~/Library/Application Support`，文件实际在 `~/Library/Application Support/sis/mirror.env`。用户照抄命令会 `No such file`。 | `ConfigDir()` 用 `os.UserConfigDir()`；提示语是硬编码字面量。 | 提示语改成打印 `mirror.EnvFile()` 的真实路径。 |
| X18 | P3 | macOS | `internal/backend/github.go:35-47` | `GithubBackend.Detect()` 无条件成功（只要 `~/.local/bin` 可创建），于是 github 后端永远出现在 `ExtraBackends` 里；而 macOS 默认 PATH 不含 `~/.local/bin`，从 `github` 源装出来的二进制**装了但敲不出来**——又一次"装完没有入口"。 | `Detect()` 只 `os.MkdirAll`，没有判断目录是否在 PATH 上；`binName` 在 darwin 上不加后缀，直接落到 `~/.local/bin/<repo>`。 | `Detect()` 检查 `~/.local/bin` 是否在 `PATH`，不在就拒绝注册或提示用户加 PATH；或改落到 `/usr/local/bin`（若可写）。 |
| X19 | P3 | macOS（未验证面） | `internal/desktop/tray.go:12-13`、`internal/desktop/run_gui.go:68`、`internal/gui/icons_other.go:9-13` | 一旦 X2 被修好（darwin 能编 gui），还有两处明显的 Windows 假设没改：托盘与"关于"对话框的图标是 `.ico`（macOS 需要 PNG/NSImage）；`installedIconPaths` 在非 Windows 上恒返回 nil，所以 macOS 窗口里"从已装程序提取图标"这条路不存在，只能走 CDN 图标库。 | `//go:embed assets/app.ico` + `application.Options.Icon: trayIcon`；`icons_other.go` 三个函数分别返回 `nil`/`""`/`os.ErrNotExist`。 | 打包一份 `app.png`（512×512）给 darwin 用；图标提取在 darwin 上读 `.app/Contents/Resources/*.icns` 并转 PNG。 |
| X20 | P3 | macOS | `.github/workflows/ci.yml:19-160` | **CI 里没有任何 macOS job**。`ci.yml` 只有 ubuntu（`go build ./...` + `go vet` + `go test`）和 windows（`-tags gui` 编译 + `go test -tags gui ./internal/desktop/`）。darwin 路径一年只在发版时被编译一次，且只跑 `version`。这是 X1–X9 全部得以长期潜伏的结构性原因。 | `ci.yml` 只有 `linux`(19) 与 `windows`(95) 两个 job，没有 `macos-latest`。 | 加一个 `macos-latest` job：`go build ./...` + `go vet ./...` + `go test ./...` + 用 `macOS/packages.txt` 跑 `sis list`/`sis status --format json`（status 需要真 brew，可用 `if: env.BREW == '1'` 条件跑）。 |

**统计**：P0 = 2，P1 = 4，P2 = 6，P3 = 8，共 20 条。

---

## 三、最该先修的三条

1. **X1（Linux `sis web` 死路）**——发布矩阵里就有一份 linux/amd64，README 把它推给 WSL/服务器，而它连只读界面都进不去。修起来最小：把 GUI 的 backend 变成可选，`nil` 时以只读模式跑。这条修完，Linux 产物从"只能列清单"变成"能看能体检"，也顺手让 `sis web` 在没有包管理器的机器上可用。
2. **X2（macOS 桌面窗口不存在）**——这是"文档承诺 vs 交付物"的正面冲突，且是 P0 级的产品口径问题。要么补 darwin GUI leg（成本高：要 cgo + macos runner + 图标改造，且拖出 X19 一串），要么**先把承诺撤掉**（成本近零，且立刻诚实）。建议先撤承诺，再单独排期。
3. **X3 + X4（macOS 的"入口"整条链断）**——遗留脚本装不了 24 个 GUI 应用、`sis shortcut` 直接报错、`install.sh` 装完不留清单。三处叠起来就是"新 Mac 上按 README 走一遍，最后没有一个能点开的东西，`sis install` 还告诉你找不到清单"。这是 macOS"一等公民"叙事最直接的破产点。

---

## 四、逐条详情

### X1 — Linux 上 `sis web` 必定失败（P0）

```
internal/backend/registry.go:14-25
	switch runtime.GOOS {
	case "darwin":  return NewHomebrewBackend(), nil
	case "windows": return NewWingetBackend(), nil
	default:        return nil, fmt.Errorf("当前平台 (%s) 暂不支持…", runtime.GOOS)
	}

internal/cli/gui.go:48-54
	be, err := backend.ForCurrentOS()
	if err != nil { return gui.Options{}, err }   // ← web 模式在这里就死了
```

调用链：`sis web` → `runWeb` → `guiOptionsFrom` → 返回 error → `gui.Run` 从未执行。同一路径也吃掉了 `sis gui`（`runGUI` → `desktop.Available()==false` → `runWeb`）。

Linux 上仍然可用的命令（不需要后端）：`list`、`audit`、`toollist`、`guide`、`explain`（需 LLM）、`doctor`（降级显示包管理器 ✗）、`logs`、`preset`、`mirror`、`version`、`update`、`help`。

修法要点：`gui.Options.Backend` 已经是接口，把 `nil` 变成一个"不可用后端"（所有方法返回"当前平台无包管理器"）即可让页面渲染、plan 显示为"不可用"，而不是整个进程退出。

### X2 — macOS 桌面窗口：不存在，也编不出来（P0）

交叉编译实测（本机 go1.25.0 windows/amd64，`GOPROXY=goproxy.cn`）：

```
$ GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags gui -o sis-gui-darwin-arm64 ./cmd/sis/
# github.com/wailsapp/wails/v3/pkg/application
…/events_common_darwin.go:14:10: undefined: macosApp
…/application.go:57:2: undefined: fatalHandler
…/application.go:68:9: result.logPlatformInfo undefined (type *App has no field or method logPlatformInfo)
…/application.go:664:11: undefined: newPlatformApp
…/autostart_darwin.go:33:9: undefined: mac.GetBundleID
…/autostart_darwin.go:49:13: undefined: smAppServiceRegister
…/autostart_darwin.go:51:29: undefined: errSMAppServiceUnavailable
…/autostart_darwin.go:65:13: undefined: smAppServiceUnregister
…/autostart_darwin.go:65:69: undefined: errSMAppServiceUnavailable
…/autostart_darwin.go:65:116: undefined: errSMAppServiceNotRegistered
…/autostart_darwin.go:65:116: too many errors
exit=1
```

darwin/amd64 输出完全相同（同样 11 条）。原因：wails v3 的 darwin 平台层是 cgo 文件，`CGO_ENABLED=0` 时整批被排除，只剩引用它们的跨平台文件 → `undefined`。

`CGO_ENABLED=1` 在 Windows 上也编不出（`cgo: C compiler "clang" not found`），这不能证明 Mac 上编不过——在 macOS 上开 cgo 大概率能过——但**当前流水线从不开 cgo**（`release.yml:108` 是全局 `CGO_ENABLED: "0"`），所以按现有 workflow，darwin 桌面产物**不存在也产不出**。

同一现象在 Linux 上也成立（`GOOS=linux CGO_ENABLED=0 go build -tags gui` → `undefined: pointer` × 11），说明"GUI 只在 Windows 上被验证过"（`ci.yml:118-119` 的注释自己也写了："Windows 的 WebView2 不需要 cgo，所以能直接编译"）。

### X3 — 遗留 macOS 脚本装不了 cask（P1）

清单 43 项 = 19 formula + 24 cask。脚本第 30-43 行的 awk 只取 `- id:` 行，`kind:` 被整行丢弃；第 49-54 行：

```
if brew list --versions "$package" > /dev/null; then
    echo "$package 已经安装，跳过。"
else
    brew install "$package"
fi
```

- `brew list --versions visual-studio-code` → 非零退出（cask 不在 formula 列表里）→ 判定"未安装"
- `brew install visual-studio-code` → 以 `Error: No available formula with the name "visual-studio-code".` 失败（brew 可能附带一句"它在 cask 里"的提示，但 `brew install` 不会自己改用 cask）

所以每次运行，24 个 GUI 应用都会"重装失败"，且脚本以 `所有软件安装完成！` 收尾（第 57 行），退出码 0——用户看不到失败。

对照 `sis`：`macOS/packages.txt` 的 `kind: cask` 在 `sis install` 路径下是被尊重的（`homebrew.go:396-398` → `brew install --cask`），所以**只有遗留脚本这一条路是坏的**。

### X4 — macOS 没有"能点开的东西"（P1）

- `internal/shortcut/shortcut_other.go`：`//go:build !windows`，两个函数都只 `return nil, fmt.Errorf("此平台暂不支持自动创建快捷方式")`。注释写的是"需要单独实现，不能拿 Windows 的做法糊过去"——但 macOS 已经是一等公民了，这个 TODO 一直没做。
- `internal/cli/shortcut.go:107-118`：在 darwin 上先找 `sis-desktop.exe`、`SwiftInstall.exe`，都不存在，`desktop.Available()` 也是 false，于是返回 `找不到带窗口的程序（sis-desktop.exe）`。
- `install.sh`：只 `mv` 二进制、提示 PATH，没有任何 .app / 别名 / 启动器。

结论：macOS 用户的"入口"只有终端里的 `sis`。对不熟悉命令行的人（AGENTS.md 里"装完必须有入口"这条规则针对的正是这些人），等于没装。

### X5 — 一键装完之后 `sis install` 找不到清单（P1）

`install.sh:153-161` 的输出：

```
  sis install     # 按清单批量安装
  sis list        # 查看清单
  sis status      # 检查安装状态
  sis tui         # 交互式界面
```

而机器上此刻没有任何清单文件：`resolveManifest()`（`helpers.go:19-44`）只查 cwd 与 `os.Executable()` 所在目录。`sis install` 会报：

```
未找到清单文件

请使用 -f 指定文件路径、--preset 指定预设，或在当前目录创建 sis.yaml / software_list.txt
```

`sis web` 反而是好的：`guiOptionsFrom` 在无清单时走 first-run 模式（`/audit` 首屏体检），所以 macOS 用户至少还有一个能打开的东西——这也说明 X1 那条（web 模式被 backend 挡住）值得优先修。

### X6 — `.pkg` 类 cask 卡在 sudo（P1）

`execBrew`：

```go
cmd := execx.Command(ctx, inv.ExecPath, inv.Args...)
if inv.Env != nil { cmd.Env = inv.Env }
var stdout, stderr bytes.Buffer
cmd.Stdout = &stdout
cmd.Stderr = &stderr
err := cmd.Run()
```

`cmd.Stdin` 始终为 nil → 子进程的 stdin 是空设备。`brew install --cask sfm` 内部要 `sudo installer -pkg …`，sudo 拿不到终端/密码 → 失败，且错误是 sudo 的英文输出（会被 `brewExitError` 包成 `brew exited with code N: …`，中文提示只在 stderr 为空时才生成）。

清单里的 `sfm` 的 cask 定义：`url` = `.../SFM-1.14.9-Universal.pkg`（来自 formulae.brew.sh API），是 `.pkg` 安装器。

### X7 — macOS 上没有实时进度（P2）

`backend.go` 的 `InstallOptions.OnLine` 文档写着"streams the package manager's own output while the command runs"，`engine.go:280-283` 也把它接上了，但：

```
grep OnLine → 只有 winget.go（462/519/542/543）与 stream.go
```

`execBrew` 没有 `OnLine` 字段、不用 `teeWriter`。所以 `sis install` 在 macOS 上：终端只有每包结束后的 `✓/✗`，GUI 的 activity 面板空白。装 Blender/Steam 这类几百 MB 的 cask 时，用户会以为卡死。

### X8 — 装包前先跑 2×N 次 brew（P2）

`BuildPlan` 已经批量拿到了 `installed`（`plan.go:151-185`，Homebrew 实现 `InstalledSet`，一次 `brew list --formula -1` + 一次 `--cask -1`），但 `Install` 阶段 `installOne` 又对每个包调 `be.IsInstalled`：

```go
if e.opts.SkipExisting && !e.opts.DryRun {
    installed, err := be.IsInstalled(ctx, pkg.ID)   // ← 每包 2 次 brew 进程
```

`IsInstalled` = `installedInChannel(formula)` + 可能再 `installedInChannel(cask)`。43 项清单在 macOS 上多出 ~86 次 `brew` 冷启动。

### X9 — `sis mirror` 对 sis 自己基本无效（P2）

`mirror.Apply()` 的产物只有两样：`<configdir>/sis/mirror.env` 文件、shell rc 里的标记块。`homebrew.go` 的 `env()`：

```go
env := os.Environ()
env = append(env, "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ENV_HINTS=1",
                     "HOMEBREW_NO_INSTALL_CLEANUP=1", "HOMEBREW_NO_ANALYTICS=1")
```

没有任何一处读 `mirror.env`。因此：
- 从终端启动 `sis`（rc 已被 source）→ 镜像生效（因为环境变量被继承）。
- 从 Finder/桌面图标/快捷方式启动 → PATH 与 rc 都不存在 → 镜像不生效。
- `SIS_GH_PROXY`：只有 `github.go:241-247` 的 `withProxy()` 读它，`update` 包的下载（`check.go/download.go`）只读 `HTTP(S)_PROXY`。

macOS 上没有 GUI 二进制，所以 X9 在 macOS 上的现实表现是"只有终端启动才有一半效果"；一旦 X2 被修好，它会变成"GUI 完全没有镜像"。这也解释了为什么这条看起来像死代码：它确实还在被 `sis mirror` 调用，但产物只对"父 shell"有意义。

### X10 — 清单项丢了 kind，靠英文错误串兜底（P2）

`toollist.Item` 字段：`Name/Brew/Winget/Role/Category/License/FreeTierEnough/AlternativeTo/Why/VersionNote/VerifiedAt/Sources` —— **没有 `kind`**。GUI 把清单项变成 manifest 包时（`manifest_add.go:83` 取请求体的 `Kind`）拿不到 cask 信息。

`Install` 的兜底：

```go
case "":
    out, err := h.runBrew(ctx, env, "install", id)
    if err == nil { return out, nil }
    if isFormulaUnavailable(out, err) {           // 匹配 "no available formula" 等英文子串
        return h.runBrew(ctx, env, "install", "--cask", id)
    }
```

后果：每个 cask 多一次注定失败的 brew 调用（它的 stderr 被直接丢掉，用户看不到，只在 debug 日志里留痕），且正确性完全依赖 brew 的错误措辞。

### X11 — `HOMEBREW_NO_AUTO_UPDATE=1` 的代价（P2）

`NO_AUTO_UPDATE` 让 brew 用缓存索引；新发布的 token 在旧索引里"不存在"。叠加 X10 的"no available formula → 改走 cask"，一个**新增的 formula** 可能被误判并尝试 cask 安装，最终给出 `Cask 'xxx' is unavailable` 这种答非所问的错误。`NO_INSTALL_CLEANUP` 则让旧版本永远留着。

### X12 — 设置页显示的日志路径是错的（P2）

```
gui/settings.go:363-372      LOCALAPPDATA → os.UserCacheDir() → <cache>/sis/logs/sis.log
log/log.go:103-119           darwin: ~/Library/Logs/sis/sis.log；linux: ~/.local/state/sis/logs
bootlog/bootlog.go:21-27     LOCALAPPDATA → os.UserCacheDir() → <cache>/sis/logs/boot.log
```

macOS 上设置页给出 `~/Library/Caches/sis/logs/sis.log`，真实文件在 `~/Library/Logs/sis/sis.log`。Linux 同理（`.cache` vs `.local/state`）。Windows 因为 `LOCALAPPDATA` 两者恰好一致，所以这个 bug 只在 macOS/Linux 上出现——典型的"只在开发机上看不出来"。

### X13 — 快捷键默认值是 Windows 写法（P3）

`keys.js` 的 `combo()`：`ctrlKey→"Ctrl"`、`metaKey→"Meta"`，`matches()` 做字面相等比较。默认值 `Ctrl+K` / `Ctrl+A` / `?` / `/` / `F5`（`settings.go:54-68` 与 `keys.js:7-13` 两处硬编码）。macOS 上按 Cmd+K 得到 `"Meta+K"` ≠ `"Ctrl+K"`。Cmd+K 能用是因为 `index.html:381` 与 `cmdk.js:168` 各有一条独立的 `metaKey||ctrlKey` 判断，而 Cmd+A（全选）、F5（刷新）没有。

### X14 — Linux 默认清单是 macOS 的（P3）

`DefaultNameFor(goos)` 只在 `windows` 时切 `windows-essentials.yaml`，其余返回 `BuiltinName = "mac-designers.yaml"`。Linux 上 `sis audit` 会用"设计师的 Mac 起步软件清单"，建议项全是 `brew install …`。`AvailableFor` 对 linux 放行所有清单（`toollist.go:128-130` 的注释解释这是为了让 ubuntu CI 上的测试能过），于是错误被"顺手放行"掩盖。

### X15 — 发布流水线的 ldflags 校验是死代码（P3）

本机实测（go1.25.0）：

```
$ go build -trimpath -ldflags "-s -w -X main.Version=v9.9.9-test" -o t.exe .
$ go version -m t.exe
  … build	-trimpath=true
  … build	CGO_ENABLED=0
$ go version -m t.exe | grep -c -- "-ldflags"
0
```

`release.yml:148-150` 的 `grep -q -- "-ldflags=.*main.Version=${tag}"` 恒不成立。好在同一段还有第 2) 步"原生执行"，四个 leg 的 runner 都与 GOOS 匹配，所以发布校验**实际是有效的**，只是那句"兜底"从来没用过——一旦某个 leg 换成不能原生执行的 runner（例如 arm64 产物放到 x86 runner 上做交叉校验），门禁会静默失效。

### X16 — 没有 brew 版本下限（P3）

`Detect()` 只做 `stat`。`installedInChannel` 把所有非零退出都当"没装"：

```go
if errors.As(err, &exitErr) { return false, nil }   // 任何非零退出 = 未安装
```

旧 brew（`brew list --formula` / `--cask` 之前的版本）会在这里持续失败，被读成"全都未安装"，表现为"每次 install 都重装"而不是报错。

### X17 — mirror 提示路径在 macOS 上是错的（P3）

`cli/mirror.go:34`：`source ~/.config/sis/mirror.env`。macOS 上 `os.UserConfigDir()` = `~/Library/Application Support`，真实路径是 `~/Library/Application Support/sis/mirror.env`。应改为打印 `mirror.EnvFile()`。

### X18 — github 后端装到 PATH 之外（P3）

`Detect()` 无条件 `MkdirAll("~/.local/bin")` 并返回 nil，所以它永远被注册；安装目标 `~/.local/bin/<repo>` 不在 macOS 默认 PATH（`/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin`）里。用户装完敲不出命令，与 X4 是同一类问题。

### X19 — 即使 X2 修好，GUI 仍有 Windows 假设（P3）

- `tray.go:12-13`：`//go:embed assets/app.ico`，同时用于 `application.Options.Icon`（macOS 期望 PNG/NSImage）。
- `run_gui.go:68`：注释与实现都按 Windows 写（`Icon: trayIcon`）。
- `gui/icons_other.go`：`installedIconPaths` 恒 nil → macOS 窗口拿不到本机应用图标，只能走 CDN 图标库。

### X20 — CI 没有 macOS（P3，结构性）

`ci.yml` 只有 `linux`（ubuntu-latest）与 `windows`（windows-latest）。darwin 代码路径一年只在发版时被编译一次，且只跑 `version`。X1–X9 能长期存在，直接原因就是"没有任何自动化会在 macOS 上跑一次真实命令"。

---

## 五、已验证「不是问题」的点（避免下一轮重复怀疑）

| 假设 | 结论 | 依据 |
|------|------|------|
| `os.UserConfigDir()` 在 macOS 上会返回奇怪路径 | **正常**：返回 `~/Library/Application Support`，`gui.json` / `llm.json` / `mirror.env` 都落在 `…/sis/` 下，符合 macOS 惯例。Windows 用 `%APPDATA%`，行为一致。 | `gui/settings.go:73-83`、`llm/llm.go:28-38`、`mirror/mirror.go:33-40` |
| 中文文件名 NFC/NFD 会让图标缓存 key 不一致 | **不会**：缓存文件名是 `sha1(slug)` 的十六进制（`iconCachePath`），而 slug 只由 ASCII 包 ID 推导。全链路没有把用户文件名当作 key。 | `gui/icons.go:297-336`、`sanitizeFileName:242-256` |
| `macOS/packages.txt` 的 token 是否真实存在 | **未见拼错**。逐个请求 `https://formulae.brew.sh/api/{formula,cask}/<token>.json` 验证了 20 个最可能出错的 token：5 个字体 cask、`squirrel-app`、`utools`、`loop`、`mos`、`stats`、`raycast`、`wechat`、`steam`、`unity-hub`、`sfm`、`mas`、`zsh`、`python@3.12`、`oh-my-posh`（是 formula，不是 cask——清单标对了），全部 200。其余（`git`/`gh`/`node`/`pnpm`/`go`/`jq`/`wget`/`ripgrep`/`fd`/`bat`/`htop`/`neovim`/`tmux`/`starship`/`scrcpy`/`visual-studio-code`/`iterm2`/`figma`/`krita`/`blender`/`telegram`/`notion`/`obsidian`/`rectangle`）是长期存在的官方条目，未逐个请求。**LESSONS.md「macOS / Homebrew」里那条 token 拼错的教训，在这份清单上已经不复现。** | formulae.brew.sh API |
| 清单里的 `kind` 会被 `sis install` 尊重 | **会**：`engine.go:277` 把 `pkg.Kind` 传进 `InstallOptions`，`homebrew.go:395-411` 三路分支。坏的只是遗留脚本（X3）。 | 代码 |
| 界面字体/滚动条是 Windows-only 写法 | **不是**：`--sans` 以 `-apple-system, BlinkMacSystemFont, "SF Pro Text"` 开头，滚动条有 `@supports not selector(::-webkit-scrollbar)` 兜底，且刻意避开了会让 `::-webkit-scrollbar` 失效的 `scrollbar-width`（LESSONS 那条规则在代码里被注释固定住了）。 | `gui/assets/styles.css:34,604-656` |
| `_other.go` 里 `desktop.ReportFatal` 是空实现会不会导致 macOS 崩溃静默 | 在 macOS 上不构成问题：`desktop.Available()` 恒 false（没有 gui 构建），走的是 CLI 路径，stderr 正常。**但** X2 修好之后这里必须补实现。 | `desktop/notify_other.go:8`、`run_nogui.go` |

---

## 六、复现方式（本审计用到的全部命令与原始输出）

```powershell
$env:GOPROXY="https://goproxy.cn,direct"; $env:GOTOOLCHAIN="local"

# 1) 纯 CLI 交叉编译：全部通过
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build ./...   # exit=0
GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build ./...   # exit=0
GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build ./...   # exit=0

# 2) 发布口径（-trimpath + ldflags），检查产物真的是 Mach-O / ELF
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.Version=v9.9.9-test -X main.Commit=abc1234 -X main.Date=…" \
  -o sis-darwin-arm64 ./cmd/sis/
# → exit=0, 9 534 338 B, magic = cf fa ed fe 0c 00 00 01   (Mach-O 64-bit arm64)
#   sis-darwin-amd64: exit=0, 10 132 304 B, magic = cf fa ed fe 07 00 00 01
#   sis-linux-amd64 : exit=0,  9 908 408 B, magic = 7f 45 4c 46 02 01 01 00 (ELF 64)
#   sis-windows-amd64.exe: exit=0, 10 512 896 B, magic = 4d 5a

# 3) GUI tag：只有 Windows 能过
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags gui ./...            # exit=0
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags "gui,packedassets" ./cmd/sis/  # exit=0
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -tags gui ./cmd/sis/ # exit=1，11 条 undefined（见 X2）
GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build -tags gui ./cmd/sis/ # exit=1，同样 11 条
GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -tags gui ./cmd/sis/ # exit=1，11 条 undefined: pointer
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=1 go build -tags gui ./cmd/sis/ # exit=1（本机无 clang，不构成对 Mac 的结论）

# 4) build info 里没有 -ldflags（X15）
go version -m sis-darwin-arm64 | grep -c -- "-ldflags"   # → 0
```

未在本机验证的部分（需要真机）：macOS/Linux 二进制的实际运行、`brew` 的真实输出、cask 的 sudo 行为。这些条目的结论均标注为"代码路径确定"，而非"实测"。
