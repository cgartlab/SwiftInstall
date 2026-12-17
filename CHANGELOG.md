# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]


## [0.5.1] - 2026-12-17

### 新增

- **新图标：齿轮 + 液态金属材质**。标志从「书签」换成单一封闭形的齿轮：深色方圆底（squircle）+ 8 齿梯形齿齿轮，齿腹用五次平滑过渡（`smootherstep`，两端一二阶导为零），**C² 连续、无尖角**。材质按尺寸分层——256/128/64px 用液态金属（`@paper-design/shaders` 的 `LiquidMetal` 在 WebGL 里渲染，齿轮 PNG 当遮罩，所以**材质换、几何不换**），48/32/16px 用纯色白齿轮；依据是实测：金属的内部明暗在小尺寸会和轮廓抢注意力，32/16px 会糊成一块带洞的灰斑，纯色反而清楚。几何只有一个来源 `docs/logo/v3/masks.mjs`，各尺寸由 `docs/logo/makeicons.ps1` 拼进同一个 `.ico`。
- **顶部导航改用液态玻璃**。三层结构与 iOS 26 Liquid Glass 同构：半透明底 → `backdrop-filter` 模糊 → SVG 位移折射（`feTurbulence(fractalNoise) → feGaussianBlur → feDisplacementMap`）→ 内高光。`url()` 形式的滤镜在 `backdrop-filter` 里只有 Chromium 支持，所以用 `@supports (-webkit-app-region: inherit)` 包住，其它引擎静默降级为纯模糊；桌面版跑 WebView2（Chromium），能吃到真折射。折射强度 `scale=10`，刻意压到几乎察觉不到——强到能看见就从材质变成了特效。**玻璃只用在这一处**（唯一有内容从下面滚过的表面），其余面板保持实心。

### 变更

- 落地页 favicon 改为直接引用 `docs/logo/app.ico` / `apple-touch-icon.png`，不再内联 SVG——形状只有一个来源，避免两处各自漂移。
- 设计系统补「七、图标与材质」：图标的分层规则、液态金属的渲染管线、玻璃的三层结构与降级规则、以及「改材质不改几何」的硬纪律。

### 修复

- **图标一张都不显示（冷启动）**。两个问题叠在一起：① 批量接口被少数需要联网解析的图标拖住——缓存命中一条只要 42ms，53 条整批要 **19.7 秒**；② 客户端拿到结果后按 `isConnected` 判断要不要贴图，而这 19.7 秒里列表已被 `/api/status` 的重绘换掉元素，于是**整批结果全被丢弃**。实测改前 `imgs=0 / mono=53`（53 行全是字母块），改后 `imgs=52 / mono=26`。现在批量接口单条 800ms 上限（超时退回逐个 `/api/icon`，那条路径有 7 天 HTTP 缓存），贴图按包 id 去当前 DOM 里找元素，并挡住同一行重复贴图。
- **每次打开窗口图标像重新下载**。缓存只在内存里，关掉窗口再开又要重取。图标缓存落到 `localStorage`（key 带 `sis.iconCacheV`，设置页「清空图标缓存」会让旧缓存自然失效），并把「确认没有图标」也记下来，不再每次重问。连开三次实测 `mono = 26 / 18 / 13`（改前 53/53/53）。
- **macOS 安装全程没有进度**。`InstallOptions.OnLine` 引擎一直在传、winget 后端也接了，但 Homebrew 后端没接，`execBrew` 又用裸 `bytes.Buffer` 捕获输出。真机实测装一个包 5.3 秒中间一行都没有。现在 `brewInvocation` 带 `OnLine`，`execBrew` 改用 tee writer 并在结束时 flush；同一台 Mac 复验：0.62s / 0.98s / 3.46s 三条 `==>` 逐条出现，ESC 字节数为 0。
- **macOS 的「更新」整条不通**。Homebrew 后端既没有 `OutdatedDetailed`（列表只有包名，没有「当前 → 可用」），也没有 `Upgrader`（点升级回「当前后端不支持升级」）。补上 `brew outdated --json=v2` 解析与 `brew upgrade`；真机对账 49 条（45 formula + 4 cask）版本字段与 `brew` 输出逐条一致。同时给 Homebrew 补上 7 条编译期断言——winget 早有，Homebrew 一条都没有，这类「一个后端少实现一个能力」的问题现在会在 `go build` 就红。
- **macOS 体检认不出 brew 装的 GUI 应用**。`addBrewTokens` 只跑 `brew list`，而它默认只列 formula；cask（Chrome、VS Code、iTerm、Raycast 这些）必须 `brew list --cask`。后果是体检把所有 cask 应用当成「未安装」，推荐用户去装他早就有的软件。
- **winget 的更新列表缺当前版本**。`winget upgrade` 有两份解析器，第 42 轮修了取 ID 那份、取版本号那份没跟着修。真机 38 条里 3 条坏掉（VCRedist 的名称与版本挤进一格、Outlook 的「版本+可用+源」挤成一格）。改成从右往左剥（末尾永远是「源」列），两份解析器合并成一份；真机缺版本号 3/38 → **0/38**。
- **winget 安装与卸载对 ID 大小写敏感**。`--exact` 是大小写敏感的，而清单里的写法常和 winget 记的不一样（清单 `Filosottile.Mkcert`、winget `FiloSottile.mkcert`）。实测拿 3 个对照（清单写法 vs winget 写法）全部对不上，卸载日志里 8 个失败也是这一类：卸载报「找不到与输入条件匹配的已安装程序包」，安装报「找不到与输入条件匹配的包」——**这两个包在 Windows 上从来装不上**。失败时按 winget 自己记录的真实写法重试一次；`IsInstalled` 同步改成大小写不敏感，顺带修掉「查 `git` 被 `git-lfs` 命中」的子串误判（仓库里原本有一条测试专门记录这个已知缺陷）。
- **界面文案只对 Windows 成立**。商店页与主界面搜索开关写死「只搜 winget」（macOS 上是 brew）、设置页写死「随 Windows 的浅色/深色变化」、`sis shortcut` 的帮助写死「开始菜单与桌面快捷方式」（macOS 建的是 `~/Applications` 里的 `.app`）。全部改成按平台显示，Mac 真机复验五处渲染结果。
- **写入清单失败时的提示在撒谎**。`/api/manifest/add` 写失败时提示「原文件已备份为 xxx.bak」，但备份这一步本身也可能失败（没有写权限、磁盘满），那时 `.bak` 根本不存在。同时错误前缀重复成「写入清单失败：写入清单失败: …」。现在错误原样透出，提示改成如实说明「写入前会先备份；如果这一步也失败了，原文件没有被改动」。

  - **无障碍：8 个页面的 123 个问题项清零**。清单里 53 个复选框没有任何可访问名称（读屏器只念「复选框」），命令面板输入框和预设名称输入框只有 placeholder（placeholder 不是可靠的名称来源），品牌链接的文字被 CSS `display:none` 藏起来、图片 `alt` 又是空的。逐个补 `aria-label`，用 `Accessibility.getFullAXTree` 复测 8 页全 0。
  - **键盘用户不用再按 100 多次 Tab 才能安装**。Tab 顺序本身是对的（品牌 → 导航 → 工具 → 搜索 → 每行复选框 + 整行），但 53 个包每个占两个停靠点，而操作栏在列表**之后**——实测 40 次 Tab 内到不了「安装所选」。按 WCAG 2.4.1 加「跳到操作栏」跳转链接。踩过一个坑：`nav.js` 把导航插到 `body.firstChild`，跳转链接被挤到第二位，第一版实测第 1 个 Tab 停在品牌链接上、功能等于没用；改成插在 `.skip-link` 之后才生效。
  - **暗色主题下子页面文字基本看不见**。用 CDP 逐页量文本与其真实背景的对比度（亮/暗两套主题 × 7 个页面），第一遍有 **100 处不达 WCAG AA**，最差 **1.16:1**——浅色文字压在浅色卡片上。根因两层：5 个子页面各自硬编码了一套浅色调色板（`--card:#FBF8F1` 等），而 `styles.css` 的暗色块里没有这些名字；页面里的暗色覆盖又只写在 `@media (prefers-color-scheme)` 里，认系统设置、不认手动选的主题。把两套值都收进 `styles.css`，并补 `--on-accent` 的暗色值（白字配浅绿按钮只有 2.21:1）。复测 14 个「页面 × 主题」组合全部 0 处不达 AA。
  - **服务端出错被渲染成「空结果」**。用 CDP 的 `Fetch` 域拦截 `/api/state` 返回 500，界面显示的是「未识别 / 共 0 项 / 空列表」——和「清单本来就是空的」一模一样，没有任何提示。但错误处理代码本身写得很好（有「安装清单没加载出来 + 重试 + 打开系统自检」的空状态），只是它挂在 `catch` 上，而 5xx 的响应体是合法 JSON，`r.json()` 不抛。根因一句话：**没检查 `r.ok`**。全站 20 处 `.then(r => r.json())` 同病，最误导的三处是 `/api/status` 挂了显示「全都未安装」、`/api/outdated` 挂了显示「没有可更新」、`/api/search` 挂了显示「没搜到」。新增 `jsonOK(resp)` 非 2xx 抛出，改了 7 个关键调用点。
  - **`sis tui` 在非终端环境下永久挂住**。`sis tui < NUL`（管道、重定向、CI 都是这个形状）没有任何输出、没有提示、Ctrl+C 之外没有出路。安装/卸载早有「非交互必须显式 `--yes`」的守卫，TUI 漏了。修法分两层：CLI 层一进来就检查并 `usageErrorf`（退出码 2）；判据层不能用 `os.ModeCharDevice`——**Windows 上 `NUL` 也是字符设备**，第一版就是这么失败的，改用 `GetConsoleMode`（对 NUL 失败、对真控制台成功），拆成 `console_windows.go` / `console_other.go`。
  - **终端表格里的中文全部错列**。`text/tabwriter` 按 rune 数补齐，而中文占两列。实测三处：`sis guide --list` 表头箭头在第 18 列、数据行在第 17 列；`sis toollist list` 表头「标题」在第 24 列、数据行在第 46 列；`sis audit` 的「建议补充」表里 Bitwarden 那行比其余右移 3 列。抽 `formatDisplayTable`（用 `runewidth.StringWidth` 量显示宽度）替换全部 `tabwriter`；另外三处 `%-28s` / `%-30s` 也同病（`sis list` 的 ID 列按 rune 补齐时落在 **6 个不同位置**），改用 `padDisplay`。加 `TestNoTabwriterInCLI` 防止以后又用回标准库。
  - **父命令收到未知子命令静默退出 0**。实测 6 个父命令里 5 个：`sis preset 不是子命令` 返回 exit=0 并打印帮助。后果是 `sis preset sav work`（手滑少个 e）会让脚本以为保存成功。根因是 Cobra 对「没有 RunE 的父命令」遇到未知子命令时返回 `flag.ErrHelp`，而它被当成正常退出。新增 `parentRun` 当父命令的 RunE，5 个命令修好；`completion` 是 Cobra 自动生成的，改它要动四个能正常工作的 shell 生成器，留着并写进了注释。
  - **参数个数文案方向反了**。`sis preset show`（少给参数）被告知「参数太多：这个命令最多接受 1 个，给了 0 个」。Cobra 的 `ExactArgs` 两个方向都用同一句 `accepts N arg(s), received M`，而翻译层不分方向。现在比较两个数字，给少了说「缺少参数」。
  - **`--port 99999` 被当成运行时失败**。以前直接交给 `net.Listen`，拿到英文的 `listen tcp: address 99999: invalid port` 后按退出码 1 结束——脚本据此会以为「重试一下可能就好了」，其实该改命令。现在在 `guiOptionsFrom` 里先判范围，返回 `2` 并说明「端口范围是 1–65535」。
  - **`--format json` 的空列表输出 `null`**。`sis preset list --format json` 在没有任何预设时输出 `{"presets": null}`，脚本里 `j.presets.map(...)` 直接 TypeError。根因是 `preset.List` 用 `var names []string`，nil slice 序列化成 `null`；改成 `make(...)` 后是 `[]`。
  - **`sis llm set` 无参数也报「已保存」**，而且 `--base-url 不是网址` 会被原样写进配置、直到下次真调 AI 才抛看不懂的网络错误。现在三个 flag 一个都没改就拒绝（退出码 2），`--base-url` 要求能解析出 scheme + host 且只接受 http/https。
  - **多行错误消息打断日志的「一行一条」**。日志格式是行尾固定写一个换行，但消息与键值对的值都原样写出，于是「非交互环境下卸载需要 --yes」加两行说明在文件里变成三行、中间两行没有时间戳。实测 4896 行的日志里有 **63 行没有时间戳**——按时间戳前缀解析的工具会把它们丢掉，而那是错误说明的后半句。两处都先过 `oneLine()` 把换行转成字面的反斜杠 n。
  - **预设名的「写错了」和「不存在」回同一个 404**。`/api/preset?name=../../x` 与 `?name=no-such` 都是 404，客户端要分清两者只能去正则匹配中文报错文案。加 `preset.ErrInvalidName` 哨兵，两处 handler 用 `errors.Is` 分出 400 与 404。
  - **请求体没有上限**。`/api/llm` 与 `/api/preset` 用裸 `json.NewDecoder(r.Body)`，而库里其它四处都有 `http.MaxBytesReader`（图标 64KB、清单导入 8KB、加入清单 8KB、设置 32KB）。分别补 8KB / 256KB。
  - **`http.Server` 一个超时都没设**。`ReadHeaderTimeout` 默认 0 = 不限，Go 文档专门警告过这会被慢速请求拖住；回环模式下危害有限，但 `sis web --lan` 会把端口暴露到局域网。补 `ReadHeaderTimeout 10s` / `IdleTimeout 120s` / `MaxHeaderBytes 64KB`，**刻意不设 `WriteTimeout`**（SSE 流会跑几分钟，设了会把正在进行的安装掐断），并用测试锁住这一点。
  - **`sis residue --purge` 的保护名单漏了 macOS、Linux 与 `%PROGRAMDATA%`**。这是整套产品里唯一会真删用户数据的功能。实测本机 `%PROGRAMDATA%` 下 `Package Cache` 369 MB（Windows Installer 的原始安装包缓存，删了会导致已装程序无法修复/卸载）、`Microsoft` 1.3 GB、`USOShared` 82 MB，而保护名单里一个都没有。补 macOS（`library` / `caches` / `keychains` 等）、Linux（`.config` / `usr` / `etc` 等）与 Windows 系统目录（`microsoft` / `package cache` / `packages` / `usoshared` 等），并加对照组测试防止把口子收得过紧。
  - **清单 ID 带换行能把一条记录拆成两条**。纯文本清单是「一行一个 ID」，追加带换行的 ID 会写成两行、等于注入一个用户没点过的包；而纯文本分支写之前不重新解析验证，没有任何一层会拦住。现在在 `AppendPackage` 入口统一拒绝控制字符，并新增 `manifest.ErrInvalidPackage` 让提示按原因分岔（校验错误不该配「可能没有写权限或磁盘已满」）。
  - **反馈包 README 没说全里面有什么**。`environment.json` 里除了版本/系统/运行 id，还有 `logPath` 和 `args`——两者都含用户名和完整路径，而这个包是要发给别人的。先验证了那句安全承诺是真的（解开包查：完整 API key 不出现、`sk-` 片段 0 个、Bearer / password / ghp_ 各 0 处），然后把 README 改成如实说明，并给「不想分享路径」的人一条出路（删掉 `environment.json` 再发）。
  - **自更新下载地址不限定 GitHub 域名**。`browser_download_url` 从 API 响应里直接取来就用；一个被篡改的响应能把下载指向任意主机，而 `SHA256SUMS` 拦不住——校验文件也来自同一个响应。现在下载前校验地址是 https 且落在 GitHub 域名下，并对每一跳重定向做同样检查（GitHub 的 release 资产本来就会 302 到 `objects.githubusercontent.com`，那类放行）。
  - **清单里同 id 不同 source 的条目被静默丢弃**。解析阶段改为给出警告。
  - **`sis residue --purge` 之前的文案在撒谎**。表尾无条件写「SwiftInstall 不会删除任何文件」，而 `--purge` 紧接着就要删。
  - **「源里没有这个包」仍会白等重试**。新增 `backend.IsPermanent`，永久失败不再重试，用户不必白等 `RetryCount × RetryDelay` 秒。
## [0.5.0] - 2026-12-02

这是一个体验版本：把「按下去就跑」变成「先看清楚、跑得明白、跑完能验」，并给产品一个自己的窗口。

### 新增

- **桌面窗口**：`sis app` 用系统内核渲染（Windows WebView2 / macOS WKWebView / Linux WebKitGTK），**不打包浏览器**；`sis web` 保留浏览器模式，两者共用同一份 `http.Handler`，页面不可能不同步。窗口整包在 `gui` 构建标签之后，CLI 构建零 GUI 依赖、照常交叉编译。实测 Windows：CLI 9.02 MB、桌面版 14.52 MB、常驻内存约 44 MB。
- **安装计划**：`sis install --dry-run` 现在如实区分「将安装 N 项 / 跳过·已装 M 项」，并标出「重新安装」（覆盖已装副本）。此前 dry-run 对全部包一律打 ✓，卸载预览尤其危险。
- **决策确认**：交互式安装先给计划再询问；卸载要求输入「卸载」二字，不可撤销的操作不值得一个回车。非交互环境下卸载无 `--yes` 会**直接拒绝并退出码 1**。窗口里的「安装所选 / 卸载所选」同样先弹确认层并列出真实计划。
- **四类汇总**：成功 / 跳过 / **需重启** / 失败。winget 的重启 HRESULT（`0x8A150109`、`0x8A15010B`）与 Windows Installer 的 `3010` / `1641` 归为「成功但需重启」，单列一段并说明「重启后即完成，不需要重装」。
- **只重试失败**：跑完若有失败，可只重试这几项（最多两轮），不必整批重来。
- **流式进度**：安装时转发包管理器输出，按行切分（`\r` 与 `\n`）、剥离 ANSI、按包节流，只显示带信息的行。卡住时能看到「正在下载 47%」而不是一片空白。
- **装完复核**：跑完重新读取已装列表与本次成功项比对，把「报告成功但系统里查不到」的项单独列出。这是唯一无法从返回值看出来、却真实发生的情况。
- **运行日志**：每次运行写一份日志（分级、按大小轮转、每次进程一个 run id、凭据脱敏）。`sis logs` 查看、`--path` 取路径、`--bundle` 打包成反馈包；`sis doctor` 增加日志段，显示本次运行的错误数与文件位置。日志写入是 best-effort，失败不影响任何功能。
- **残留检查**：`sis residue` 按清单找出已卸载软件留下的数据目录并给出占用大小（实测查出 `Voidtools.Everything` 卸载后仍留 53.4 MB）。**只报告、不删除**——匹配依据只有目录名，批量安装器不该基于猜测删除另一个程序的数据。
- **装完有入口**：`sis shortcut` 创建开始菜单与桌面快捷方式（指向带窗口的二进制），`install.ps1` 装完自动调用。没有入口的软件，对不熟悉命令行的人来说等于没装。桌面用当前用户的桌面而不是公共桌面——写公共桌面要管理员权限，一个目录失败不该让另一个也失败。
- **单实例与前台激活**：已经在运行时再点快捷方式，把已有窗口叫到前台（`AttachThreadInput`、最小化-还原、任务栏闪烁三层兜底），而不是静默多开一个被挡在后面的窗口。
- **失败要看得见**：桌面版是 GUI 子系统程序，stdout/stderr 没有去处；窗口启动失败时写日志**并弹系统对话框**，而不是让用户对着屏幕等。
- **`sis residue --purge`**：默认仍然只报告，加 `--purge` 并输入「删除残留」四字才删；范围限制在扫描目录内部，受保护目录一律拒绝，非交互环境不动手。
- **品牌资产**：书签标志（手工切口）生成 `app.ico`（16–256 七档）、`favicon.ico`、`apple-touch-icon.png`，并通过 `rsrc_windows_amd64.syso` 嵌进 exe——快捷方式与任务栏不再是空白图标。
- **自绘滚动条**：细圆条、透明轨道，只在滚动时出现，停手 800ms 隐去。
- **`sis app` / `sis web` / `sis logs` / `sis residue`** 四个新命令，`sis gui` 保持兼容（有窗口开窗口，否则开浏览器）。

### 新增 · 界面与启动

- **全站统一导航**：此前每个页面各写一套入口——主界面靠左侧栏几个链接，子页面各自在顶部写「← 返回」，`/audit` 还有第二排带品牌名的导航。现在六个页面共用一条顶部导航（安装清单 / 软件库 / 环境体检 / 系统自检），当前页高亮；各页面自己的重复入口全部删掉，只留本页真正的工具。
- **真实软件图标**：清单里 53 个软件一度有 24 个只显示彩色字母块。现在三级来源——①开源图标库按包名取图并缓存；②**从本机已安装的程序里提取**（卸载表 `DisplayIcon` → 开始菜单 `.lnk` → 安装目录同名 exe，`HICON → GetDIBits → PNG`）；③仍找不到才回退字母块。命中从 29/53 提升到 44/53。提取结果做纯黑校验：PowerToys 的 `DisplayIcon` 指向安装包，曾取出一整块黑色，宁可回退也不显示黑方块。
- **软件库页面**（`/store`）：搜索框是整页最重的元素，输入即搜（winget / npm / GitHub），也支持按分类浏览精选清单；点「安装」走真实链路——计划 → 页面内确认层 → 流式进度 → 装完复核。
- **检查更新真的能更新**：以前点一下只弹一句「36 个软件有更新：7-Zip、Android…」，既没有版本号也不能升级。现在面板逐条显示**当前版本 → 可用版本**、是否在清单里，勾选后执行 `winget upgrade` 并复用安装那套进度。
- **搜索默认只查主后端**：三路并发本来就有，慢在 winget 自己一次搜索要 5–13 秒、还要等 npm / GitHub。默认只问主后端（Windows 上是 winget），需要找开发者工具时打开「也搜 npm / GitHub」；同一关键词 5 分钟内走进程内缓存。
- **「加入清单」真的写进文件**：以前界面上的「添加」只往内存数组 push 一条，关掉窗口就没了。现在 `POST /api/manifest/add` 只追加、不重排（保留注释与分组），写前备份 `.bak`，写后用真实解析器验证，解析不过就放弃写入；当前数据源是预设时拒绝并说明原因。
- **系统托盘**：关窗不再退出，而是收进托盘；托盘菜单有「打开」与「退出」，单击图标也能叫回窗口。配套修了「窗口收进托盘后再点快捷方式没反应」——此前只枚举可见窗口，隐藏的窗口永远找不到。
- **`sis://` 协议**：`sis protocol install` 在 HKCU 注册链接协议（不需要管理员），网页上的「导入这份清单」可直接唤起客户端；导入接口只允许 https、挡内网地址、限制 2 MB。
- **WebView2 缺失时说人话**：桌面窗口用系统自带的 WebView2 渲染，极少数机器上没有该运行时会启动失败；现在建窗口前先检测并弹框说明，给出微软官方下载页。
  - **设置页**（`/settings`）：此前所有可调项都埋在代码里，用户只能接受默认值。现在一页管完——外观（跟随系统 / 浅色 / 深色）、安装行为（已安装项怎么处理、失败重试次数与间隔、代理）、快捷键（五个动作逐个可录制）、路径与缓存（设置文件 / 当前清单 / 运行日志 / 图标缓存可复制，缓存可清空）、更新（启动时检查的开关 + 立即检查）、关于（版本 / 平台 / 恢复默认）。设置存在 `%APPDATA%\sis\gui.json`：`sis web` 每次端口都不同，localStorage 按来源隔离，换端口就丢，所以只能放服务端。
  - **深色主题**：按「纸与墨」重配的一套颜色，不是反色。主题由服务端写进 `<html data-theme>`，刷新时不会先亮后暗闪一下；系统深色与手动深色共用同一份令牌（测试会逐个属性比对，防止两处走散）。
  - **可改的快捷键**：命令面板、快捷键帮助、全选、聚焦搜索、重新检测状态都能改。改键时会检测冲突——同一组合已属于别的动作时问一句，然后把两个动作的键**互换**，而不是静默覆盖导致一个动作失效。帮助面板里显示的键位跟着配置走，不会变成假话。
  - **导航改成分段控件**：四个入口原来是一排裸文字，只有当前项有个浅框，既不成组也看不出可点。现在放进同一块浅底里成组出现，当前项浮起成卡片（纸色底 + 苔绿描边 + 柔和阴影），hover / active / 键盘焦点各有状态，深色模式单独调过。
  - **首页板块排序**：以前的顺序是清单文件里第一次出现的先后——那只是编辑历史，「未分类」顶在最前、「游戏」排在「工具」前面。现在按工具 → 开发 → 设计 → 知识 → 社交 → AI → 游戏 → 未分类（沉底）排，分组内**待安装的排前面**，板块标题从「13 项」改成「4 待安装 · 共 19 项」。
  - **检查更新的批量选择**：原来只有一排勾选框，没有全选、不知道选了几个、也没法只在清单内或清单外里挑。现在按批量选择的通行规范补齐：表头三态勾选框（空 / 半选 / 全选，**半选时点击变全选**）、把数字说出来（「全选 37」「已选 21 / 共 37」）、全部 / 清单内 / 清单外三个筛选会改变可选范围并实时更新计数、反选与清空、Shift+点击选区间、键盘 `A` 全选 `I` 反选、主按钮显示「更新 N 项」、确认层说明「其中 16 项不在你的清单里」。主界面清单列表同步补上反选、清空与实时计数。
  - **命令面板补齐入口**：导航里已有的「软件库」「设置」此前不在命令面板里，键盘用户到不了这两页。
  - **真实图标不再套框**：官方图标本身带形状与配色，外面再套圆角底板 + 边框等于给每个图标又加了一层卡片。现在直接贴原图，只有拿不到图标时的字母占位才保留色块。本机提取到单色低配图（黑方块）时，先让「按名搜图标库」试一次彩色官方图。

### 修复
- **首屏看不到底部操作栏**：导航给 body 让出 56px 内边距，而 `.app` 仍用 `height:100vh`，在 808px 高的窗口里「安装所选 / 卸载所选」整条被顶到视口外，必须滚动整页才出现。改用 `calc(100dvh - var(--nav-h))`。
- **深色主题对主界面无效**：七个页面都注入了 `<html data-theme>`，只有首页没有——首页由 `http.FileServer` 直接返回，绕过了主题注入。现在首页也走统一的 `serve()`。
- **软件库「开始安装」点了没反应**：确认层之后 `pgRenderItems` 引用了一个不在作用域里的变量，抛 `ReferenceError`，进度层永远不出现——整条安装路径不可用。
- **检查更新弹层不是真模态**：Tab 能跑到弹层背后的导航，背后清单还能被空格勾选；`?` 还能在弹层上再叠一层帮助。现在打开时给背景加 `inert` 并做焦点陷阱，全局快捷键在弹层打开时不响应。
- **Shift 区间选择的末端行显示未勾**：`preventDefault()` 回滚了浏览器刚勾上的那一行，计数比可见勾选多一个。
- **快捷键录制能把 Tab 存成「全选」**：回主界面按一次 Tab 就勾上全部软件。录制器现在忽略 Tab、输入法组合中的按键与浏览器给不出名字的键；同一组合已被占用时会问一句并**交换**，而不是静默覆盖。
- **设置页**：「已保存」提示在视口之外、数字输入框显示用户原值而非夹紧值、代理填错也照样保存、确认弹层没有焦点陷阱、四个控件没有可访问名称、开关旁恒写「开启」。
- **API key 明文进日志与反馈包**：`sis llm set --api-key xxx` 的整条命令行被写进日志，而 `sis logs --bundle` 会把日志打进反馈包（包里的 README 却写着已脱敏）。脱敏现在放在所有文本日志的唯一出口，并按参数名匹配——不是所有供应商的 key 都带 `sk-` 前缀。
- **`sis app --help` 一个字都不输出**、**`sis --preset app list` 被误判成开窗口**：桌面启动的重定向判定改成「子命令就是第一个参数」，且 `--help` 永不重定向。
- **`sis search --limit` 在 JSON 模式下失效**：`--limit 3` 照样返回 418 条，与表格模式不一致。
- **纯色图标当图标用**：本机提取出 122 字节的纯黑 32×32，浅色下是黑方块、深色下直接消失。低配图回退前先判「近纯色」，是就退回字母块。
- **软件库搜索无结果/失败时没有出路**：文案让用户「看下面的精选清单」，而精选清单此时是隐藏的。补「返回精选清单」按钮（并修掉按钮里写错的选择器）。
- **清单里 13 项没有分类**：「未分类」板块塞着 Git、Node.js、Windows Terminal、PowerShell、Python 等核心开发工具，用户会怀疑分类体系本身不可靠。现已全部归类。
- **「关于」只显示版本号**：无法判断手上的二进制对应哪次提交。现在显示 commit 与构建时间。

- **双击快捷方式「闪一下就没了」**：cobra 在 Windows 上有一条「老鼠陷阱」——检测到进程由资源管理器启动就打印提示并 `os.Exit(1)`。对命令行工具是善意提醒，对 GUI 程序却致命：双击快捷方式本来就是唯一入口。此前所有「启动成功」的自动化测试走的都是 `cmd` / PowerShell，父进程不是 explorer，所以一直没暴露。已在桌面构建与 `app` 启动时关闭该行为。
- **启动失败留下的线索**：新增 `boot.log`（main 第一行开始记录启动阶段）、panic 堆栈落盘、GUI 构建的 stderr 重定向到 `logs/stderr.log`。「闪退」从此有据可查，而不是只有一句「没反应」。
- **`/api/plan` 与 `/api/run` 不一致**：计划只按当前清单过滤，软件库里的软件返回 `total: 0`，而执行侧会合成条目——弹层承诺的与实际做的不一样。抽出共用逻辑。
- **搜索结果里的「已安装」在 Windows 上恒为空**：判定写死了 Homebrew 一个来源名，winget 命中永远标不出来。
- **已装匹配误报**：winget 的包 ID 与清单里的写法可能只差大小写（`Filosottile.Mkcert`、`Calibre.Calibre` 等），此前逐包探测与批量匹配都按大小写敏感处理，导致 **10 个已装包被报成未安装**——卸载会跳过它们、安装会重复装。现统一为大小写不敏感。
- **清单字段静默失效**：`settings:` 里写 `skipExisting`（camelCase）或拼错字段名，解析会通过且什么都不做，用户以为生效了。现在给出警告、拼写建议（大小写/下划线归一 + 编辑距离）与支持字段清单；值类型写错同样警告。保持宽松解析（多余字段不阻断），但绝不沉默。
- **`sis status` 提速**：Windows 后端此前逐包执行 `winget list --id`，53 个包实测 **199.6 秒**；改为一次 `winget list` 批量解析后 **1.5 秒**（125×），结果逐包 diff 零差异。
- **`sis status` 中文化**：`35 installed, 18 missing` 与 `+`/`-` 图标改为「已安装 35 项 · 未安装 18 项」与 ✓ / ○ / ?。
- **界面语言一致性**：TUI 的 `Installing` / `Done` / `succeeded` / `failed` / `pkgs` 与快捷键提示（`quit` / `select` …）、`sis list` 的 `Packages from` / `(optional)` / `Total` 全部中文化。
- **平台文案**：体检页三处写死的「你的 Mac」与分享文案里的「Mac 工具」改为平台中性，Windows 用户不再以为装错了版本。
- **窗口确认缺失**：点「安装所选 / 卸载所选」此前直接执行，按错一次代价很大。

- **`sis app` 拉起的窗口永远不显示**：`LaunchSibling` 用 `execx` 启动 GUI 子进程，而 `HideWindow` 对 GUI 子系统程序的效果是让主窗口以 `SW_HIDE` 创建——进程在、窗口也在，就是不显示。改用 `ShellExecuteW`。
- **自绘滚动条一直没生效**：`scrollbar-width` 是标准属性，Chromium 见到就把 `::-webkit-scrollbar` 整组规则忽略掉。回退包进 `@supports`。
- **`sis logs --path` 打印空行**：读日志的命令不初始化日志器，`logger.Path()` 返回空串，反馈包里 `logPath`/`runId` 全空。改为回退默认路径。
- **`sis audit` 的「可替换」恒为 0**：只做归一化全等比较，`Adobe Photoshop 2023` 匹配不上清单里的 `Adobe Photoshop`。加入版本号/发行版后缀的等价形式；`sis guide Photoshop` 这类简称也能查到。
- **Windows 上「检查更新」永远失败**：补 winget 的 `Outdated`（解析 `winget upgrade`），实测报出 36 个可升级项。
- **非交互安装会直接开装**：与卸载行为相反。统一为没有 `--yes` 就拒绝并退出码 1。
- **退出码不可读**：`-1978335212` → `0x8A150014`（与 winget 文档一致）。
- **英文报错外泄**：`unknown command` / `unknown flag` / `strconv.ParseInt` 全部翻成中文并给出下一步。
- **`/api/info` 对未知包返回假内容**：`name` 取成版本号的末段、其余全空。改为可读的派生名 + 「暂无这款软件的介绍」。
- **详情面板永久残留「加载中…」**；确认弹层与进度条目渲染裸包 ID（商店 ID 尤其不可读）；卸载弹层默认焦点在「确认卸载」上、有跳过项时「卸载不能撤销」被顶掉；空选时按钮禁用导致点了毫无反馈；删除预设后来源仍指向已删除的预设；分类标题仍是英文。
- **`/swap` 三张卡全叠在一起**（层级算反且 append 顺序颠倒），拖拽操作的是错误的卡；**`/share` 的「下载图片」必抛 TypeError**（局部变量遮蔽同名函数）；`/toollists` 的过滤框完全无效；`/audit` 在 Windows 上没有「复制安装命令」、图例「更新」后恒空白、结果页无法重新体检；`/health` 的「AI / LLM」恒绿勾且没有刷新按钮；五个子页面都没引 `styles.css`，滚动条自动隐藏从未生效；`favicon.ico` 全站 404。
- **清空图标缓存现在真能刷新**：`/api/icon` 响应带 7 天浏览器缓存，此前「清空图标缓存」只清了服务端磁盘，浏览器仍显示旧图——图标库更新了本地也拿不到。现在清空时把版本号写进 localStorage，三处图标 URL 都带上 `?v=<版本>`，版本一变浏览器缓存自然失效。
- **补 Android Platform Tools 图标**：它在图标库里叫 `android`，slug 推导推不出来，一直显示字母块。补别名后命中真图标，覆盖率 45/53 → 46/53。

### 内部

- `internal/gui` 收敛为 `NewHandler()`：窗口与浏览器共用；UI 资产支持 `go:embed` 目录与 `packedassets` zip 两种形态（160.9 KB → 65 KB）。
- 新增 `internal/desktop`（`gui` 标签）、`internal/log`、`internal/residue`、`engine.Plan` 与 `backend.RebootRequiredError`。
- CI 增加：`-tags packedassets` 下跑资产测试、Windows 上编译 `-tags gui` 并产出桌面二进制（**超过 25 MB 即失败**，意味着有浏览器内核被误打进来）。
- 新增回归测试：计划列必须对齐（含 CJK）、汇总四类齐全且零类别不打印、日志未知键必须警告、窗口确认层六个元素必须在位且默认隐藏、`/api/plan` 与 `/api/run` 同源。
## [0.4.1] - 2026-11-30

- **修复 Windows 体检/自检扫描**：`sis audit` / `sis doctor` 的已装应用扫描此前在 Windows 上恒为 0（只扫 macOS 路径 + `brew`）。现按平台扫描 `Program Files`、`Program Files (x86)`、`%LOCALAPPDATA%\Programs`，并由 `winget list` 补充包 ID 与显示名；`winget` 包 ID 参与已装匹配与平替推荐。`sis doctor` 在扫描到 0 时不再误报绿色 ✓，改为如实提示「结果不可信」。（实测：修复前 0，修复后识别数百个真实应用）
- **修复遗留 `.bat` 安装器**：`Windows/software_install.bat` 的 `winget install` 改用 `--id <id> --exact --silent --accept-*`（此前缺参数，可能模糊匹配装错包或交互挂起），并修正 `--id` 参数顺序；纯 TXT 兜底分支跳过 YAML 结构行；逐包统计成功/失败并以非零退出码如实汇报，不再无条件打印「已全部安装」。
- **测试**：为唯一 Windows 后端 `winget` 补 15 个单元测试（注入式 runner，不依赖真实 winget）；补 audit 的 Windows 目录扫描与 winget 表格解析测试，均可在任意 OS（含 CI 的 ubuntu）确定性运行。
- **文案与文档**：`sis toollist show` 报错「书单」→「软件清单」；`sis search` 帮助改为「当前后端」并注明 winget 暂不支持搜索；`docs/CLI_USAGE.md` 按操作系统说明默认清单；README 与 index.html 同步。
- **配置**：移除 `Windows/software_list.txt` 中硬编码的本机代理，改用注释引导 `--proxy` 或自行填入，避免他人误走后失效代理。
- **社区健康文件**：新增 `.editorconfig`、`.github/ISSUE_TEMPLATE/*`、`.github/dependabot.yml`、`CONTRIBUTING.md`。
- **发布基础设施**：`release.yml` 支持 `workflow_dispatch` 手动重跑/补发（输入已存在的 tag），发布时自动生成 `SHA256SUMS` 随产物一起上传（#29）。
- **依赖升级**：`cobra` 1.8.1 → 1.10.2；GitHub Actions：checkout → v7、setup-go → v7、upload-artifact → v7、download-artifact → v8、labeler → v7、action-gh-release → v3。

## [0.4.0] - 2026-11-16

- **平台感知软件清单**：内置清单新增 `platform: macos|windows` 标记；`sis toollist list/show/export/verify`、`sis audit`、`sis doctor`、GUI 的 `/api/toollists` / `/api/toollist` / 体检 / 自检 / ⌘K 命令面板全部按 `runtime.GOOS` 过滤，Windows 上不再出现任何 macOS 清单，手工构造 URL 也返回错误。新增 `windows-essentials` 清单（19 项，winget 包 ID 经 `winget search --exact` 核验），前端「设为安装清单」改用 `brew || winget` 安装 ID；前端不再硬编码 macOS 清单 id，体检页文案去掉 macOS 专属措辞。

- **空状态引导**：主界面区分「清单为空」（引导去软件清单挑选）与「过滤无匹配」，附 CTA 按钮，新手更易上手。

- **LLM 接口回归测试**：覆盖 `/api/llm` 保存后 GET 返回脱敏 key（绝不回显明文）、字段往返、非法 JSON→400。

- **列表行 hover 打磨**：hover 底色过渡 120ms；用 `@media (hover:hover)` 门控，触屏不出现粘滞 hover（保留 `:active` 按压反馈）。

- **⌘K 分组标题**：命令面板按「导航 / 动作」分组显示（最近使用仍置顶），信息层级更清晰。

- **端到端回归脚本**：新增 `scripts/regression.sh`（CLI 退出码矩阵 + GUI 路由/E2E，23 项，exit 0=全过）；本轮全线回归 `go test -race ./...` 全绿、脚本 23/23。

- **修正 + 交互**：修正上一轮误给 `/api/preset` 加 GET 守卫（POST 保存预设恢复可用，补全量测试通过）；`/swap` 松手未达阈值时回弹带轻微弹簧（cubic-bezier 过冲，reduced-motion 下不位移）。

- **只读 API 方法校验**：state/status/audit/explain/health/toollists/toollist/export/info/search/presets/preset/outdated 仅接受 GET，其它方法返回 405；导入等 POST 接口不受影响。补测试。

- **修帮助浮层穿透 + gg/G**：帮助/命令浮层打开时不再响应 `j/k/空格/Enter`（修复上轮引入的穿透）；新增 `gg` 回顶、`G` 到底，并写入快捷键卡片。

- **键盘快捷键帮助浮层**：主界面顶栏加 `?` 按钮，按 `?` 弹出快捷键卡片（j/k、空格、Enter、⌘K、Esc），`Esc`/点遮罩关闭。

- **导入/导出安全加固**：`/api/toollist/import` 校验清单 id 字符集（防注入/异常 key）；`/export` 文件名净化（`safeFilename`，防 Content-Disposition 头注入）。补测试。

- **`install`/`uninstall` 参数校验**：加 `cobra.NoArgs`，多余位置参数报错（之前被静默忽略，`sis install foo` 会误装整份清单）；补测试。

- **`--format` 校验**：非法值（如 `--format xml`）现在明确报错（exit 1），不再静默回退表格；补 CLI 测试。

- **⌘K 最近使用 + 容错测试**：命令面板把最近执行的命令置顶（内存态，重启即失，无持久化）；新增 preset 损坏文件容错回归测试（List 不崩、Load 报错）。

- **边界回归测试 + 行按压反馈**：新增 CRLF/BOM 清单解析、`/api/run` 参数校验回归测试；列表行加 `:active` 按压底色。

- **列表键盘导航**：主界面支持 `j/k` 上下选择行、`空格` 勾选、`Enter` 打开详情（输入框/命令面板/按钮聚焦时自动让路），选中行有绿底+左标高亮。

- **安全回归测试 + 顶栏现代化**：补 preset 路径穿越拒绝、清单导入→回读 回归测试；顶栏加镜面高光边并补 `prefers-reduced-transparency` 实心兜底。

- **更多命令尊重 `--format`**：`sis doctor`、`sis guide --list`、`sis llm show`、`sis mirror show` 支持 `json|silent`（之前忽略输出开关）。

- **修复/优化**：`sis toollist list/show/verify` 尊重 `--format`（json/silent，之前恒打印表格）；`sis status` 改用批量 `InstalledSet`（43 包 >20s → ~3s）。

- **UI 成功案例 + ⌘K 模糊排序**：新增 `docs/UI-CASES.md`（Raycast/Linear/Apple Liquid Glass 提炼）；`cmdk.js` 过滤升级为模糊排序（标题子串优先、子序列次之），命令面板加镜面高光边。

- **前端评审报告 + 二轮色值收敛**：新增 `docs/REVIEW-2026-11.md`（人工按 Argus 口径补做）；第二遍把 styles.css/audit 的 `#fff`、npm 品牌红、遮罩黑、品牌渐变绿收敛为 token；设计系统补充「暗色用 prefers-color-scheme」说明。

## [0.3.0] - 2026-11-05

### Added

- CI 门禁接入 `go vet ./...`（修 #27）。
- **体检与软件清单（`sis audit`）**：新增「首次启动体检」——扫描本机已装软件（`/Applications` + `brew list`），按可核验维度（授权、免费版范围、维护活跃度、隐私、可导出性）给出评价，并结合内置「只收免费/开源、免费版够用」的软件清单与平替表，输出「可替换 / 建议补充 / 已装且够用」；全程本地扫描、清单不外传。新增 `internal/toollist`（软件清单 + 平替目录，含内置 `mac-designers` 软件清单）与 `internal/audit`（扫描 + 名称归一匹配 + 报告）。
- **迁移指导（`sis guide` / Playbook）**：为平替条目新增「带版本日期与来源的迁移步骤」（数据保真度 + 分步 + 来源 URL）；`sis guide <软件>` 查看、`sis guide --list` 列出；GUI 体检报告「可替换」项可展开查看迁移指导。只给指导，不安装/卸载、不搬数据。
- **可分享的动态软件清单（`sis toollist`）**：`list` / `show` / `export`；`sis toollist export` 把软件清单导出为 YAML，别人 `sis audit --catalog <文件>` 一加载即按其机器呈现（软件清单是「活」的）。GUI 体检页提供「导出软件清单」下载（`/api/toollist/export`）。
- **新增内置软件清单「开发者」+ 多软件清单选择**：内置软件清单增至两份——`developers`（18 条，含 Postman→Bruno、TablePlus→DBeaver 迁移指导）与 `mac-designers`；`sis audit` / `sis guide` 支持 `--toollist <id>`；GUI 体检页可切换软件清单（`/api/toollists` + `?toollist=`），导出也随所选软件清单。
- **主 GUI 统一到《Cabinet of Equivalents》编辑风**：`styles.css` 调色板改为骨纸 / 铁墨 / 氧化绿 / 焦琥珀，标题改用中文衬线，主界面与体检页视觉一致（亮/暗两套）。
- **GUI 新增「软件清单」模块（`/toollists`）**：左栏为软件清单索引，右栏为图鉴式阅读——按分类列条目（含免费/开源标注、免费版够用说明与来源），平替条目可展开查看迁移指导；入口在主界面侧栏与体检页。接口 `/api/toollist?toollist=<id>`。
- **GUI 支持导入他人分享的软件清单**：`POST /api/toollist/import` 解析上传的 YAML，会话内保存并出现在清单列表，可直接浏览与体检（`/api/audit?toollist=<导入 id>`）。同时**面向用户的「书单」统一改为「软件清单」**，并为新手补充了浅显的引导文案（清单页/体检页/主界面/README）。
- **资料新鲜度**：按 `verified_at` 计算新鲜 / 较久 / 需复核（180 / 365 天阈值）；`sis toollist verify <id>` 逐项列出，体检报告与 GUI 对超期项标注「需复核」，`Report.stale_count` 汇总。
- **术语统一**：`booklist` 全部改为 `toollist`（包 `internal/toollist`、命令 `sis toollist`、接口 `/api/toollist(s)`、页面 `/toollists` 等）。
- **AI 补全长尾（`sis explain <软件>`）**：对不在人工清单里的软件，用已配置的 LLM 给出「它是什么 / 有无成熟免费或开源平替 / 迁移注意」，输出明确标注为 AI 生成、仅供参考。新增 `internal/advice`（可注入 `Chatter` 便于测试）。不配置 LLM 时友好提示 `sis llm set`。
- **新增第三份软件清单「内容创作者」**：`creators`（16 条：DaVinci Resolve / OBS / GIMP / Inkscape / Krita / darktable / Blender…），含 Premiere→DaVinci Resolve、Photoshop→GIMP、Illustrator→Inkscape 三条带日期与来源的迁移指导。
- **GUI 接入 AI**：新增 `/api/explain`，清单页（`/toollists`）提供「用 AI 查清单外软件 / 找免费平替」输入框与结果区；未配置 LLM 时返回友好提示，输出标注「AI 生成，仅供参考」。
- **交互层测试加固**：为 GUI 多个 handler（presets/preset/outdated/llm）补 httptest；为 CLI helper（`freshnessLabel`/`ageStr`/`joinURLs`）与 root 命令注册补单测；gui 覆盖率 10.6%→24.4%。
- **LLM 端到端测试（mock）**：新增本地 mock OpenAI 端点测试，覆盖 llm.Chat/Complete、advice.Explain、以及 GUI `/api/explain` 全链路（llm 覆盖率 0→46.7%）。
- **新增 `sis doctor` 自检命令**：一键检查包管理器、已装扫描、3 份软件清单的新鲜度汇总、LLM 配置，帮助用户自行诊断环境。
- **体检覆盖未收录应用**：`sis audit` 新增 `unmatched_count` / `unmatched_sample`——列出「已安装但不在软件清单中」的应用（最多 20 个示例），并在 CLI/GUI 提示可用 `sis explain` 走 AI 了解与找免费平替。
- **全产品回归 + JSON 清洁度**：全命令冒烟 25/25、GUI 路由 8/8 通过；`sis audit` 的 `replaces/adds/keeps` 空集输出由 `null` 改为 `[]`，方便脚本消费。
- **补充迁移指导**：`mac-designers` 新增 `Alfred → Raycast`、`Notion → Obsidian` 两条带数据保真与来源的迁移指导；该清单平替现 7 组且全部含指导。
- **新增第 4 份清单「Mac 新手上手」（`essentials`）**：14 条常用免费/开源工具，面向刚用 Mac 的新手，每条用大白话写明“为什么值得装”。内置清单增至 4 份、共 85 项。
- **官网落地页（index.html）刷新**：Hero、数据条、6 张特性卡改为「环境体检 / 精选软件清单 / 迁移指导 / AI 平替 / 一键安装 / 自检」，并**修正 macOS「即将推出」为真实 Homebrew 安装命令**。
- **落地页 CLI 段落同步**：命令卡从 5 条增至 14 条（含 gui/audit/toollist/guide/explain/doctor/search/preset/tui），底部 CTA 增加 macOS 安装命令。
- **路由集成测试**：把 GUI 路由抽出为 `server.routes()`，用 `httptest` 覆盖全部页面与接口（含 `/api/toollist/import` POST），gui 覆盖率 25.7%→31.6%。
- **清单页「设为安装清单」**：把一份软件清单保存为预设（`POST /api/preset?action=save`），随后到主界面一键安装——打通“浏览 → 安装”闭环（不自动执行）。gui 覆盖率 31.6%→37.9%。
- **GUI 维护视图（新鲜度）**：`/api/toollists` 返回每个清单的新鲜度计数（fresh/aging/stale），清单页侧栏显示“N 需复核”、顶部对超期项给出提示，强化“版本核验”的可视化。
- **交互设计方案 + 平替滑卡原型**：新增 `docs/INTERACTION-DESIGN.md`（2026 动效/渐进披露/两阶段漏斗调研 + 三个签名交互 Spec），并做出可点原型 `docs/prototype/swap-cards.html`（拖拽/键盘/翻面/撤销）与预览图。
- **`/swap` 逐条决策页（实际落地）**：从真实软件清单的平替生成“平替滑卡”（拖拽/键盘/翻面），结束可「把已换的存成安装清单」（复用预设）；清单页新增「逐条决策这些平替」入口。
- **交互设计 v2 + 对比原型**：`docs/INTERACTION-DESIGN.md` 补充竞品交互拆解（Setapp/CaskHub/Bundl/Ninite/Raycast Store）、Liquid Glass 与“三 Z 平面”规范、滑块无障碍规范；新增并排对比原型 `docs/prototype/compare.html`（文字维度默认并排，滑块仅用于截图前后对比）。
- **主界面 `⌘K` 命令面板**：键盘优先（Raycast 式）——体检 / 软件清单 / 逐条决策 / 过滤清单 / 检查更新 / 刷新，一个快捷键到位；顶栏加 ⌘K 入口。
- **体检 Scan→Report 形变**：扫描完成时扫描器轻缩淡出、报告统计卡错峰弹入（首次仪式，`prefers-reduced-motion` 降级）；体检报告顶部新增「逐条决策这些平替 →」直连 `/swap`。
- **⌘K 命令面板全站化**：抽出共享 `cmdk.js`（自注入样式与浮层），接入 `/audit`、`/toollists`、`/swap`，让键盘优先体验贯穿全站（导航/逐条决策/回顶/刷新）。
- **浅色主题视觉 QA**：对 `/swap` 平替滑卡做亮色快照验收（暖纸底/白卡/绿·琥珀标签、对比与层级成立），确认亮/暗两套一致。
- **亮色 QA 扩展到主界面**：主 GUI 外壳（侧栏/顶栏/列表/操作条）亮色快照验收通过（`docs/screenshots/gui-main-light.png`），令牌与层级在亮色下成立。
- **新增第 5 份清单「隐私与安全」（`privacy`）**：13 条（Firefox/LibreWolf/Signal/Thunderbird/OnionShare/KeePassXC/Cryptomator/VeraCrypt/LuLu 等），含 Chrome→Firefox、LastPass→KeePassXC 迁移指导。内置清单增至 5 份。
- **GUI 系统自检页 `/health`**：`/api/health` 汇集平台/包管理器/已装扫描/清单新鲜度/AI 配置，门面页一键查看（与 CLI `sis doctor` 对齐），支持“复制诊断 JSON”；主界面侧栏与 `⌘K` 均可进入。
- **清单浏览页过滤**：`/toollists` 顶部新增过滤框，按名称/用途/理由即时筛选条目与平替（纯客户端，空分类自动隐藏）。
- **设计系统文档**：新增 `docs/DESIGN-SYSTEM.md`（颜色/字体/间距/运动 token、按钮/标签/行/卡片/抽屉/命令面板/滑卡/对比/步进组件规范、无障碍门槛、Do/Don't、代码映射）。
- **无障碍硬化**：`⌘K` 面板加 `prefers-reduced-transparency` 实心兜底；顶栏按钮补 `aria-label`；体检/清单动态区加 `aria-live`（兑现设计系统门槛）。
- **发布就绪审计**：新增 `docs/RELEASE-CHECKLIST.md`——版本一致（0.3.0）、CLI 23/23、GUI 12/12、`go test -race` 全绿；记录发布步骤与已知边界（唯一未完成项：提交/开 PR 待授权）。
- **执行动效改进计划（001–004）**：滑卡松手改速度判定 + 飞出与换牌对齐（320ms）、reduced-motion 只去位移保留颜色/透明度、全站按钮加 `:active` 按压反馈并门控 hover、扫描进度条改用 `transform:scaleX`。计划见 `plans/`。
- **动效机会点落地**：体检报告分类行错峰入场（每项 +40ms，最多 8 档）、自检页状态行轻淡入（+45ms）；均在 `prefers-reduced-motion` 下退化为直显。
- **增长/获客调研（GTM）**：新增 `docs/GTM.md`——一手 Product Hunt 复盘结论（发布是脉冲、内容是长期获客、真实截图/具体描述/周二至四发布）+ 渠道矩阵、发布清单、漏斗指标；并说明本项目「清单/滑卡/体检」天然适合内容传播。
- **分享卡片页 `/share`**：一键把软件清单渲染成适合小红书/朋友圈的海报（标题/受众/两列工具+授权标签/品牌页脚），并「复制文案」生成可粘贴的推广文案；清单页加入口。落地 GTM 的“清单即传播物”。
- **分享卡片「下载图片」**：`/share` 用 Canvas 导出 1080pt 高清 PNG（标题/双列清单/授权标签/品牌页脚），无依赖、可直接发小红书/朋友圈。
- **国内镜像基础设施**：`sis mirror apply/show/restore` 一键配置 Homebrew（中科大）、npm（npmmirror）、pip（清华）、GitHub 下载代理，干净可回滚（受管理 env 文件 + shell rc 标记块，幂等不重复）。
- **多源安装**：manifest `Package.source` 支持 `brew`（默认）/`npm`/`github`；新增 `NpmBackend`（`npm install -g`）与 `GithubBackend`（下载 release 二进制到 `~/.local/bin`，支持 zip/tar.gz、`{os}/{arch}` 占位、`SIS_GH_PROXY` 加速）；engine 按源选后端。
- **Homebrew 后端**：macOS 上支持 formula 与 cask 两类包；`sis` 按操作系统自动选用 Homebrew（macOS）或 winget（Windows）。
- **图形界面（GUI）**：新增 `sis gui`，在本地浏览器窗口中浏览、勾选并一键安装/卸载，实时状态与逐条进度；前端资源 `go:embed` 内嵌，默认仅监听 127.0.0.1，`--lan`/`--port` 可开局域网预览。每个软件显示品牌图标（内嵌 SVG，缺失时以字母色块回退）。
- **交互式 TUI**：新增 `sis tui`，在终端内浏览清单、选择并安装。
- **快速状态探测**：Homebrew 后端新增一次性批量 `InstalledSet`，数十个包的状态探测从逐包调用降为一次调用。
- **仓库搜索**：新增 `sis search <词>` 命令与 GUI「搜索 Homebrew」面板，可搜索 Homebrew 全部 formula/cask，结果可加入清单或直接安装（`backend.Searcher` 可选能力）。
- **预设（Presets）**：可把软件清单按习惯保存为命名预设（`sis preset save/list/show/delete`，存于系统配置目录）；CLI 与 GUI 均支持 `--preset/-p` 加载。GUI 顶部预设栏可切换、另存为、删除。`internal/preset` 是 sis 唯一的持久化（用户显式保存的数据，非隐藏配置）。
- **macOS 发布产物**：release CI 交叉构建 `sis-darwin-arm64`、`sis-darwin-amd64`、`sis-windows-amd64.exe`、`sis-linux-amd64`，统一发布到同一个 GitHub Release。
- **一键安装脚本**：新增 `install.sh`，支持架构自动检测、`SIS_VERSION` 指定版本、`SIS_MIRROR` 镜像加速，安装到 `/usr/local/bin`（回退 `~/bin`）并验证版本。
- **Manifest `kind` 字段**：`Package.kind` 支持 `formula` / `cask`，留空则自动探测（formula 优先）。

### Changed

- README 与 `docs/CLI_USAGE.md` 改为 macOS / Homebrew 优先，Windows（winget）继续支持。
- CI 从 Windows-only 扩展为 Linux（build + vet + test + 冒烟）与 Windows（winget 路径可编译）双作业。

### Fixed

- 修复 `internal/audit` 的 `.app` 目录识别：macOS 的 `.app` 是目录而非文件，原逻辑仅在文件分支匹配 `.app`，导致 `/Applications` 扫描读不到任何应用（只统计到 `brew list` 的 89 项）；现按目录识别并跳过包内 helper，真机覆盖 89 → 233。补 `TestSystemLister_TempDir` 防回归。


- 文档中「macOS 开发中 / not implemented」等过时描述全部修正，与真实 CLI（含 `tui`、`kind`）对齐。

## [0.2.3] - 2026-02-20

### 说明

v0.2.0 ~ v0.2.2 的发布未维护 CHANGELOG 条目，相应变更见 [GitHub Releases](https://github.com/cgartlab/SwiftInstall/releases) 与 git tag。

## [v0.1.7] - 2026-02-19

### Fixed
- 修复 `install` 和 `search` 命令的 `help` 参数处理，现在正确显示帮助文档
- 修复 `search` 命令无参数时的行为，现在启动交互式搜索界面
- 修复搜索界面表格列标题不一致问题（Category → Publisher）
- 修复主菜单快捷键执行后状态混乱的问题
- 修复安装界面完成后只能按 Enter 退出的问题
- 修复 About 页面无交互的问题

### Added
- 搜索界面添加清晰的快捷键提示
- 安装界面改进帮助文本显示
- About 页面改为 TUI 交互模式，支持任意键返回
- 主菜单快捷键执行后正确退出并返回终端

### Changed
- 改进 `hasHelpArg()` 函数，支持在参数任意位置检测 help
- 优化搜索界面帮助文本，显示 "Add: Enter | Refine: / | Back: Esc | Quit: q"
- 优化安装界面完成后的退出提示 "Exit: Enter/Esc | About: a | Quit: q"
- 更新 README.md，添加完整的快捷键说明表格

## [v0.1.6] - 2026-02-19

### Added
- 新增自动更新检查功能，启动时可选择是否启用
- 新增环境预检功能，安装/搜索前自动检测包管理器状态
- 新增 Linux 平台支持（见 `internal/installer/linux.go`）
- 新增 `sis setup` 命令，一键自动完成环境检测、依赖准备与验证

### Changed
- 优化 setup 流程，支持 `--auto-install-deps` 和 `--dry-run` 参数
- 增强 release 日志记录模块
- 改进软件接口特性和用户体验

### Fixed
- 修复配置保存错误处理
- 修复安装模型指针接收器问题
- 修复并发安装中的 panic 恢复和错误处理问题

## [v0.1.5] - 2026-02-18

### Changed
- 合并多个特性分支，统一代码结构
- 优化软件接口特性

## [v0.1.4] - 2026-02-18

### Added
- 增强菜单导航系统
- 改进 help 系统，支持更完整的帮助文档

### Changed
- 更新项目文档和许可证信息

## [v0.1.3] - 2026-02-18

### Fixed
- 修复 `InstallModel` 并发安全问题，添加 `sync.Mutex` 保护共享数据
- 合并 `cmd/root.go` 中的重复 `init()` 函数
- 修复 `config.save()` 方法，保存所有配置项（language, theme, parallel_install 等）
- 修复 `getOSName()` 和 `getArch()` 使用 `runtime.GOOS` 和 `runtime.GOARCH` 动态获取系统信息
- 修复 Makefile 中 ldflags 包路径错误
- 添加 `validatePackageID()` 函数验证包 ID 格式，防止潜在命令注入
- 改进 `parseWingetLine()` 函数，使用正则表达式更好地解析含空格的软件名
- 修复 `IsInstalled()` 方法错误返回值，正确返回错误信息
- 修复 `Install()` 方法中 `IsInstalled` 错误被忽略的问题
- 修复 `BatchInstall()` 并发安装时缺少 panic 恢复机制
- 修复 `install.go` 中非并行模式实际仍是并发执行的问题
- 修复 `ShowSpinner()` goroutine 缺少 panic 恢复机制
- 修复 `installPackage()` 中 `Install` 错误被忽略的问题
- 添加数组越界检查防止 table 更新崩溃

### Added
- 添加 `internal/installer/installer_test.go` 测试文件
  - TestValidatePackageID: 包 ID 验证测试
  - TestParseWingetLine: winget 输出解析测试
  - TestCheckPackageManager: 包管理器检测测试
- 添加 `internal/config/config_test.go` 测试文件
  - TestConfigInit: 配置初始化测试
  - TestConfigSave: 配置保存测试
  - TestConfigPersistence: 配置持久化测试
  - TestConcurrentAccess: 并发访问测试
- 添加 `internal/i18n/i18n_test.go` 测试文件
  - TestTranslation: 翻译功能测试
  - TestLanguageSwitch: 语言切换测试
  - TestCompleteness: 翻译完整性测试
- 添加包级正则表达式缓存，优化性能

### Changed
- 优化并发安装时的线程安全性
- 改进 winget 输出解析的健壮性
- 统一错误处理模式，添加日志记录
- 改进并发安装的 semaphore 获取方式，避免主 goroutine 阻塞

## [0.1.2] - 2024-01-01

### Added
- 初始版本发布
- 支持 Windows (Winget) 和 macOS (Homebrew)
- 交互式 TUI 界面
- 多语言支持（中文/英文）
- 批量安装功能
- 配置文件管理
