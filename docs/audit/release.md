# 发布 / 更新 / 桌面壳 审计（只读）

> 审计范围：`internal/update/*`、`internal/desktop/*`、`internal/gui/update_routes.go`、`.github/workflows/*`、`install.ps1`、`install.sh`、`build/assetpack/*`、`.gitignore`、`VERSION`。
> 基准：工作树 HEAD `bb839e7`，`VERSION = 0.5.0`，最近发布 tag `v0.5.0`。审计日期 2026-12-16（北京时间）。
> 结论性质：静态阅读 + 实机构建/测试 + 真实抓取 v0.5.0 发布页元数据。**没有 push、没有打 tag、没有发 release。**

---

## 0. 整体判断

`internal/update` 是这个仓库里质量最高的一块代码，方向对：下载走 `.part` → 全量落盘才改名；`SHA256SUMS` 缺失或条目缺失时**拒绝升级**而不是放行；`dev` 构建拒绝比较，防止本地构建被"升级"成旧版本；替换用 Windows 允许的"先改名再放入"两段 rename，失败回滚，并解释备份在哪。这部分不需要重写。

真正会把用户机器搞坏的地方不在 `Apply`，而在两端：

- **入口（首次安装）**：`install.ps1` / `install.sh` **完全不校验 SHA256SUMS**，而 `SIS_MIRROR` 允许把下载源换成任意第三方。发布里明明有校验文件，用户拿到手的第一步却是裸奔。
- **最后一公里（升级后怎么生效）**：桌面窗口里没有任何升级入口（`/api/update/apply` 前端没接）；而"关闭并重新打开"这句提示在桌面版不成立——关窗只是收进托盘，旧进程一直在跑。
- **子系统归属靠文件名猜**：`isDesktopBinary()` 只看文件名里有没有 `desktop`。`install.ps1` 实际会把 `sis-desktop-windows-amd64.exe` 装成 `sis.exe`（见 R2，已用真实资产顺序确认），于是下一次 `sis update` 会把它换成控制台版，桌面入口静默消失。
- **信任根**：`SHA256SUMS` 和二进制同源、无签名，没有任何 Authenticode / minisign / notary 环节。整条更新链的安全性等于"GitHub 账号没被攻破"。

### 0.1 以「完全可商用」为标准，还缺哪几块硬条件

**A. 代码能解决的（需要开发投入，不需要外部账号）**

1. 安装脚本校验校验和：`install.ps1` / `install.sh` 下载 `SHA256SUMS` 并逐个比对（含走 `SIS_MIRROR` 的路径），校验不过不落盘。→ 修 R1。
2. 安装脚本按**精确资产名**取二进制（`sis-windows-<arch>.exe` / `sis-desktop-windows-<arch>.exe`），并把桌面版与 `SwiftInstall.ico` 一起装好；或者落地架构文档 D4 的 v2（`sis.com` 控制台启动器 + `sis.exe` GUI），从根上消除"文件名决定子系统"的猜测。→ 修 R2、R8。
3. 桌面窗口内的升级闭环：设置页加「下载并安装」→ `POST /api/update/apply` → 完成后自动重启（关窗即退出，或给「立即重启」）。现在的关窗=收托盘与升级提示互相矛盾。→ 修 R3、R4。
4. 发布门禁：`release.yml` 在打包前跑 `go test ./...` + `go vet ./...` + `go test -race ./...` + `go test -tags gui ./internal/desktop/`，任一项红就不发布。→ 修 R6。
5. 供应链收紧：所有 `uses:` pin 到 commit SHA；`cgartlab/argus/...@main` 改为 tag/SHA；release 走 GitHub Environment（required reviewers）。→ 修 R7、R15。
6. 升级健康检查与回滚：新版本首次启动写"已启动"标记；连续启动失败（或启动即崩）时从 `.old-<ts>` 恢复，或提供 `sis repair`；两段 rename 之间的中断窗口用一个小助手进程（copy 自身 + `--swap` 参数）承担，避免"换自己"时被杀。→ 修 R9。

**B. 需要外部条件（证书 / 账号 / 钱），代码自己搞不定**

7. **Windows 代码签名证书**：Authenticode（OV 或 EV，EV / Azure Trusted Signing 可立即消除 SmartScreen 警告，OV 需累积信誉）。没有它，每个用户双击安装包都会看到"Windows 已保护你的电脑 → 更多信息 → 仍要运行"，企业采购侧基本走不通。**这是当前最大的单点商业阻塞。**
8. **Apple Developer Program（$99/年）+ Developer ID Application 证书 + `notarytool` 公证**：否则浏览器下载的 `.dmg`/`.pkg`/二进制被 Gatekeeper 拦成"无法验证开发者"。注意 `install.sh` 用 `curl` 下载的产物不带 quarantine 属性、能绕过这一关——**但这不能当成商用方案**，它只是"靠安装方式躲过检查"。
9. **更新元数据的独立签名密钥**：`SHA256SUMS` 用 minisign/GPG/cosign 签名、公钥内置进二进制。有了 7/8 之后也可以退化成"用 Authenticode 验新二进制"，但那要求 7 已落地。
10. **合规**：`LICENSE` 是 GPL-3.0（`LICENSE:1-2`，README 徽章同）。GPL 不禁止收费，但分发二进制时必须提供对应源码（或书面 offer），且不能加限制性条款。若要闭源商用，需要换许可——**这需要你拍板，不是代码问题**。

---

## 1. 缺陷清单（按严重度排序）

| ID | 严重度 | 位置 | 问题 | 后果 |
|---|---|---|---|---|
| R1 | P0 | `install.ps1:184-192`、`install.sh:114-131` | 两个安装脚本都不下载也不校验 `SHA256SUMS`；`SIS_MIRROR` 可把下载源换成任意 URL（`install.ps1:126-132`、`install.sh:87-96`） | 首次安装链路可被镜像/MITM 投毒，且用户无任何办法发现 |
| R2 | P0 | `install.ps1:51-92`、`update.go:217-231` | Tier 1/2 正则要求资产名含 tag（实际不含），全部落空；Tier 5 同时命中两个 exe，取第一个 = `sis-desktop-windows-amd64.exe`；随后 `isDesktopBinary()` 只看文件名，`sis.exe` 不含 `desktop` | Windows 用户装到的是 GUI 子系统二进制被改名成 `sis.exe`；下一次 `sis update` 把它换成控制台版，快捷方式从此只弹一屏帮助 |
| R3 | P1 | `gui/update_routes.go:36-38,75`、`gui/assets/settings.html:164-179`、`gui/assets/updates.js:444-480` | `/api/update/apply` 有实现，前端没有任何调用；设置页只有「检查新版本」 | 桌面用户无法在窗口里完成升级，提示语却指向"设置 → 更新里下载" |
| R4 | P1 | `desktop/run_gui.go:67-77`、`desktop/tray.go:48-56`、`cli/update.go:160`、`gui/update_routes.go:138` | 关窗=收托盘（`DisableQuitOnLastWindowClosed` + `closeToTray`），而升级提示是"关闭并重新打开" | 照提示操作旧进程永不退出，新版本永不生效；必须知道去托盘菜单「退出」 |
| R5 | P1 | `release.yml:146-161`、`update/apply.go:47-50`、`update/download.go:161-173` | 只有 `sha256sum`，`SHA256SUMS` 与二进制同源、无签名；无 Authenticode / notarize / minisign | 校验只防"下载损坏"，不防"发布被篡改"；仓库或发布账号被攻破 = 全量用户 RCE |
| R6 | P1 | `release.yml:43-127`、`ci.yml:36-52` | 发布流程不跑 `go test`/`go vet`/`-race`；CI 也没有 `go test -tags gui`，`desktop/icon_test.go` 从未在 CI 执行 | 打 tag 就能发布完全未测试的代码；gui 标签下的测试与桌面壳逻辑长期零覆盖 |
| R7 | P1 | `argus-review.yml:29`、`ci.yml:25,28,72`、`release.yml:45,51,118,137,156` | 第三方 action 引用 `cgartlab/argus/.github/actions/argus-review@main`（浮动分支）并持有 PR 写 token；其余 action 全部是可变 major tag | 上游分支被改写即可在 CI 里拿到写权限；tag 被移动同理 |
| R8 | P1 | `install.ps1:183-193`、`cli/shortcut.go:107-117` | 非 zip 分支只移动一个 exe，不装 `sis-desktop.exe`，也不装 `SwiftInstall.ico` | 若取到的是 CLI 版，`sis shortcut` 直接报"找不到带窗口的程序"，装完没有可点入口 |
| R9 | P1 | `update/replace.go:48-61`、`apply.go:92-101` | 先 `rename(target → .old-<ts>)`，再 `rename(new → target)`；两步之间进程被杀/断电 | 安装目录里没有 `sis.exe`，只有 `sis.exe.old-<ts>`；没有自动恢复，也没有 `sis repair`，程序"消失" |
| R10 | P2 | `gui/update_routes.go:10-13`、`cli/update.go:137` | `updateApplyMu` 只是进程内互斥 | 终端 `sis update` 与窗口升级并发时，后完成的一方可能把已被替换的程序 `restore` 回去 |
| R11 | P2 | `update.go:182-191`、`apply.go:75-76` | 下载目录 `%LOCALAPPDATA%\sis\updates` 里完整 exe 只覆盖不清理（只清 `.part`） | 每次升级留一份旧版本二进制（~15 MB），长期累积 |
| R12 | P2 | `desktop/run_gui.go:38-46`、`notify_windows.go:76-107` | 缺 WebView2 只弹框 + 打开下载页后 `return err` | 与架构文档 D8 承诺的"回退 `sis web`"不符；缺运行时的用户除了装 WebView2 没有别的路 |
| R13 | P2 | `cmd/sis/main.go:28-31`、`cli/gui.go:157-161` | GUI 模式下 panic 只写 `stderr.log`/`boot.log` 再 re-panic；`ReportFatal` 只覆盖 `desktop.Run` 返回的 error | 启动早期 panic（如 handler 构造、Wails 初始化）用户看到的是"闪一下就没了"，没有任何可见提示 |
| R14 | P2 | `release.yml:77-115` | 版本校验只针对 `${OUT}`（CLI 产物）；桌面 exe 只 `ls -l` 一下；`go version -m \| grep -q ... && echo` 在 `set -e` 下失败被吞 | 桌面产物可能带着错的 `main.Version` 发布（`sis update` 会误判版本） |
| R15 | P2 | `release.yml:18-19,26-31` | `build` job 继承顶层 `contents: write`（实际只需 `read`）；发布无 environment 审批、无 draft 保护 | 任一矩阵 leg 的脚本可写仓库；发布动作没有人工闸门 |
| R16 | P2 | `VERSION`、`ci.yml:104-112`、`release.yml:31` | 版本号只来自 tag，`VERSION` 文件不参与任何校验（当前仍是 0.5.0）；CI 的桌面二进制不带 `-X main.Version` | `VERSION` 与 tag 可任意漂移；CI 产物的 `sis version` 永远显示 `dev` |
| R17 | P2 | 仓库根目录、`internal/manifest/parser_test.go:36-141` | 根目录 11 个 `.exe`（已被 `*.exe` 忽略、未入库）+ 8 个 `test_manifest_*`（**已入库且被测试使用**） | exe 不会被 release 打包（上传用显式文件名，`sha256sum` 只作用于 `dist/`），但会污染工作树、误导手工打包；测试样本放根目录不符合 Go 惯例 |
| R18 | P3 | `update.go:246-264` | `pickExecutableAsset` 兜底按"名字里包含 os/arch 且以 `.exe` 结尾"匹配 | 可能选到 `sis-darwin-arm64.tar.gz` 之类，靠 magic 检查兜底后报"下载的不是可执行程序"，错误信息指向错误原因 |
| R19 | P3 | `desktop/single_windows.go:45-61,64-100` | 互斥体名固定为 `Local\SwiftInstall.SingleInstance`（不含安装路径）；`CreateMutexW` 失败时直接放行多开；激活靠窗口标题匹配 | 同一台机器装了两份（如 `%LOCALAPPDATA%` + scoop）时，第二个副本会去激活第一个副本的窗口（版本可能不同）；标题改动即失效 |
| R20 | P3 | `update/apply.go:34-50`、`AGENTS.md`「D4」 | 升级只替换"正在运行的那个" exe，不动同目录的兄弟二进制 | CLI 升级后 `sis-desktop.exe` 仍是旧版（反之亦然），两个二进制版本不一致；这与 D4 提到的"升级容易不同步"是同一个洞 |

---

## 2. 逐条详情

### R1（P0）安装脚本不校验校验和，且允许第三方镜像换源

- 位置：`install.ps1:184-192`（`Invoke-WebRequest -OutFile $tempPath` 后直接 `Move-Item`）、`install.ps1:145-178`（zip 分支同样没有校验）、`install.sh:114-131`（`download "$url" "$tmp"` 后直接 `chmod +x` + `mv`）。
- 事实：v0.5.0 发布里**确实有** `SHA256SUMS`，且包含全部 6 个产物（实抓，见 §3）。两个脚本都没有下载它。
- 事实：`SIS_MIRROR` 的实现是把镜像前缀拼到 GitHub 下载 URL 前面（`install.sh:94`、`install.ps1:130`），即**任何**提供 `/https://github.com/...` 转发的主机都能替换二进制内容。
- 后果：这是产品的第一接触面。镜像投毒、企业代理劫持、CDN 缓存污染，最终都是"用户装了一个签名未知的 exe"。而用户手里连一个可核对的期望值都没有。
- 建议：两个脚本都下载 `SHA256SUMS`（同样走 mirror），按 `<hex>  <name>` 解析出目标产物的摘要，`Get-FileHash -Algorithm SHA256` / `shasum -a 256` 比对，不一致立即 `die` 并打印期望值 vs 实际值。校验文件拿不到时的策略：**默认失败**（和 `apply.go:47-50` 的既有取舍保持一致），不要"没校验也照装"。

### R2（P0）install.ps1 取错资产 → GUI 二进制被装成 `sis.exe` → 升级后子系统被换掉

- 位置：`install.ps1:51-92`（6 层 fallback）、`install.ps1:138`（`$outputPath = sis.exe`）、`internal/update/update.go:217-231`。
- 已验证的机制：
  1. Tier 1/2 正则含 `${escapedTag}`，而发布资产名是 `sis-windows-amd64.exe`、`sis-desktop-windows-amd64.exe`——**名字里没有 tag**，所以 Tier 1、2、3 全部落空。
  2. Tier 5 `windows.*(amd64|x64)\.exe$` 同时命中两个 Windows 资产。
  3. 实抓 v0.5.0 的资产顺序为：`SHA256SUMS` → `sis-darwin-amd64` → `sis-darwin-arm64` → **`sis-desktop-windows-amd64.exe`** → `sis-linux-amd64` → `sis-windows-amd64.exe` → `SwiftInstall.ico`（见 §3）。`Select-Object -First 1` 取到的是**桌面版**。
  4. 它被 `Move-Item` 成 `%LOCALAPPDATA%\SwiftInstall\sis.exe`。安装后 `& sis.exe version` 有输出（GUI 子系统从控制台启动仍继承句柄），校验步骤看不出异常。
  5. 下一次 `sis update`：`isDesktopBinary("sis.exe")` 返回 false → 选择 `sis-windows-amd64.exe`（控制台版）→ 换掉。
  6. 快捷方式指向 `sis.exe`（`cli/shortcut.go:113-114`：`desktop.Available()` 为真时用自己）。换完之后双击快捷方式 → 控制台版 + 无参数 → `root.go:142-148` 走 `cmd.Help()` → 弹一个控制台窗口吐一屏帮助，**窗口版静默消失**。
- 后果：一次正常的自更新会把用户的桌面入口改成一个"看起来坏了"的控制台程序；用户不会知道原因。
- 建议：`install.ps1` 改成**按精确名**取资产（`sis-windows-$arch.exe`），并按固定名字同时安装 `sis.exe`（CLI）与 `sis-desktop.exe`（GUI）+ `SwiftInstall.ico`；`isDesktopBinary()` 不要靠文件名，改为在构建期写入一个明确的标记（例如 `main.Variant = "desktop"`，用 ldflags 注入并由 `update.Options` 读取），或落地 D4 v2 的 `sis.com` 启动器。

### R3（P1）桌面窗口里没有升级入口

- 位置：`internal/gui/update_routes.go:36-38`（注册）、`:75-139`（实现完整：串行、重复应用保护、错误原样回传）；前端 `gui/assets/updates.js:444-480` 只有 `GET /api/update-check`，`gui/assets/settings.html:164-179` 只有「检查新版本」按钮。
- 后果：GUI 是产品主形态，但它只能"告诉你"有新版本，升级必须回到终端敲 `sis update`。`update_routes.go:70-74` 的注释也承认按钮"尚未接线"。
- 附带风险：`/api/update/apply` 没有任何 Origin/Referer 校验，`sis web` 模式绑 `127.0.0.1` 随机端口（`cli/gui.go:74`），任意网页可以对它发跨源 POST——副作用是"把程序更新到官方最新版"，危害有限，但这是一个未鉴权的自我替换入口。
- 建议：设置页加「下载并安装」，`POST /api/update/apply`，成功后显示「立即重启」；同时给该路由加 `Origin`/`Sec-Fetch-Site` 校验（同源或 `none`），并要求一个页面内生成的 token。

### R4（P1）"关闭并重新打开"在桌面版不成立

- 位置：`desktop/run_gui.go:67-77`（`DisableQuitOnLastWindowClosed: true`）、`desktop/tray.go:48-56`（`WindowClosing` → `e.Cancel()` + `win.Hide()`）、提示语 `gui/update_routes.go:138`、`cli/update.go:160`。
- 后果：升级完成后照提示点关闭 → 窗口收起，进程还在跑旧版本；用户可能一直不知道没生效。托盘「退出」是唯一真退出路径（`tray.go:32-35`）。
- 建议：二选一——(a) 升级成功后托盘直接提示并提供「立即重启」（`app.Quit()` + `ShellExecuteW` 启动新 exe）；(b) 让关窗=退出（取消托盘常驻），提示语随之改为"重新打开"。现在的组合是两者都不满足。

### R5（P1）没有代码签名，校验和也没有签名

- 位置：`release.yml:146-161`（只有 `sha256sum * > SHA256SUMS`）、`update/apply.go:47-50`（无 `SHA256SUMS` 就拒绝，方向正确）、`update/download.go:161-173`（比对摘要）。
- 事实：仓库里没有任何 `signtool` / `codesign` / `notarytool` / `minisign` 引用（全仓库 grep 无命中）。
- 后果：
  - 更新链路：校验只能证明"下载完整"，不能证明"这是作者发布的"。攻击面 = GitHub 账号、release 权限、CI 里的 `GITHUB_TOKEN`（而 `argus-review.yml` 的第三方 `@main` action 也拿得到写 token，见 R7）。
  - 安装链路：Windows SmartScreen 对每个未签名的新 exe 都会拦一次；macOS Gatekeeper 对浏览器下载的产物直接拒绝。
- 建议：见 §0.1 的第 7–9 条。这一步**不能只靠代码**：需要证书与账号，属于"不可商用的硬阻塞"。

### R6（P1）发布流水线不跑测试，gui 标签的测试从不执行

- 位置：`release.yml:43-127` 全程只有 `go build`、`assetpack`、`go version -m`、`ls -l`、`upload-artifact`；`ci.yml:42-52` 是 `go test ./...`（无 `-race`）和 `go test -tags packedassets ./internal/gui/`。
- 事实：`internal/desktop/icon_test.go` 带 `//go:build gui && windows`，而 CI 从未执行 `go test -tags gui`，所以它**从来没有在 CI 里跑过**。`ci.yml:101-102` 只编译 `-tags gui`。
- 后果：tag push 可以发布完全未测试的代码；桌面壳与图标逻辑零 CI 覆盖；`CHANGELOG.md:205` 提到的 `go test -race` 只在本机跑过，没有门禁。
- 建议：`release.yml` 的 `release` job 加 `needs: [test]`，`test` job 跑 `go test ./...`、`go test -race ./...`、`go test -tags gui ./internal/desktop/`、`go test -tags "gui,packedassets" ./internal/gui/`；`ci.yml` 的 linux job 补 `-race` 与 gui 标签测试。

### R7（P1）第三方 action 走浮动分支，且持有写 token

- 位置：`argus-review.yml:29` `uses: cgartlab/argus/.github/actions/argus-review@main`；`ci.yml:25,28,72`、`release.yml:45,51,118,137,156` 全部是 major tag（`actions/checkout@v7`、`softprops/action-gh-release@v3` 等，均已确认真实存在，见 §3）。
- 后果：`@main` 指向的是一个由同组织仓库提供的 composite action，运行时拿到 `pull-requests: write` + `issues: write` 的 App token；该分支被改写即可在 PR 流程里执行任意代码。major tag 同理（tag 可被移动）。
- 建议：所有 `uses:` pin 到 40 位 commit SHA；`@main` 改成具体 tag 再 pin SHA；`permissions` 只保留必需项。

### R8（P1）非 zip 安装路径不装桌面版与图标

- 位置：`install.ps1:183-193`（只 `Move-Item $tempPath → $outputPath`）、对照 zip 分支 `:145-178`（会额外移动 `sis-desktop*.exe` 与 `*.ico`）；`cli/shortcut.go:107-117`。
- 后果：当前发布不带 zip，所以**实际走的永远是这条分支**。如果取到的是 CLI 版（取决于 R2 的匹配顺序），`sis shortcut` 抛"找不到带窗口的程序（sis-desktop.exe）"，装完没有入口；`AGENTS.md`「装完必须有入口」这条硬规则在这里失守。
- 建议：与 R2 一起修——非 zip 分支也把 `sis-desktop-windows-amd64.exe` 装成 `sis-desktop.exe`、把 `SwiftInstall.ico` 落到安装目录。

### R9（P1）两段 rename 之间的中断窗口

- 位置：`update/replace.go:48-61`。
- 后果：`rename(target → backup)` 成功、`rename(new → target)` 未执行（断电、任务管理器结束进程、AV 阻断）时，安装目录里只剩 `sis.exe.old-<ts>`。`cleanupLeftovers` 不会恢复它；下次启动无从谈起（exe 已不在）。备份文件名带时间戳，用户也不知道该找哪个。
- 建议：(a) 把换文件这一步交给一个独立的助手进程（复制自身 + `--swap <target> <new>`），主进程退出后再换，避开"换自己"；(b) 固定备份名 `sis.exe.old`，并在 `sis shortcut`/安装脚本里加一步"没有 sis.exe 但有 sis.exe.old* 就提示恢复"；(c) 提供 `sis repair`。

### R10（P2）跨进程升级无锁

- 位置：`gui/update_routes.go:10-13`（`updateApplyMu`，注释自己写明是进程内）；`cli/update.go:137`。
- 后果：终端里 `sis update --yes` 与窗口升级同时进行时，两边都拿到同一份备份名时间戳（秒级）和同一个 target，后完成的一方可能把已被替换的程序 restore 回去，产生"版本回退 + 双份 .old"。
- 建议：用跨进程锁（Windows 命名互斥体 / `flock`，或安装目录下的 `.update.lock`），并在备份名里加 PID。

### R11（P2）下载缓存不清理

- 位置：`update.go:182-191`（目录 = `%LOCALAPPDATA%\sis\updates`）、`apply.go:75-76`（`local` 落盘后只被 `stageFile` 读一次，之后不再引用）。
- 后果：每次升级留一份 15 MB 左右的 exe；长期升级的用户磁盘里堆满旧版本二进制（也是"旧版本被误运行"的隐患）。
- 建议：`stageFile` 成功后删除下载副本（校验已完成、副本已落在 target 同目录）；或启动时清理超过 7 天的下载文件。

### R12（P2）缺 WebView2 没有回退 `sis web`

- 位置：`desktop/run_gui.go:38-46`；检测 `notify_windows.go:76-107`（注册表 + 目录双路，合理）。
- 事实：`docs/ARCHITECTURE-DESKTOP.md:212-216`（D8）承诺"检测 → 弹框 → 退出"，并额外要求"自动回退到 `sis web`"。
- 后果：缺运行时的用户除了装 WebView2 没有别的路；文档与实现不一致。
- 建议：`askOpenURL` 返回"否"时不要直接失败，改为启动浏览器模式（`sis web`），并把"已回退到浏览器"写进日志。

### R13（P2）GUI 模式下 panic 没有用户可见反馈

- 位置：`cmd/sis/main.go:28-31`（`redirectStderr` + `defer bootlog.Catch()`）、`internal/bootlog/bootlog.go` 的 `Catch`（`Mark` 后 re-panic）、`cli/gui.go:157-161`（只有 `desktop.Run` 返回 error 才 `ReportFatal`）。
- 后果：panic 走的是"写日志 → 继续崩"，`ReportFatal` 完全没机会弹框。用户看到的就是 `AGENTS.md` 里描述过的那种"点了没反应"。
- 建议：`Catch` 里在 `Mark` 之后、re-panic 之前调用一个平台回调（Windows: `MessageBoxW`），把 panic 摘要 + 日志路径显示出来；注意避免在桌面版里重复弹框（用一个 `sync.Once`）。

### R14（P2）发布校验漏了桌面产物，且 ldflags 检查是软检查

- 位置：`release.yml:95-115`。`${OUT}` 只由 CLI 构建步骤写入（`:75`）；桌面 exe 只被 `ls -l`（`:93`）。
- 细节：`go version -m "./${OUT}" | grep -q -- "..." && echo ...` 在 `set -e` 下**不会**因为 grep 失败而中断（失败的命令不是 AND 列表的最后一项），所以"1) 嵌入的 ldflags 检查"实际上只在成功时打印一句话，失败时静默跳过，全靠第 2) 步的原生执行兜底。
- 建议：对 `sis-desktop-windows-amd64.exe` 也跑一次 `version`（或至少 `go version -m`）；把 grep 改成 `if ! grep -q ...; then exit 1; fi`。

### R15（P2）build job 权限过大，发布无人工闸门

- 位置：`release.yml:18-19`（顶层 `contents: write`）、`:26-31`（`build` job 未覆写 permissions）、`:129-161`（`release` job 直接 `action-gh-release`）。
- 后果：三个平台的构建脚本（含 `go run ./build/assetpack`、`git rev-parse`）都跑在有仓库写权限的 token 下；发布这一步没有 required reviewers，也没有 draft → 人工确认的中间态。
- 建议：顶层改 `contents: read`，只在 `release` job 给 `contents: write`；给 `release` job 绑 `environment: release`；先以 draft 创建，人工检查 `SHA256SUMS` 后再发布。

### R16（P2）版本注入与 `VERSION` 漂移

- 位置：`VERSION`（内容 `0.5.0`，未参与任何校验）、`ci.yml:104-112`（桌面二进制 `-ldflags "-s -w"`，没有 `-X main.Version`）、`release.yml:31`（版本只取 tag）。
- 后果：`VERSION` 与 tag 可任意不一致；CI 产物的 `sis version` 恒为 `dev`（这与 `main.go:13-19` 的"本地构建不谎报版本"一致，但会让 CI 冒烟测不到版本注入是否真的生效——`ci.yml:124-129` 只断言"有输出"）。
- 建议：release 里加一步 `test "$(cat VERSION)" = "${VERSION#v}"`；CI 的桌面构建也注入一个假版本号，并断言 `version` 输出包含它。

### R17（P2）仓库卫生：散落的 exe 与根目录测试样本

- 事实：根目录 11 个 `.exe`（`chk.exe`、`dw.exe`、`gv.exe`、`gui_sis.exe`、`sis_app.exe`、`sis_cli.exe`、`sis-test.exe`、`v_sis.exe`、`win.exe`、`_cli2.exe`、`_dbg.exe`，合计约 146 MB）。`git ls-files` 确认**它们没有被跟踪**（`.gitignore:47` 的 `*.exe` 生效），`git status` 也是干净的。
- 事实：8 个 `test_manifest_*` **已被跟踪**，且被 `internal/manifest/parser_test.go:36-141` 通过 `fixturePath()` 使用——它们不能删。
- 会不会被误打包：不会。`release.yml` 的 `upload-artifact` 用显式文件名（`:122-125`），`SHA256SUMS` 只对 `dist/` 执行（`:148-151`），根目录 exe 进不去。
- 建议：本地删掉这 11 个 exe（它们只是手工调试产物，135 MB 占位且容易让人误以为可以 `./sis.exe` 直接测）；把 `test_manifest_*` 移到 `internal/manifest/testdata/` 并同步 `fixturePath()` 与 `LESSONS.md:18` 的引用（需要一次会动 tracked 文件的 PR，请勿与其他改动混在一起）。

### R18（P3）兜底资产匹配过宽

- 位置：`update.go:246-264`。
- 后果：按"名字包含 os/arch"匹配会把 `sis-darwin-arm64.tar.gz` 之类选进来，随后被 `checkExecutable` 的 magic 检查拒绝，报"下载到的文件不是可执行程序（可能是错误页面或压缩包）"——用户读到的是错误结论。
- 建议：兜底只接受"以 `sis-` 开头、以平台可执行后缀结尾"的名字，并在错误里列出候选资产名。

### R19（P3）单实例互斥体的几个薄弱点

- 位置：`desktop/single_windows.go:45-61,64-100`。
- 评估：机制本身**有效**——`CreateMutexW` 返回 `ERROR_ALREADY_EXISTS` 即识别出已有实例，随后 `EnumWindows` 按标题找窗口、`ShowWindow(SW_SHOW)` + 最小化/还原 + `AttachThreadInput` + `FlashWindowEx` 兜底。`Local\` 前缀意味着**每个登录会话一个实例**，多用户同时登录时各开各的（这是对的）。但：
  - 互斥体名不含安装路径，装了两份副本时第二个副本会去激活第一个的窗口（版本可能不同）。
  - `CreateMutexW` 失败时直接 `return true` 放行多开（可接受，但会掩盖问题）。
  - 激活依赖窗口标题 `"SwiftInstall"`（`run_gui.go:90`），标题一旦改动或本地化，单实例退化成"新实例开一个然后直接退出"——用户看到"点了没反应"。
- 建议：互斥体名带安装目录哈希；激活改为"记录窗口句柄到共享内存/命名事件"而不是遍历标题。

### R20（P3）升级只替换正在运行的那个二进制

- 位置：`update/apply.go:34-50`、`update/update.go:196-231`。
- 后果：从桌面版执行 `sis update` 只更新 `sis-desktop.exe`；`sis.exe` 仍是旧版本。反之亦然。用户机器上并存两个不同版本的 sis。
- 建议：升级后检查同目录是否存在兄弟二进制，存在就一起替换（同一个 release 的对应资产），或至少在输出里明确提示"sis.exe 仍是 X，请一并升级"。

---

## 3. 验证记录（可复现）

```
# 构建与静态检查（本地，Windows/amd64，Go 1.25，GOPROXY=goproxy.cn）
go build ./...                                          → 0
go vet ./...                                            → 0
go vet -tags "gui,packedassets" ./...                   → 0
go run ./build/assetpack internal/gui/assets.zip         → 0
go build -tags "gui,packedassets" -trimpath \
  -ldflags "-s -w -H windowsgui -X main.Version=v0.5.0-audit" \
  -o %TEMP%\sis-desktop-audit.exe ./cmd/sis/            → 0，15.33 MB（CI 预算 25 MB，通过）
GOOS=linux go vet ./internal/desktop/                   → 0（notify_other.go 提供跨平台桩，无 CI 编译问题）
go test ./internal/update/ ./internal/desktop/ ./internal/cli/ → ok / ok / ok
```

```
# 真实发布元数据（v0.5.0，2026-12-16 抓取）
GET https://github.com/cgartlab/SwiftInstall/releases/download/v0.5.0/SHA256SUMS
  f3e4836c…  SwiftInstall.ico
  0eb9eb99…  sis-darwin-amd64
  1e57a21f…  sis-darwin-arm64
  f3487e62…  sis-desktop-windows-amd64.exe
  1063917d…  sis-linux-amd64
  aa799a6e…  sis-windows-amd64.exe
  → 6 个产物全覆盖，SHA256SUMS 本身未被签名

GET https://github.com/cgartlab/SwiftInstall/releases/expanded_assets/v0.5.0（资产返回顺序）
  SHA256SUMS → sis-darwin-amd64 → sis-darwin-arm64 → sis-desktop-windows-amd64.exe
  → sis-linux-amd64 → sis-windows-amd64.exe → SwiftInstall.ico
  → install.ps1 的 Tier 5 取第一个匹配 = sis-desktop-windows-amd64.exe（R2 的证据）

HEAD https://github.com/cgartlab/SwiftInstall/releases/download/v0.5.0/sis-windows-amd64.exe          → 200
HEAD https://github.com/cgartlab/SwiftInstall/releases/download/v0.5.0/sis-desktop-windows-amd64.exe → 200
```

```
# 工作流里引用的 action 全部真实存在（不是假 pin）
raw.githubusercontent.com/actions/checkout/v7/action.yml              → 200
raw.githubusercontent.com/actions/setup-go/v7/action.yml              → 200
raw.githubusercontent.com/actions/upload-artifact/v7/action.yml       → 200
raw.githubusercontent.com/actions/download-artifact/v8/action.yml     → 200
raw.githubusercontent.com/softprops/action-gh-release/v3/action.yml   → 200
raw.githubusercontent.com/actions/create-github-app-token/v1/action.yml → 200
```

```
# 仓库跟踪状态
git ls-files | grep '\.exe$'      → 空（11 个根目录 exe 均未入库）
git ls-files | grep test_manifest → 8 个，均被 internal/manifest/parser_test.go 使用
git status --short                → 干净
```

---

## 4. 明确没做 / 没验证的事

- 没有实际执行一次真实升级（那会替换本机正在运行的 `sis`），`Apply` 的运行时行为是**读代码 + 读测试**得出的（`apply_test.go`、`replace_test.go`、`download_test.go` 覆盖了失败回滚、`.part` 残留、摘要不符等路径）。
- 没有在真机上验证 SmartScreen / Gatekeeper 的拦截文案（未签名二进制，行为可预期，但没截图）。
- 没有确认 GitHub 仓库的 branch protection / required checks / environment 是否已配置（需要仓库管理员权限）。
- `docs/ARCHITECTURE-DESKTOP.md:45` 与 `AGENTS.md`「Desktop shell」中"尚未做托盘、单实例、自动更新"的描述已经过期（托盘与单实例都已实现）；本文按代码实际行为判定，未改这些文档。

---

## 5. 修复记录（R1 / R2 / R8）

修复范围：`install.ps1`、`install.sh`。`internal/update/*` 与 `.github/workflows/*` **未改动**。

R8 要求核对程序侧"找桌面二进制"的名字，核对结果：**程序侧本来就对，不需要改 Go 代码**，脚本向代码对齐。

- `internal/desktop/sibling_windows.go:16` — `siblingName = "sis-desktop.exe"`（`LaunchSibling` 用它拉起窗口版）。
- `internal/cli/shortcut.go:107,123` — 快捷方式目标找 `sis-desktop.exe`，图标找 `SwiftInstall.ico`。
- 因此两个脚本固定安装这三个名字：`sis.exe`、`sis-desktop.exe`、`SwiftInstall.ico`。**没有反过来改代码**。

### R1（P0）安装脚本校验 SHA256

改了什么：

- 两个脚本都先下载 `SHA256SUMS`（与二进制走**同一个** `SIS_MIRROR` 前缀函数），按 `<hex>  <filename>` 解析出目标资产的摘要，再下载二进制、比对摘要；不一致就打印「期望 / 实际」并中止。校验发生在 `mv` 之前，所以失败时安装目录**不会**被写脏。
- 拿不到 `SHA256SUMS`、或清单里没有该资产的条目 → 默认中止。这与 `internal/update/apply.go:47-50` 的既有取舍一致：宁可装不上，也不把"下载完整"当成"内容可信"。
- 显式逃生阀：`install.ps1` 用 `-SkipVerify` 或 `SIS_SKIP_VERIFY=1`；`install.sh` 用 `--skip-verify` 或 `SIS_SKIP_VERIFY=1`。跳过时打三段醒目警告（不会静默）。
- 解析器容忍：CRLF、空行、`#` 注释、`<hex> *<name>`（sha256sum binary 模式）、`<hex>\t<name>`、以及**文件名带空格**。实现上先认掉前 64 位十六进制，剩下的去掉前导空白与可选 `*` 才是文件名——不按空白切分后取最后一个字段，那样会把 `my file.exe` 截成 `file.exe`，校验永远对不上。
- 对应实现：`install.ps1` 的 `ConvertFrom-ChecksumText` / `Get-ChecksumMap` / `Assert-Checksum`；`install.sh` 的 `checksum_for` / `sha256_of` / `mirror_url`。

### R2（P0）按精确资产名取，不再模糊匹配

改了什么：

- 删掉六层正则 fallback，改为**精确名**：CLI = `sis-windows-$arch.exe`，桌面版 = `sis-desktop-windows-$arch.exe`，图标 = `SwiftInstall.ico`。`$arch` 由 `$env:PROCESSOR_ARCHITECTURE` 推出（AMD64 → amd64，ARM64 → arm64）。
- 精确名找不到 → 报错退出，**不退化成模糊匹配**。这正是不再出现"桌面版被改名成 sis.exe"的关键：旧脚本落到过宽的 `windows.*(amd64|x64)\.exe$`，而 GitHub 的资产返回顺序里桌面版排在 CLI 前面。
- 唯一保留的退一步：ARM64 机器上若该发布没有 arm64 构建（当前 release 矩阵只有 windows/amd64），显式退回 amd64 并打印「这个发布没有 Windows arm64 构建，改装 amd64 版」，不会静默替换资产。
- 装完后分别执行 `sis.exe version` 与 `sis-desktop.exe version`，并要求三个文件都在。GUI 子系统程序从控制台启动仍继承输出句柄，`version` 有输出才说明它不是坏文件；任何一项不通过都中止，不会留下"只有 CLI、没有入口"的安装。

### R8（P1）非 zip 分支也装桌面版与图标

改了什么：

- 三件套落盘收敛到 `Install-BinarySet`，**非 zip 分支与 zip 分支共用**，两条路径都保证安装目录里同时有 `sis.exe`、`sis-desktop.exe`、`SwiftInstall.ico`。当前发布不产出 zip，所以实际生效的是非 zip 分支。
- zip 分支只在发布里存在精确同名 `sis-windows-$arch.zip` 时才会走；zip 内没有 `.ico` 时从单独的同名 `SwiftInstall.ico` 资产补齐并单独校验；zip 内没有桌面版 → 报错中止（不能装完没有入口）。

### 验证（本地实跑，2026-12-16，Windows + Git Bash）

```powershell
# 1) 语法
[System.Management.Automation.Language.Parser]::ParseFile('install.ps1') → 0 个错误

# 2) 分支测试：从 install.ps1 用 AST 抽出函数定义（不执行脚本主体），
#    Invoke-RestMethod / Invoke-WebRequest 换成读本地文件，真二进制用仓库里的 sis.exe / sis_app.exe
14/14 通过：
  架构推导（AMD64/arm64/非法值）· 校验和解析（CRLF/空行/注释/*/空格/短哈希）·
  三件套正常安装（得到 sis.exe + sis-desktop.exe + SwiftInstall.ico）·
  篡改二进制 → 打印期望与实际且不落盘 · 发布里没有 SHA256SUMS → 中止 ·
  SIS_SKIP_VERIFY=1 与 -SkipVerify · 精确名缺失 → 中止（没有模糊兜底）·
  缺桌面版资产 → 中止 · 清单缺条目 → 中止 · zip 分支 · zip + 单独图标 ·
  镜像前缀覆盖 SHA256SUMS 与全部二进制 · 桌面版损坏（摘要正确但无法运行）→ 中止
```

```sh
# 3) shell 语法
bash -n install.sh                        → 0

# 4) install.sh 端到端：假的 uname/sw_vers/curl 让它走 macOS 分支，资产是本地文件
20/20 通过：
  正常安装并验证 version · 篡改 → 期望/实际 + 不落盘 · 无 SHA256SUMS → 中止 ·
  SIS_SKIP_VERIFY=1 · --skip-verify · 清单缺条目 → 中止 ·
  checksum_for 边界（空格名 / CRLF / binary * / 制表符 / 短哈希）
```

### 仍然存在的风险 / 没覆盖

- 没有在真机 macOS 上跑过（本机是 Windows，用 Git Bash + 假 `uname`/`sw_vers`/`curl` 模拟）；`shasum` / `openssl` 两条兜底分支没有真正执行（Git Bash 有 `sha256sum`，走的是那条）。
- 没有对真实 GitHub Release 跑一次完整安装（会下载真实产物并写 `%LOCALAPPDATA%` 或 `/usr/local/bin`），只验证到"网络调用换成读本地文件"这一层；资产名与 `release.yml:70,91,92` 的实际产物名逐字核对过。
- `sis shortcut` 的自动调用保持原样，但测试里没有执行（会写真实的开始菜单/桌面快捷方式）。
- `SHA256SUMS` 仍与二进制同源、无签名（R5 未修），镜像可以同时替换两者；本次校验只解决"传输损坏 / 镜像只换二进制"，不解决"发布本身被篡改"。
- 签名、SmartScreen、Gatekeeper 仍未处理（见 §0.1 B 组）。
- Windows on ARM 未在真机验证；arm64 资产当前不存在，实际会走 amd64 + x64 模拟。
- zip 分支按旧逻辑保留，但没有真实 zip 产物可测（当前发布不产出 zip）。
