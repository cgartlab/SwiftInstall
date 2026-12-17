# 核心逻辑审计：engine / backend / execx / verify / residue（只读）

审计对象：`internal/engine/`（engine.go 411 行 + plan.go 190 行）、`internal/backend/`（winget.go 652、homebrew.go 525、npm.go 167、github.go 333、stream.go 167、errors.go 146、registry.go 39、backend.go 167、winget_aliases.go 42）、`internal/execx/`（execx.go 27 + 两个平台文件，共 58 行）、`internal/verify/`（76 行）、`internal/residue/`（235 + 108 行），以及它们唯一的编排入口 `internal/cli/{install,uninstall,status,verify}.go`、`internal/gui/{gui,plan,settings,manifest_add}.go`、`internal/tui/run.go`。

方法：读全部源码；`go build ./...` / `go vet ./...` 通过（go1.25.0 windows/amd64）；用真实 `winget list`（本机 v1.30.320、zh-CN、251 行输出）验证解析器；用临时测试（跑完已删）复现两处 plan/run 分歧；查 winget 上游源码核对返回码语义；**没有执行任何 install / uninstall**。并发部分想跑 `go test -race` 但本机没有 C 编译器（`cgo: C compiler "gcc" not found`），已如实标注「未实测」。

行号以审计时的 `internal/gui/gui.go` 工作副本为准（该文件当时正被另一位审计员同时修改，插入了 `Options.Embedded` 与请求守卫，行号已按最新内容核对；`engine`/`backend`/`execx`/`verify`/`residue`/`cli` 未被并发修改）。

## 整体判断

引擎主流程本身是清楚的：先出计划再执行、去重、单个失败不中断、部分失败才非零退出、reboot 单独归一类、装完再复核一遍。**问题不在流程，而在流程脚下缺的三样东西：没有超时、没有取消、没有进程树。** 三者叠加的后果是：一个卡住的 winget 能让 GUI 永久失去响应（`mu` 被一直占着），CLI 上按 Ctrl+C 会把 `winget`/`msiexec` 留在后台继续装，而用户得不到任何一句解释。

第二类问题集中在"计划承诺"和"真实执行"之间。`/api/plan` 与 `/api/run` 共用了选包逻辑和选项函数（这条 AGENTS.md 的规矩守住了），但**没有共用后端集合**：`/api/plan` 从不调 `SetBackends`，于是 `source: npm|github` 的包在弹层里是用 winget 判定的——卸载弹层写着「另有 N 项未安装，将跳过」，点确认后它们真的被卸载了。同一个根因还让 `plan` 与 `run` 用两套不同的"是否已装"判定（批量清单 vs 逐包 `winget list --id`），而仓库自己的 `winget_aliases.go` 注释已经记录了这种不一致的真实受害者（Office）。

第三类是"错误被吞"。`winget list --id` 的任何非零退出都被当成"未安装"，于是一次源更新失败就能让 `sis status`、`/api/status`、`sis install --skip-existing` 集体把已装软件判成未装。这一条本身不致命，但它会放大 CORE-04 的分歧，并让"装完再复核"变成新的误报来源。

值得肯定的地方要说清楚：`parseWingetList` 我用本机真实输出验过——251 行表格全部还原，包括中文表头、`ARP\Machine\X64\Steam App 384190` 这种带空格的 ID、以及 `Microsoft Visual C++ 2008 … Microsoft.VCRedist.2008.x64` 这种名称溢出把 ID 挤进前一格的行；`isWingetEmptyResult` 用退出码而不是本地化文案判空，也是对的。reboot 码的**数值**（0x8A150109/10A/10B = -1978334967/-4966/-4965）与 winget 上游 `AppInstallerErrors.h` 完全一致——问题不在数值，在于 109 这个码上游根本不会以退出码形式交出来（见 CORE-03）。

共 16 条：**P0 = 1，P1 = 4，P2 = 6，P3 = 5**。

## 缺陷清单

| ID | 严重度 | 位置(file:line) | 问题 | 复现/触发条件 | 用户后果 | 建议修法 |
|---|---|---|---|---|---|---|
| CORE-01 | P0 | `internal/execx/execx.go:18-22`；`internal/backend/winget.go:537-547`；`internal/gui/gui.go:1370-1393` | 子进程没有超时；`execx.Command` 不设 `WaitDelay`。winget 的子安装器（msiexec 等）继承管道并可能比 winget 活得更久，`cmd.Run()` 于是永不返回 | 装一个会挂住或会拉起常驻子进程的包（或 winget 自身卡在源/网络）；GUI 上点安装后不再有任何进度 | 窗口永久停在"进行中"，且 `s.mu` 被占着，之后每次安装/卸载都排队等待；CLI 侧表现为光标不动、无输出、无日志收尾 | `execx.Command` 用 `context.WithTimeout`（带 Done 通道，见证据）+ `cmd.WaitDelay = 5s`；`winget install` 补 `--disable-interactivity` |
| CORE-02 | P1 | `internal/cli/install.go:102`、`internal/cli/uninstall.go:66`；`internal/execx/execx.go:18`、`execx_windows.go:17-23`；`internal/gui/gui.go:135-189`（无 cancel 路由） | 没有取消通道；`CommandContext` 取消只 `Kill` 直接子进程；CLI 两条批量命令用 `context.Background()`，连信号都没接 | CLI 安装中途 Ctrl+C；GUI 中途关窗口/Ctrl+C 停 `sis web` | 进程退出、`winget`/`msiexec` 继续在后台装；没有汇总、没有日志结论，下次启动状态未知 | 子进程放进 Job Object（Windows）或 `CREATE_NEW_PROCESS_GROUP` + `taskkill /T /F`；CLI 用 `signal.NotifyContext` 并把 `summary` 打出来；GUI 补 `POST /api/cancel` |
| CORE-03 | P1 | `internal/backend/errors.go:47-71`、`:129-135`；`internal/backend/winget.go:483-506` | winget 把「装完需重启」0x8A150109 转成 **exit 0**（只打一行提示），而 `wrapExit` 只在非零退出码上工作 → 该包被报成普通成功 | 装一个 MSI 清单里声明了 reboot 返回码的包，安装器返回 3010 | 汇总写「成功 N」、`needsReboot` 永远是 0，界面不会出现"重启后生效"；随后复核还可能把它列为"报告成功但查不到" | 保留 `10A/10B` 的处理，另在成功路径上扫描输出里的本地化重启提示（zh-CN「重启电脑以完成安装。」/ en「Restart your PC to finish installation.」）→ `StatusNeedsReboot` |
| CORE-04 | P1 | `internal/engine/plan.go:151-185`（批量）；`internal/engine/engine.go:252-262`（逐包）；`internal/backend/winget_aliases.go:20-29` | plan 用后端批量已装集合，run 用逐包 `IsInstalled`，两套判定可以给出相反结论；Office 别名只作用于批量路径 | 清单含 `Microsoft.Office`（实际以 `ARP\Machine\…` 记录存在）；或批量清单里任何 winget 逐包查询失败的包 | 弹层说「已装，将跳过」，执行时照样重装（实测已复现，见下）；CLI 上还多付 ~200 秒的逐包探测 | `installOne` 复用 `BuildPlan` 已经取到的已装集合（把 lookup 传进去），别再单独探测；别名同时作用于两条路径 |
| CORE-05 | P1 | `internal/gui/plan.go:51-52` vs `internal/gui/gui.go:1373-1374` | `/api/plan` 用 `engine.New(...)` 后**不调 `SetBackends`**，`/api/run` 调了 → 两个接口对 `source: npm\|github` 的包使用不同后端 | 在软件库（`store.html`，会带 `sources=`）里对 npm/github 来源的软件点卸载/安装 | 卸载弹层写「另有 N 项未安装，将跳过 · 卸载不能撤销」，确认后它们真的被卸载（实测已复现）；只有这些包时直接 toast「都没有安装」 | 把 `eng.SetBackends(backend.ExtraBackends())` 提进一个 `newRunEngine(action)`，plan 与 run 都调它 |
| CORE-06 | P2 | `internal/backend/winget.go:99-104`；`internal/backend/homebrew.go:140-146`；`internal/backend/npm.go:48-50`、`:69-71`；`internal/cli/status.go:72-76` | 任何探测失败都被当成"未安装"：winget 的所有非零退出、brew 的所有非零退出、npm 的所有 error 都走这条；`status` 连批量探测失败都不打一行警告 | 断网/源更新失败时 `sis status`；`sis install --skip-existing`；`npm ls` 自身报错时 `/api/status` | 已装软件显示「未安装」→ 重装（失败）或误卸载；`sis status` 退出码仍 0，用户以为机器真的什么都没装 | 区分"退出码=找不到"与"探测本身失败"（`wingetEmptyResultCodes` 已有现成判据）；探测失败时返回 error，由调用方显示「状态未知」而不是「未安装」 |
| CORE-07 | P2 | `internal/backend/registry.go:30-39`；`internal/engine/engine.go:105-112`；`internal/tui/run.go:105-109` | `ExtraBackends()` 只登记检测通过的后端，`backendFor` 找不到就静默回落到默认后端（winget） | 全新机器上清单同时含 `node` 与 `source: npm` 的包（首次运行时 npm 还不存在）；或 TUI 里装 npm 包（TUI 根本没调 `SetBackends`） | npm 包被当成 winget 包去装，报「找不到与输入条件匹配的程序包」，用户看不出真正原因是 npm 还没装 | `backendFor` 命中 `source` 但后端未注册时返回明确错误（「npm 未检测到：先装 node」），不要回落；TUI 同样接 `SetBackends` |
| CORE-08 | P2 | `internal/backend/winget.go:643-649`；`internal/gui/gui.go:1285-1298` | `Upgrade` 直接 `runWinget` 返回裸 `*wingetExitError`，不走 `classifyWinget`；且用的是 `r.Context()` | 升级一个需要重启的包；或在升级过程中刷新页面 | 重启类返回码被算成失败，文案是十进制的 `winget exited with code 2316632329`；刷新页面会中断升级（与安装"关页面照跑"的承诺相反） | `Upgrade` 也过 `classifyWinget`；升级改用 `context.WithoutCancel(r.Context())`，与安装一致 |
| CORE-09 | P2 | `internal/gui/gui.go:1414`；`internal/cli/verify.go:38-43`；`internal/verify/verify.go:66-74` | 复核只用默认后端（winget/brew）查已装集合，不按包来源分流 | 用 `source: github`（或 npm）装一个包，装完看窗口的复核行 / CLI 的「复核」输出 | 报告「N 项报告成功但当前查不到」，实际装好了——复核这个"防止假成功"的功能自己产生假警报 | 复核时按 `r.Package.Source` 选后端（或直接复用 run 时那份已装集合） |
| CORE-10 | P2 | `internal/gui/manifest_add.go:97-99`（写，持 `manMu`）；`internal/gui/gui.go:311-312`、`:370-376`、`:1241-1245`（读，锁外） | `currentManifest()` 只返回指针，`.Packages` 字段在锁外被读，而 `handleManifestAdd` 在锁内改它 | 「添加软件」的同时另一个请求在 `/api/state`、`/api/status`、`/api/plan`（并发请求，不是理论场景） | 数据竞争：读到旧的/半更新的切片头，界面可能少显示或错位一行（**未实测**：本机无 gcc，`-race` 跑不了） | `currentManifest()` 返回切片副本（或让所有读者持 `RLock` 到读完为止） |
| CORE-11 | P2 | `internal/gui/gui.go:362-400`、`:404-408`；`internal/gui/manifest_add.go:97-99` | 已装状态缓存只按 `source` 做键，`manifest add` 追加包后不失效 | 添加一个本机已装的软件，然后 60 秒内切页/看列表 | 刚加的软件显示「未安装」，可以立刻再"安装"一遍；同时 `/api/plan` 走自己的探测，与列表状态不一致 | 加项后调 `invalidateStatusCache()`；或缓存键加上清单版本号 |
| CORE-12 | P3 | `internal/engine/engine.go:142-153`；`internal/ui/terminal.go:224-236`；`internal/ui/json.go:96-107` | `StatusOptionalFailed` 被累加进 `Skipped`，四类状态只有三个计数桶 | 清单里某个 `optional: true` 的包安装失败 | 汇总显示「跳过 1」，用户以为是主动跳过，实际是失败（只有进度行里的 ⚠ 能看出） | 加 `OptionalFailed` 计数并单独显示「可选失败 N」 |
| CORE-13 | P3 | `internal/manifest/manifest.go:57-68`；`internal/engine/plan.go:188-190` | `Dedupe` 按原始 ID 精确比较、且忽略 `source`；`pkgKey` 注释说"按后端隔离"，实现只 `return pkg.ID` | 清单里同时写 `Git.Git` 与 `git.git`；或同 ID 不同 `source` | 同一软件被装两次（winget 不区分大小写）；同 ID 不同来源的那条被静默丢掉 | `Dedupe` 用 `strings.ToLower` 做键、并把 `source` 纳入键；`pkgKey` 返回 `source+"\x00"+id` |
| CORE-14 | P3 | `internal/backend/github.go:51-62`、`:264-287` | `IsInstalled` 只看 `~/.local/bin/<name>` 文件是否存在；zip 解包在没有同名条目时取"根目录第一个文件" | 下载中断留下的半截文件；release 的 zip 根目录放的是 README/LICENSE | 半截文件被当成已安装（跳过）；或把 README 当成二进制装进去并 chmod 755 | 校验文件大小/可执行/版本标记；解包只接受同名条目，找不到就报错而不是猜 |
| CORE-15 | P3 | `internal/engine/engine.go:252`、`:265-272`、`:325-331`；`internal/cli/install.go:113-119`；`internal/cli/uninstall.go:77-83` | `Options.DryRun` 的引擎分支（一律返回 `StatusSuccess`、不做任何探测）在生产路径上不可达：两个 CLI 命令在 `--dry-run` 时提前 return，GUI 从不设 `DryRun` | 今天：无法触发。将来任何一处把 `--dry-run` 接进 `eng.Install` 就触发 | 死代码，且是个陷阱：一旦被接上，`--dry-run` 会输出「成功 N 项」而什么都没做 | 删掉引擎里的 `DryRun` 分支（dry-run 由 `BuildPlan` 承担），或在分支里 `return StatusSkipped` 并注明"仅计划" |
| CORE-16 | P3 | `internal/residue/remove.go:41-73` | 删除只校验路径是否在扫描根内、是否命中保护名单，不校验"该软件此刻仍未安装"，也没有删除前二次确认（`--purge` 直接删） | 扫描 → 用户用别的途径把软件装回来 → 再执行删除 | 删掉刚装回来的软件的配置目录（数据不可恢复）。**未实测**：需要在扫描与删除之间手工装软件 | 删除前对每个条目重新 `IsInstalled`，已重装的拒绝并说明原因 |

---

## 详情与证据

### CORE-01 子进程没有超时，`WaitDelay` 缺省 → 可能永久挂起（P0）

`execx.Command` 只是 `exec.CommandContext` 加了隐藏窗口，**没有任何超时、没有 `WaitDelay`**：

```go
// internal/execx/execx.go:18-22
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	return cmd
}
```

而 `winget` 的 stdout/stderr 被接到非 `*os.File` 的 writer 上（为了同时抓取整段输出和逐行进度），os/exec 因此自己建管道、起 goroutine 读：

```go
// internal/backend/winget.go:537-547
cmd := execx.Command(ctx, inv.ExecPath, inv.Args...)
stdout := newTeeWriter(inv.OnLine)
stderr := newTeeWriter(inv.OnLine)
cmd.Stdout = stdout
cmd.Stderr = stderr
err := cmd.Run()
```

Go 官方文档把这条路径的失败模式写得很明确（`GOROOT/src/os/exec/exec.go:299-301`）：

> If WaitDelay is zero (the default), I/O pipes will be read until EOF, which might not occur until orphaned subprocesses of the command have also closed their descriptors for the pipes.

**关键补充（很多人会以为加个 `WaitDelay` 就完了）**：Go 只在 context 带 Done 通道时才启动那个 watcher：

```go
// GOROOT/src/os/exec/exec.go:772
if (c.Cancel != nil || c.WaitDelay != 0) && c.ctx != nil && c.ctx.Done() != nil {
```

`context.Background()` 的 `Done()` 是 nil → `Cancel` 和 `WaitDelay` 双双失效。所以修法必须是"带 deadline 的 ctx + WaitDelay"，只加后者没有用。

实测（临时测试，已删）：构造一个由 detached 子进程继承 stdout 管道的 `cmd`，`execx.Command(context.Background(), ...)` 的 `cmd.Run()` **25 秒内没有返回**；对同一命令单独设 `WaitDelay = 300ms` 也没有返回（原因就是上面那行 `ctx.Done() != nil` 的守卫）。遗留的 `cmd.exe` 进程事后确认还在，符合"管道未关、EOF 不来"。

范围：**除 `winget Info()` 之外没有任何子进程调用有超时**——`InstalledSet`、`IsInstalled`、`Install`、`Uninstall`、`Outdated`、`Search`、`Upgrade`、`brew` 的全部调用、`npm` 的全部调用都没有。`winget Info()` 是唯一的例外（`winget_info.go:32` 的 30 秒）。

后果放大器在 GUI：

```go
// internal/gui/gui.go:1370-1393
s.mu.Lock()
defer s.mu.Unlock()
...
runCtx := context.WithoutCancel(r.Context())
summary, runErr = eng.Install(runCtx, filtered)
```

`mu` 在整个批量期间被占着，而 `runCtx` 永远不会被取消 → 一次卡住的 winget 会让窗口此后**所有**安装/卸载请求排队等这把锁，界面上看就是"点了没反应"。

另：`Install` 的参数里没有 `--disable-interactivity`（`winget.go:454-457`），而同文件的 `list`/`upgrade` 都有。少了它，某些包可能停在交互提示上，正好落进"没有超时"这条。

### CORE-02 取消杀不掉进程树；CLI 连取消都没有（P1）

`exec.CommandContext` 的取消动作是 `Process.Kill()`——只杀直接子进程，不碰进程树；`execx` 也没有设 `CREATE_NEW_PROCESS_GROUP`（`execx_windows.go:17-23` 只有 `HideWindow` + `CREATE_NO_WINDOW`），所以连"按组杀"的把手都没有。winget 安装时会拉起安装器子进程（msiexec / setup.exe），取消时这些会继续跑完。

CLI 更彻底——两条真正会改动机器的命令用的是 `context.Background()`：

```go
// internal/cli/install.go:102
ctx := context.Background()
// internal/cli/uninstall.go:66
ctx := context.Background()
```

全仓库只有 `internal/cli/gui.go:154,191` 用了 `signal.NotifyContext`。所以 `sis install` 中途 Ctrl+C = 进程直接消失：winget 变孤儿、没有 `summary`、没有"安装被取消"的日志（`engine.go:133` 那条 `logger.Warn("安装被取消")` 永远不会被执行到）。

GUI 侧：`routes()` 里没有 cancel 路由（`gui.go:135-189`），前端也没有取消按钮（`app.js` 里只有搜索的 abort）。因此"用户点取消"这件事今天不存在；关窗口/刷新时靠 `context.WithoutCancel` 让安装继续（这是有意的、注释也解释了原因），但代价是**没有任何途径停止一次批量**，只能等它跑完或杀进程。SSE 断开本身不泄漏：handler 会跑到底，写完的 `done` 事件丢弃而已。

### CORE-03 0x8A150109 永远到不了 `wrapExit`，重启被报成成功（P1）

仓库的 reboot 表数值是对的（与 `microsoft/winget-cli` 的 `AppInstallerErrors.h` 逐条一致）：

```go
// internal/backend/errors.go:47-53
codeRebootRequiredToFinish = -1978334967 // 0x8A150109
codeRebootRequiredForInstall = -1978334966 // 0x8A15010A
codeRebootInitiated = -1978334965 // 0x8A15010B
```

问题在于 **0x8A150109 不会以退出码形式出现**。winget 上游 `src/AppInstallerCLICore/Workflows/InstallFlow.cpp` 的 `ReportInstallerResult`：

```cpp
case APPINSTALLER_CLI_ERROR_INSTALL_REBOOT_REQUIRED_TO_FINISH:
    // REBOOT_REQUIRED_TO_FINISH is treated as a success since installation has completed but is pending a reboot.
    context.SetFlags(ContextFlag::RebootRequired);
    context.Reporter.Warn() << returnCode.Message << std::endl;
    terminationHR = S_OK;
```

它自己的 E2E 断言也是这么写的（`src/AppInstallerCLIE2ETests/ResumeCommand.cs`）：

```csharp
// REBOOT_REQUIRED_TO_FINISH is treated as a success.
Assert.That(result.ExitCode, Is.EqualTo(Constants.ErrorCode.S_OK));
Assert.That(result.StdOut, Does.Contain("Restart your PC to finish installation."));
```

于是：winget 退出码 0、`execWinget` 返回 `nil`、`installOne` 走到 `StatusSuccess`，`summary.NeedsReboot` 保持 0。CLI 的「需要重启才能生效」和窗口的「重启后生效」徽标（`terminal.go:231-250`、`app.js` 的 `d.needsReboot`）都永远不会出现。zh-CN 系统上那行提示是「重启电脑以完成安装。」（`Localization/Resources/zh-CN/winget.resw`）——**它在 stdout 里，被原样抓到了，只是成功路径没人看**。

`0x8A15010A`（需先重启再装）确实会以退出码返回（上游代码里 `terminationHR` 保持 FAILED），当前按"失败但下一步明确"处理是对的；`0x8A15010B` 也真会返回、也被正确归为 reboot；`3010/1641` 是 MSI 自己的码，经 winget 时已被折叠成它自己的 HRESULT，两条映射属于"不会命中但无害"的防御性代码——这三处不用改。

（本机不能装软件，故**未实测**；结论来自 winget 上游源码与它自己的 E2E 断言。）

### CORE-04 plan 与 run 用两套"是否已装"判定（P1）

plan 走批量：

```go
// internal/engine/plan.go:162-175
if provider, ok := be.(backend.InstalledSetProvider); ok {
	if set, err := provider.InstalledSet(ctx); err == nil {
		bulk[name] = set
	}
}
...
if set, ok := bulk[name]; ok {
	out[pkgKey(pkg)] = backend.IsInstalledIn(set, pkg.ID)
	continue
}
```

run 走逐包，而且**不**用批量结果：

```go
// internal/engine/engine.go:252-262
if e.opts.SkipExisting && !e.opts.DryRun {
	installed, err := be.IsInstalled(ctx, pkg.ID)
	if err == nil && installed {
		return Result{Package: pkg, Status: StatusSkipped, ...}
	}
}
```

两条路径的判定材料不同，于是可以相反。仓库自己的 `winget_aliases.go` 已经记录了一个真实受害者：

```go
// internal/backend/winget_aliases.go:5-17
// 典型例子是 Office：清单写 `Microsoft.Office`，而 `winget list` 里它是以
// `ARP\Machine\X64\O365ProPlusRetail - zh-cn` 这条 ARP 记录出现的，
// `winget list --id Microsoft.Office --exact` **winget 自己都匹配不到**。
```

`applyInstalledAliases` 只在 `InstalledSet`（`winget.go:140`）里被调用，逐包的 `IsInstalled` 拿不到别名 → **弹层说「已装，将跳过」，执行时 `IsInstalled` 说没装，于是重装一次并失败/重复安装**。

实测复现（临时测试，已删；用两个答案不同的假后端模拟"批量说有、逐包说没有"）：

```
plan action = skip (installed=true)
run status = success (skipped=0 succeeded=1)
CONFIRMED: plan promised skip, run installed anyway
```

顺带的性能后果：`plan.go:145-152` 的注释自己写着"逐包探测 53 个包约 200 秒"——plan 已经拿到了批量集合，`Install` 却把它丢掉重新探一遍。

### CORE-05 `/api/plan` 不注册 npm/github 后端 → 卸载弹层与实际相反（P1）

```go
// internal/gui/plan.go:51-52
eng := engine.New(s.opts.Backend, s.engineOptions(action))
plan, err := eng.BuildPlan(context.Background(), filtered, action)
```

```go
// internal/gui/gui.go:1373-1374
eng := engine.New(s.opts.Backend, s.engineOptions(action))
eng.SetBackends(backend.ExtraBackends())
```

`engine.backendFor` 找不到 source 对应的后端就回落默认后端：

```go
// internal/engine/engine.go:105-112
func (e *Engine) backendFor(pkg manifest.Package) backend.Backend {
	if e.backends != nil {
		if be, ok := e.backends[pkg.Source]; ok {
			return be
		}
	}
	return e.backend
}
```

所以 `/api/plan` 对 `source: npm|github` 的包是用 winget 的已装集合判断的，而 `/api/run` 用 npm/github 判断。前端确认弹层完全由 `/api/plan` 驱动（`app.js:904`、`:936`、`:951`）：

```js
sub: plan.skipped ? `另有 ${plan.skipped} 项未安装，将跳过 · 卸载不能撤销` : "卸载不能撤销",
```

实测复现（临时测试，已删；同一个引擎，只是加不加 `SetBackends`）：

```
plan without SetBackends: action=absent installed=false
plan with SetBackends:    action=uninstall installed=true
run (with SetBackends) status = success
CONFIRMED: plan said absent, run uninstalled it
```

安装方向同样错：npm 已装的包在弹层里被算进"将安装"，用户以为要重装。这正是 AGENTS.md「`/api/plan` 与 `/api/run` 必须构建同一份清单和选项」想防的事，只是这次漏在"后端集合"这一维上。

### CORE-06 探测失败被当成"未安装"（P2）

```go
// internal/backend/winget.go:97-104
out, err := w.runWinget(ctx, "list", "--id", id, "--exact", "--accept-source-agreements")
if err != nil {
	var exitErr *wingetExitError
	if errors.As(err, &exitErr) {
		return false, nil          // ← 任何非零退出 = 未安装
	}
	return false, fmt.Errorf("check installed status: %w", err)
}
```

`brew` 与 `npm` 是同一个模式（`homebrew.go:140-146`、`npm.go:48-50`）。能触发的情形包括：源更新失败/断网时 `winget list` 非零、winget 参数不被支持、`npm ls` 自身报错。`/api/status` 的批量路径失败还会静默回落：

```go
// internal/cli/status.go:72-76
if provider, ok := be.(backend.InstalledSetProvider); ok {
	if set, err := provider.InstalledSet(context.Background()); err == nil {
		bulkSet = set
	}
}
```

（`err != nil` 时既不记录也不提示，直接退到逐包探测，而逐包探测又把错误变成"未安装"。）仓库里已经有正确的判据 `isWingetEmptyResult`（退出码 0x8A150014/0x8A15002B + 英文兜底），只是 `IsInstalled` 没用它。

校准说明：npm 那条风险最低——实测 `npm ls -g --depth=0 --json <不存在>` 退出码 1、`<存在>` 退出码 0，路径本身是通的；它真正的坑在 `InstalledSet`：出错时返回**空集合 + nil error**（`npm.go:69-71`），于是"全部未安装"看起来像一次成功查询。

### CORE-07 未检测到 npm/github 时静默落到 winget（P2）

```go
// internal/backend/registry.go:30-39
func ExtraBackends() map[string]Backend {
	out := map[string]Backend{}
	if n := NewNpmBackend(); n.Detect() == nil { out["npm"] = n }
	if g := NewGithubBackend(); g.Detect() == nil { out["github"] = g }
	return out
}
```

`Detect()` 失败就整个后端消失，而 `backendFor` 的回落是静默的（见 CORE-05 的代码）。于是"清单里有 node + 一批 npm 工具"这个最典型的新机场景：engine 在开跑前就建好了后端表，此时 node 还没装 → npm 没被登记 → 那批 `source: npm` 的包全部交给 winget，报「找不到与输入条件匹配的程序包」。这既暴露了**没有依赖顺序**（node 必须在 npm 包之前装），也让错误信息完全指错了方向。

TUI 侧更彻底：`tui/run.go:105-109` 直接 `engine.New(...)`，从不 `SetBackends`，所以 TUI 里 npm/github 来源的包**永远**走默认后端。

### CORE-08 升级路径不分类退出码、且会随页面一起中断（P2）

```go
// internal/backend/winget.go:643-649
func (w *WingetBackend) Upgrade(ctx context.Context, id string) (*Output, error) {
	...
	return w.runWinget(ctx, "upgrade", "--id", id, "--exact", "--silent", ...)
}
```

对比 `Install`/`Uninstall`（`winget.go:462-463`、`:476-477`）都会过 `classifyWinget(out, err)`。`runWinget` 返回的是裸 `*wingetExitError`，其 `Error()` 是 `"winget exited with code %d"`——十进制、无 `explainCode`、`IsRebootRequired` 恒 false。

```go
// internal/gui/gui.go:1285-1298
_, err := up.Upgrade(r.Context(), id)      // ← 请求上下文，不是 WithoutCancel
if err != nil {
	if backend.IsRebootRequired(err) { ... }
	else { status = "failed"; errText = firstLine(err.Error()) ... }
}
```

于是：升级遇到 `0x8A15010B` 这类真会返回的重启码时被算作失败，窗口显示「winget exited with code 2316632329」（用户搜不到这个数）；刷新页面/关标签会把升级打断在半装状态——而同一页面上的安装明明承诺"页面只是订阅者"。

### CORE-09 复核只查默认后端，跨来源包必然误报（P2）

```go
// internal/gui/gui.go:1414
if rep, verr := verify.Installed(runCtx, s.opts.Backend, summary); verr == nil && rep != nil {
```

```go
// internal/verify/verify.go:66-74
for _, id := range succeeded {
	rep.Checked++
	if backend.IsInstalledIn(set, id) {
		rep.Confirmed++
		continue
	}
	rep.Suspicious = append(rep.Suspicious, id)
	logger.Warn("复核不一致：报告成功但未在系统中找到", "id", id)
}
```

`verify` 拿到的 `be` 是默认后端，而 `summary` 里混着 npm/github 装成功的包；这些包不在 winget 的已装集合里 → 一律 `Suspicious`。CLI 侧同样：`verifyAfterRun(ctx, be, summary, quiet)`（`cli/verify.go:38-43`）传的也是默认后端。这个功能的立意是"包管理器说装好了其实没装"，现在它会对**装好的**包报"报告成功但当前查不到"，窗口那句提示（`renderVerify`）会让用户去重装。

### CORE-10 `Manifest.Packages` 在锁外被读（P2，未实测）

写侧有锁：

```go
// internal/gui/manifest_add.go:97-99
s.manMu.Lock()
s.opts.Manifest.Packages = append(s.opts.Manifest.Packages, pkg)
s.manMu.Unlock()
```

读侧只保护了指针本身：

```go
// internal/gui/gui.go:106-110
func (s *server) currentManifest() *manifest.Manifest {
	s.manMu.RLock()
	defer s.manMu.RUnlock()
	return s.opts.Manifest        // ← 返回后锁就放了
}
```

之后 `pkgViews(m)`（`gui.go:312`）、`for _, p := range m.Packages`（`cachedInstalled`，`gui.go:370-376`）、`selectPackages`（`gui.go:1241-1245`）都在锁外读那个字段。这是对同一字段的并发读/写，`-race` 应该能抓到。

**未实测**：本机 `go test -race` 需要 cgo，而 `gcc` 不存在（`go: -race requires cgo` / `cgo: C compiler "gcc" not found`）。代码证据是"写有锁、读无锁"，不是竞态检测器的报告。

### CORE-11 状态缓存按数据源做键，加项不失效（P2）

```go
// internal/gui/gui.go:368-371
if s.statusCache != nil && s.statusSource == src && now.Sub(s.statusCacheAt) < statusCacheTTL {
	defer s.statusMu.Unlock()
	return s.statusCache
}
```

`src` 是清单来源字符串（文件路径 / `preset: 名字`）。`manifest add` 只改内存里的 `Packages`、不改 `Source`，也不调 `invalidateStatusCache`（只有 run 结束才调，`gui.go:1404`）。所以新加的包在 60 秒 TTL 内拿不到状态 → 界面按"未安装"渲染，用户可以直接对它再点一次安装；而同一时刻 `/api/plan` 是现算的，会给出相反答案。

### CORE-12 `OptionalFailed` 被计进 `Skipped`（P3）

```go
// internal/engine/engine.go:142-153
switch result.Status {
case StatusSuccess: summary.Succeeded++
case StatusSkipped: summary.Skipped++
case StatusOptionalFailed: summary.Skipped++   // ← 失败计入"跳过"
case StatusNeedsReboot: summary.NeedsReboot++
case StatusFailed: summary.Failed++
}
```

`terminal.go:228-236` 只渲染 `Succeeded/Skipped/NeedsReboot/Failed`，`json.go:96-107` 同样。状态机有 4 个非成功类别，汇总只有 3 个桶——`optional: true` 的包真失败时，用户看到的是"跳过 1"，而"跳过"在这套产品里的语义是"主动不动它"。

### CORE-13 去重与 `pkgKey` 的实现和注释不一致（P3）

```go
// internal/manifest/manifest.go:58-68
seen := make(map[string]bool, len(packages))
...
if seen[p.ID] { continue }
```

大小写敏感、忽略 `source`。而 `IsInstalledIn`（`backend.go:154-167`）专门做了大小写不敏感匹配，并注明 winget 把 `Calibre.Calibre` 报成 `calibre.calibre` —— 也就是"同一软件"的判定在去重处和匹配处不是同一套规则。清单里写 `Git.Git` + `git.git` 会走两条；写 `id: git` + `id: git, source: npm` 会静默丢掉第二条。

```go
// internal/engine/plan.go:187-190
// pkgKey keeps the same ID on two different backends from colliding.
func pkgKey(pkg manifest.Package) string {
	return pkg.ID        // ← 只返回 ID
}
```

注释承诺按后端隔离，实现没有。当前因为 `Dedupe` 先按 ID 折叠，这个冲突实际打不到（属于"注释比实现多做了事"），但两处一起改才安全。

### CORE-14 github 后端：只看文件在不在；zip 会猜（P3）

```go
// internal/backend/github.go:51-62
info, err := os.Stat(p)
if err != nil { return false, nil }
return !info.IsDir(), nil
```

```go
// internal/backend/github.go:271-286
var match *zip.File
for i := range r.File {
	f := r.File[i]
	name := filepath.Base(f.Name)
	if name == bin { match = r.File[i]; break }
	if match == nil && !strings.Contains(f.Name, "/") {   // ← 根目录第一个文件兜底
		match = r.File[i]
	}
}
```

下载中断留下的半截文件会被当成"已安装"直接跳过（下一次也不会修）；release 的 zip 若在根目录放 README/LICENSE，会把它们当二进制写进 `~/.local/bin` 并 `chmod 755`。

### CORE-15 `Options.DryRun` 的引擎分支不可达（P3）

```go
// internal/engine/engine.go:265-272
if e.opts.DryRun {
	logger.Debug("试运行", "id", pkg.ID)
	return Result{Package: pkg, Status: StatusSuccess, Duration: time.Since(pkgStart)}
}
```

而两个 CLI 命令在 dry-run 时提前 return、根本不调 `Install`/`Uninstall`：

```go
// internal/cli/install.go:113-119
if dryRun { ...; return nil }
// internal/cli/uninstall.go:77-83
if dryRun { ...; return nil }
```

GUI 的 `engineOptions`（`gui/settings.go:398-403`）也不设 `DryRun`。所以这段是死代码——但它是个陷阱：谁把 dry-run 接进引擎，就会得到"成功 N 项"且什么都没做的假汇总。回答任务里的问题：**`--dry-run` 与真实执行今天没有分叉**（dry-run 只走 `BuildPlan`，与真跑的计划同源），只是引擎里留了一段会撒谎的分支。

### CORE-16 残留删除缺"此刻仍未安装"的复核（P3）

```go
// internal/residue/remove.go:57-70
if reason := unsafeReason(abs, cleanRoots); reason != "" { ... refuse ... }
if _, statErr := os.Stat(abs); statErr != nil { ... failed ... }
if err := os.RemoveAll(abs); err != nil { ... failed ... }
```

路径安全（根内、非根本身、保护名单、不跟符号链接）做得很扎实，唯一的缺口是时间：`Scan` 与 `Remove` 之间用户可能已经把软件装回来了，此时删掉的是活数据。这是这套产品里唯一真正删用户数据的动作，值得加一道 `IsInstalled` 复核。**未实测**（需要在扫描和删除之间手工装一个软件）。

---

## 附：本次核对过但**不算缺陷**的点（避免重复审计）

- **`parseWingetList` / `wingetIDColumn` 的健壮性**：用本机真实输出（winget 1.30.320，zh-CN，251 行）实测，全部行都还原成功，包括中文表头（`名称 ID 版本 可用 源`）、ID 里带空格的 `ARP\Machine\X64\Steam App 384190`、名称溢出把 ID 挤进前一格的 `Microsoft Visual C++ 2008 … 9.0.30729.6161 Microsoft.VCRedist.2008.x64`（由 `wingetOverflowedID` 捞回）。CRLF 用 `TrimRight(raw, "\r")` 处理；BOM 不影响，因为列定位是找单元格等于 `id` 而不是取行首。
- **reboot 码数值**：`-1978334967 / -4966 / -4965` 与上游 `AppInstallerErrors.h` 的 `0x8A150109/10A/10B` 一致；`normalizeCode` 折叠无符号 HRESULT 的做法（`errors.go:141-145`）正确，`codeText` 高位为 1 时走十六进制也正确。
- **`isWingetEmptyResult`**：用退出码（0x8A150014 / 0x8A15002B）而不是本地化文案判"没有匹配项"，这是对的；文案兜底只是第二道。
- **SSE 断开不泄漏、不会重复执行**：前端在 `done` 与 `onerror` 里都 `es.close()`（`app.js:1030`、`:1069`），不会因 EventSource 自动重连而把整批安装再跑一遍；服务端 handler 会跑到底，没有 goroutine 泄漏（代价见 CORE-01/02）。
- **部分失败的汇总与退出码**：`Failed > 0` 才返回错误（`install.go:184-187`、`uninstall.go:119-121`），可选失败与需重启都不影响退出码，与产品文档一致。
