# LESSONS — SwiftInstall

> 跨平台批量软件安装器：Go CLI `sis`（Cobra，flag-driven，无配置文件）逐步取代遗留 winget/brew 脚本；macOS（Homebrew，formula+cask）与 Windows（winget）双后端，按 OS 自动选择；release 矩阵发布 darwin/arm64·amd64、windows/amd64、linux/amd64。
> 本仓库从真实失误沉淀的「教训→规则」清单。**会话开始先全文阅读并遵循其中所有规则**；出现新失误按 §维护 追加。
> 权威依据：Anthropic Claude Code memory/best practices（<200 行、具体可验证、第二次犯同样错即写入）；社区 lessons.md 惯例（Boris Cherny，Anthropic）。
> 来源：本仓库 AGENTS.md 的 Gotchas + 已验证 fix 提交；预填为种子，后续由 Agent 在真实工作中增长。

## 维护
- **触发**：用户纠正 / Agent 自查到的失误 / 非显而易见的 gotcha。
- **格式**：`### <主题>` 下，每条 = 失误（具体场景）→ 规则（最小可执行指令），一行可验证。
- **只记项目特有、不可从代码推断的**；通用最佳实践不写；含糊措辞（"小心""注意"）删掉。
- **重复出现** → 升级进 `AGENTS.md` 硬规则；**月度审阅**裁剪过期项；目标 < 200 行。

## 清单解析

- 失误：按扩展名判定 manifest 格式（`.txt` 清单其实是 YAML）→ 规则：格式由内容决定，`manifest.ParseManifest` 嗅探 `packages:`/`settings:` 键；不要"修正"改名而不同步遗留脚本期望（见 AGENTS.md「Gotchas」）
- 失误：遗留安装器只解析 TXT，读不到 YAML 清单 → 规则：遗留脚本必须保持格式无关，同时接受 `- id:` 行与纯 TXT 列表（commit d401bc7；见 AGENTS.md「Gotchas」）
- 失误：重复 id 被当成两个独立包 → 规则：解析时折叠重复 ID；改解析器必须过根目录 `test_manifest_*.yaml` 回归样本（commit 0550216）

## 架构边界

- 失误：重新引入 config/mirror/proxy/log 子命令 → 规则：已作为死重删除，`sis` 是纯 flag-driven，无配置文件无持久化；无具体需求不要复活（见 AGENTS.md「Architecture」）
- 失误：把 `bin/` 预编译二进制当源码保留 → 规则：`bin/` 已删除（无源可溯），`.gitignore` 覆盖 `*.exe`；不要重新提交二进制（见 AGENTS.md「Gotchas」）
- 失误：DESIGN_ISSUES.md / TEST_REPORT.md 声称有 preflight/admin 检测 → 规则：实际不存在，唯一环境检查是 `backend.Detect()` 选择包管理器（winget / brew）；两份文档视为历史（见 AGENTS.md「Gotchas」）
- 失误：给 sis 加配置文件 → 规则：flags 优先于 manifest 设置，优先于内置默认值（`cmd.Flags().Changed`），没有 config 文件（见 AGENTS.md「Config precedence」）
- 失误：list/status 忽略 `--no-color` 与 `--format silent` → 规则：所有命令都要尊重输出开关（commit ca07283）

## CLI 契约

- 失误：所有失败都返回退出码 1，参数错、没装包管理器、部分失败全一样，脚本只能去解析中文输出 → 规则：码表固定为 0 成功 / 1 未归类失败 / 2 用法错误 / 3 环境缺失 / 4 部分失败 / 5 全部失败（`internal/cli/exit.go`）；新加的错误点用 `withCode`/`usageErrorf` 标注，`scripts/regression.sh` 断言码值。改退出码前先同步 README「退出码（脚本集成）」与 `docs/CLI_USAGE.md`。
- 失误：`sis residue --purge --format json` 在写完 JSON 之后直接 return，`--purge` 被静默丢弃——一个文件没删、退出码还是 0，而这是全套产品里唯一删用户数据的功能 → 规则：需要人工确认的动作与 `--format json|silent` 互斥，参数冲突直接报错，不要猜用户想要哪一个。
- 失误：`sis preset delete` 无确认无 `--yes`，`preset save` 同名静默覆盖（比 uninstall 还松）→ 规则：不可撤销的动作走 `askNo`（默认答案是「否」，误按回车不生效），非交互环境必须显式 `--yes`，并且操作前先确认目标真的存在（删不存在的名字不能以退出码 0 结束）。
- 失误：`toollist verify --format json` 把 tabwriter 表格打进 stdout、`toollist export --format json` 打中文提示、`version` 完全不看 `--format` → 规则：`--format json` 时 stdout 只允许一段合法 JSON，人看的提示走 stderr；每个命令都要显式处理 json / silent 两个分支。

## CI 与发布

- 失误：CI runner 名 / argus review label 写错 → 规则：核对 GitHub Actions 允许的 runner 名与 composite action label（commit 2887604、6425663）
- 失误：install.ps1 指向旧仓库名 → 规则：改名后同步 install 脚本的仓库 URL（commit 750126a）
- 失误：README / AGENTS.md / CLI_USAGE 与实际 CLI 脱节 → 规则：文档必须与真实 CLI 命令同步（commit cab23d7）
- 失误：CI 里 git 身份未配 + CRLF 损坏 → 规则：Actions 显式配 git identity 并处理行尾（commit 29683cf）
- 失误：构建产物与死配置文件入库 → 规则：清理 tracked 构建产物与死配置（commit d95abf3）
- 失误：假设 push 触发 CI 已覆盖 vet/测试 → 规则：`ci.yml` 在 `ubuntu-latest` 跑 `go build ./...` + `go vet ./...` + `go test ./...` + version/help 冒烟，`windows-latest` 只验证 winget 路径可编译；不要再写成 Windows-only（见 AGENTS.md「CI/CD」）
- 失误：默认 Go 模块代理 proxy.golang.org 在本环境超时导致 `go mod download` 卡死 → 规则：CI 与本地构建统一 `GOPROXY=https://goproxy.cn,direct`
- 失误：文档漏掉新命令 `tui` 或清单 `kind` 字段 → 规则：命令/清单字段变更时同步 README + `docs/CLI_USAGE.md`，必须包含 `sis tui` 与 `kind: formula|cask`
- 失误：跳过本地校验 → 规则：改 Go 代码后 `go build -o sis.exe ./cmd/sis/` + `go vet ./...` 双跑（见 AGENTS.md「Build」）
- 失误：`argus-review.yml` 在**每个** Dependabot PR 上恒红（`Input required and not supplied: app-id`）——Dependabot 触发的运行只能读 Dependabot secrets，读不到仓库普通密钥，`create-github-app-token` 直接失败，把真正的构建结果淹没 → 规则：凡依赖仓库 secrets 的 workflow，加 `if: github.event.pull_request.user.login != 'dependabot[bot]'` 跳过 Dependabot PR；若确需为其评审，则单独配置 Dependabot secrets
- 失误：打 tag 就能发布，`release.yml` 全程只有 `go build`，测试从未成为发布前置条件；`internal/desktop/icon_test.go` 带 `gui && windows` 标签，CI 里**从来没有**被执行过 → 规则：`release.yml` 必须有 `verify` job（vet + gofmt + test + test -race + packedassets），`release` 用 `needs: [build, verify]`；Windows leg 补 `go test ./...` 与 `go test -tags gui ./internal/desktop/`。
- 失误：`gofmt -l` 在 Windows 上把**每个**文件都报成未格式化，而 CI（Linux）是干净的——根因是 `core.autocrlf=true` 让工作区变成 CRLF，仓库又没有 `.gitattributes` → 规则：`.gitattributes` 固定 `* text=auto eol=lf`（`*.bat`/`*.cmd` 保持 CRLF）；判断格式问题前先看 `git ls-files --eol`。

## macOS / Homebrew

- 失误：macOS 清单用显示名/大写 token（如 `Visual-Studio-Code`）导致 `brew` 找不到包 → 规则：`macOS/packages.txt` 必须用真实小写 Homebrew token（`git`、`python@3.12`、`font-hack-nerd-font`）
- 失误：GUI 应用按 formula 安装失败 → 规则：GUI 应用在清单标 `kind: cask`；`kind` 留空时后端按 formula 优先、再 cask 自动探测
- 失误：发布只产出 Windows amd64 → 规则：release 矩阵覆盖 darwin/arm64、darwin/amd64、windows/amd64、linux/amd64，产物命名 `sis-<os>-<arch>[.exe]`，并校验 `sis version` 含 tag

- 失误：`sis mirror` 只把镜像写进 shell rc 和 `mirror.env`，而 `homebrew.go` 从不读它——从 Finder / 桌面图标 / 快捷方式启动时 rc 不会被 source，镜像对 sis 自己调起的 brew 完全无效 → 规则：给子进程用的配置必须从文件读一遍再注入环境（`mirror.EnvVars()`），不要依赖父 shell 的继承。合并环境变量走 `mergeEnv`：Windows 折叠大小写（环境变量不区分大小写），Unix 保留两套（大小写是两个变量）。

## GUI / 测试

- 失误：给只读 handler 批量加 GET 守卫时误伤了 `/api/preset`（它支持 POST 保存预设），且只跑了单测没跑全量，导致回归入库 → 规则：改 HTTP 方法校验前先确认该 handler 是否 GET+POST；提交前必须跑 `go test ./...`（不仅目标用例）。
- 失误：`/api/toollist/export` 用清单 id 直接拼 `Content-Disposition` 文件名 → 规则：输出文件名统一走 `safeFilename()` 净化（防头注入/路径字符）。
- 失误：本地 HTTP 服务只靠「端口随机、绑 127.0.0.1」当安全边界，任何网页都能用 `<img src="http://127.0.0.1:PORT/api/run?...">` 触发真实安装（实测：带 `Origin: https://evil.example` 的 `GET /api/run` 一路跑到 winget 报错为止）→ 规则：`internal/gui/guard.go` 统一校验 `Sec-Fetch-Site`、`Origin` 与 `Host`（挡 DNS rebinding），并补齐 CSP / nosniff / XFO；新增接口不许绕过这层。回归用例在 `internal/gui/guard_test.go`。
- 失误：`--lan` 把界面开到 0.0.0.0 却没有任何身份校验，同网段任何设备一条 GET 就能装任意包 → 规则：非回环地址默认只读（`isMutating` + `isLoopbackRemote`），远程写入必须显式 `--lan-write`。方便开关的默认值必须是「最安全」而不是「最顺手」。
- 失误：`POST /api/settings` 是整体覆盖语义，而主界面每次刷新列表都 POST 一次 `{selectedIds}`，于是用户刚选的主题、填的代理、改的重试次数被静默写回默认值（`confirmBeforeRun` 也被一起关掉，等于关掉了危险操作前的确认）→ 规则：设置类接口按「请求里出现的键」增量合并（`applySettingsPatch`），并补一条「只 POST selectedIds 后断言 theme/proxy 不变」的测试。
- 失误：确认弹层把 Enter 无条件当成「确认」，而危险操作默认焦点在「取消」上——两句话互相抵消，卸载框刚弹出按 Enter 就卸 → 规则：Enter 跟着焦点走（`settleConfirm(document.activeElement === $("cfOk"))`），只保留 Tab 焦点陷阱与 Esc；`test/browser/ui-check.mjs` 有对应用例。
- 失误：把后端返回的文本拼进 `innerHTML`（`cmdk.js` 的清单标题、`app.js` 的版本/更新时间、`index.html` 的命令面板）→ 规则：拼进 `innerHTML` 的每个外部值都过 `esc()`；命令面板这类「每页都加载」的脚本自己带一份 `esc`，不要指望 app.js 的全局函数。
- 失误：浏览器控制台检查把扩展（MetaMask 之类）的 `ObjectMultiplex` / `MaxListenersExceededWarning` 也当成页面错误，导致结论不可信 → 规则：`test/browser/console-check.mjs` 按调用栈 URL 过滤 `chrome-extension://`。
- 失误：同一个 `app.ico` 里按尺寸放了两套美术（<64px 纯色白齿轮、≥64px 液态金属），于是桌面图标取 48px、任务栏取 32px、exe 内嵌图标又是另一套——同一台机器上同时出现两个标志，用户报「图标不对、没更新」→ 规则：一个 .ico 只用一套美术（`docs/logo/makeicons.ps1` 的 app.ico 全档金属，favicon 例外：16px 标签页要对比度）。换图标后必须刷新 shell 缓存：`sis shortcut` 会跑 `ie4uinit.exe -show`，否则 .lnk 的图标路径没变，资源管理器继续显示旧图。

- 失误：设计规范里写着「正文对比度 ≥ 4.5:1」，但弱文字色 `--faint` / `--copper` 实测只有 2.66 / 3.45，还全用在 11–12px 的标签上；而且四个独立页面各自带一份内联调色板，早就和 `styles.css` 漂移了 → 规则：颜色 token 改完必须算一遍 WCAG 对比度（`internal/gui/contrast_test.go` 把关键配对钉住），独立页面的内联调色板要和主样式表对齐，旧的低对比度值不许再出现。

- 失误：取消安装时只 `Process.Kill()` 直接子进程，而 winget 会拉起 msiexec——用户点了取消，安装器还在后台跑；实测（Windows）取消后孙子进程仍活着 → 规则：取消一律按进程树杀（Windows `taskkill /T /F`，类 Unix 进程组 `kill(-pid)`，见 `execx.killProcessTree`）。`taskkill` 自己也是控制台程序，必须过 `hideWindow`，否则取消瞬间闪黑框。

- 失误：浏览器交互测试在同一个页面上重复运行时结果会翻转——列表行的「展开」是持久状态，第二次按 Enter 反而把它收起来了（实测 3 次红 1 次）→ 规则：`test/browser/ui-check.mjs` 每条用例开始前把页面恢复到已知状态（收起已展开的行、关掉残留弹层），断言必须可重复执行；不要用「等一下再读」掩盖状态残留。

## 编辑手法（Agent 自查）
- 事故（第 75 轮）：做 CLI 边界输入扫描时，我把 `sis uninstall -f Windows/software_list.txt --yes` 混进了只读测试里——我以为在测「参数错误时的退出码」，实际它是一条**真实的批量卸载**，`--yes` 跳过确认，在用户机器上删掉了 6 个软件（Git for Windows、VS Code、Windows Terminal、Platform Tools、Syncthing 等），跑了约 1 分钟才被我终止。→ 规则：**执行任何命令前先问「这条命令最坏会做什么」，而不是「我想验证什么」**。带 `--yes`/`--purge`/`install`/`uninstall`/`rm` 的命令一律不进测试脚本；要测退出码就用 `--dry-run` 或一个绝对不存在的目标。批量破坏性命令永远需要显式确认，哪怕只是为了看退出码。
- 失误：第 55 轮修好「没有 winget 时窗口打不开」和「失败白等 10 秒」就收工，第 58 轮才发现同一前提下搜索还会假装「没找到」——同一个失败模式（这台机器没有 winget）在启动层、引擎层、搜索层各有一处，我只修了前两处。→ 规则：修一个失败模式时，**沿着它的调用链把每一层都过一遍**（入口 → 引擎 → 各 API → 前端文案），一次改完；只修触发当下的那一处，下一轮还会在同一棵树上摘到同类果子。

- 失误：「界面不要渲染裸包 ID」这条修了四轮才修完——先修 sis list，下一轮才发现 status 和 preset，再下一轮才发现安装计划表与进度行。每轮只修眼前看到的那一处。→ 规则：修一类问题时**先用 grep 把同类位置全部列出来**（这里是 `pkg\.ID` / `\.ID` 出现在格式化输出里的地方），一次改完；找不到全貌就先列清单，不要改一处交一处。

- 失误：用 PowerShell 的 here-string（@'...'@）拼代码块时习惯性写 Substring(1) 去掉「开头的换行」——但 @' 后面紧跟的那一行本身就是内容的第一行，没有前导换行，于是被砍掉的是第一个字符（// 变成 /，- 变成空格），Go 直接语法错误。→ 规则：here-string 直接用，不要 Substring(1)；需要空行就在拼接处显式加。


- 失误：第 23 轮删掉主界面的内联命令面板后，`TestCommandPaletteEscapesImportedTitles` 红了，而我在同一条命令里看到 `TEST=1` 还是提交并推送了——测试红着进了远程。→ 规则：提交前那条 `go test ./...` 的退出码必须单独判断并显式打印（`TEST_EXIT=<code>` 加一句绿/红结论），不要在一长串输出里靠肉眼扫 `FAIL`；红了先修测试再提交，不要「先推、下一条再补」。



- 失误：在 PowerShell 里用 `'`n'`（单引号）拼换行——单引号里的反引号是字面量，于是往 app.js 里写进了两个字面字符 `` `n ``，页面直接 `SyntaxError: Unexpected identifier '$'`，列表整个渲染不出来 → 规则：拼换行一律用双引号 `` "`n" ``；改完 HTML/JS 立刻跑 `test/browser/console-check.mjs`，语法错误会当场现形，不要等到最后一起测。

- 失误：用 Node 脚本对 Go 源码做多行字符串替换，String.replace 静默不匹配、正则跨函数吞掉相邻声明，结果 icons.go 里 installedIcon 被拼成一整行重复片段、exesIn 被整段删掉，go build 才发现 → 规则：改 Go/HTML 源码优先用 edit 工具的精确字面量替换；必须用脚本时，先 assert(内容包含锚点)、改完立刻 gofmt + go build，并在替换前把「起止边界」用行号定位整段重写，不要用跨函数的正则。
- 失误：往 HTML 里插弹层时多写了一个 } 和一层多余 div，页面照样能渲染，只是多出一行字符且 div 不配平，靠肉眼很难发现 → 规则：改完 HTML 立刻数 div 开闭配平（[regex]::Matches）并用 CDP 读 document.body.innerText 确认没有游离字符。
- 失误：新增页面/脚本后没检查打包路径，-tags packedassets 用的是 zip 而不是目录，漏了文件只有发布版才 404 → 规则：新增 internal/gui/assets/ 下任何文件后，用打包构建逐个请求 /、新路由与新静态文件，确认 200 与 Content-Type。
- 失误：新增后端模块（settings.go）没写测试就报「完成」，覆盖率 0 → 规则：新增一个 internal/gui/*.go 文件必须同时交 _test.go，覆盖读-写-回退（文件缺失/损坏/非法值）与 HTTP 层，go tool cover 至少确认新函数不是 0%。
- 失误：第 116 轮测 `sis llm set` 的输入校验时，直接拿用户的**真实配置**当试验场——先用 `--base-url 不是网址 --api-key x --model m` 把 `%APPDATA%\sis\llm.json` 整个覆盖（base_url 与 model 全错），再用 `--api-key` 空值把 API key 清空两次。原始 key 只出现在 `llm show` 的脱敏输出里（`sk-mag…19c7`、62 字符），本地无备份、日志也脱敏，最后只能从 magpie 的 `~/.config/magpie/settings.json` 里按前缀+后缀+长度匹配找回。教训不是「怎么找回」，是**根本不该动它**。→ 规则：测任何会写用户配置的命令（`llm set/clear`、`preset save/delete`、`mirror apply/restore`、`shortcut`、`protocol`），一律先把配置目录隔离到临时目录（`t.Setenv("APPDATA", t.TempDir())` 或等价的独立 HOME）再跑；确实要在真实环境验证时只做只读操作（`show`/`list`/`--dry-run`）。在真实环境跑任何命令前后都要 `Get-FileHash` 比对配置文件，确认只读命令确实没写盘。
- 失误：第 119 轮测 `sis web --port` 的取值范围时，把 `0` 也列进用例——`--port 0` 是「让系统挑一个空闲端口」的合法值，于是那一条真的启动了服务并一直占着 18080，把
- 失误：第 136 轮给 share 页接 i18n，一个补丁里两条替换——`t(LIC_KEY[lic]||...)` 应用了、配套的 `const LIC_KEY={...}` 没插进去。页面照常渲染，`t("license.oss")` 返回值正确，`#dlBtn.disabled === false`，静态检查全过；真点「下载图片」才抛 `ReferenceError`，按钮什么都不做。四轮之后导出海报做视觉确认才发现 → 规则：**「元素在 + 没被禁用」证明不了「点了会执行」**。验证一个交互必须真的触发它并捕获异常，`test/browser/click-check.mjs` 就是干这个的（8 页 × 中英，点击全部安全控件）。
- 失误：同一个 LIC_KEY，事后加静态回归测试 `TestAssetConstantsAreDefined` 时两版都是空转的——第一版扫原始全文，被十六进制颜色、`<!DOCTYPE>`、注释里的 WCAG、字符串里的 `"POST"` 全打中；第二版改对了提取方式却仍抓不到，因为 `defined` 表是**跨文件全局**的，而 swap.html 里恰好也有一个同名 `LIC_KEY`。 → 规则：**JS 常量的作用域按「共享 .js 一条链 + 每个 HTML 内联脚本独立」建模**，别用一个全局表；写静态检查后必须做变异验证（删掉定义看它是否变红），否则你不知道它在不在工作。
- 失误：第 137 轮 `TEST_EXIT=1` 摆在输出里，我还是提交并推送了——与第 23 轮（见上）完全同一个错 → 规则：提交前把 `go test` 的退出码**单独打一行**判断，不要和 gofmt、浏览器检查的输出混在一条命令里靠眼睛扫。
整条命令挂到超时、留下后台任务。→ 规则：测会**启动长驻进程**的命令（`web` / `app` / `gui` / `tui` / `update` 的交互分支）时，用例里只放**会立刻被拒绝的输入**（非法值、越界值、缺参数），合法值一条都不要放；真要验证「能启动」，单独一条命令带超时和 `Stop-Process` 收尾，并在跑完后确认 `Get-Process sis` 为空。
