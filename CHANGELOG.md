# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

## [0.5.0] - 2026-11-21

首个"内容 + 分发"完整、但仍未端到端验证的版本：12 份 macOS 清单 / 252 条 + 1 份 Windows 清单 / 52 条，
47 + 8 组平替全部带迁移指导；dmg + SHA256 + 更新检查/下载 + 首启引导；公开清单站（含 sitemap / feed / 分享图）。
**端到端验证待首个含 dmg 的 release；公开站尚未部署**（见 `docs/STATUS.md`）。

### 新增

- **分享物料的信任信号（Round 30）**：分享海报、清单分享图、索引分享图与静态清单页都标出「每条附官网」；`<meta description>` 同步。官网覆盖 359 条这件事第一次在分享物料里可见。QA 复核后补：下载图（canvas）也画信任行、导入清单按覆盖度门控、窄屏换行正确。二次复核：导入清单降级为弱措辞、索引页描述同步、canvas 信任行加宽度保护。

- **体检结果带官网（Round 29）**：`audit.Recommendation` 新增 `homepage`（平替取 to.homepage、建议取 item.homepage），体检视图每条建议显示「官网 · 域名」；空值省略，不猜链接。决策卡片的平替也显示官网，且拖动不会误触链接。

- **每条软件都有官网链接（Round 27）**：304 条条目 + 55 组平替补齐 `homepage`（Homebrew `homepage` / winget `PackageUrl`），校验器强制 https、禁止第三方下载站；GUI 详情与静态页显示「官网 · 域名」；新增 `make links` 与每周 `links.yml`（超时不算死链，只报 404 与可疑跳转）。顺带修英文模式两处中文残留（详情列 aria-label、底部「首次启动」状态）。QA 复核定稿：Ente Auth 官网恢复为 `ente.io/auth/`（此前被我误判为登录页），覆盖测试改为枚举全部内嵌清单，补 GUI 的 homepage 断言。

- **干净环境演练（Round 26）**：`make rehearse` 在全新 clone 里跑 `verify → simulate-release → preflight`，实测三步全过；`simulate-release` 的 `git rev-parse` 增加无 `.git` 回退（源码包也能构建）。QA 复核后补：演练打印 commit/分支与未提交改动警告、版本格式前置校验、preflight 支持 `SKIP_VERIFY=1`、dmg 增加 1 MB 下限。

- **Windows 本地可验证部分（Round 22）**：`winget` 参数拼装抽成纯函数并加测试（list/install/uninstall、`--proxy` 追加、ID 永远作为单个参数）；补 `InstallID` 与「Windows 清单必须填 winget」的测试。真机运行时仍未验证。

- **发布 Runbook（Round 20）**：`docs/RUNBOOK.md` 与 `scripts/post-release-check.sh`。推 tag 后按 job 看红在哪、7 类失败排查、回退原则（不删 tag 不重推）、收尾清单；脚本真下载校验两份 dmg 并对齐 latest。QA 复核后修：`release.yml` 去掉 `generate_release_notes`（否则英文 commit 列表追加在中文正文后）、区分「产物缺失」与「已发布但校验不过」、网络失败不再误判为发布失败、预发布 tag 跳过 latest、补实机安装这一端到端证据。

- **发布说明与最后一屏（Round 19）**：`docs/RELEASE-NOTES-0.5.0.md`（亮点、下载与校验、按系统版本的 Gatekeeper 放行、已知限制、反馈），`release.yml` 用 `body_path` 引用它；`preflight` 与 `check-docs` 校验其存在与数字口径。QA 复核后修复：校验命令改 `--ignore-missing`（SHA256SUMS 覆盖全部资产）、补齐 macOS 安装未真机等三条限制、补 macOS 15+ 放行路径。

- **JSON 契约加固（Round 18）**：新增黄金快照测试，对 `toollist list/show/verify/lint`、`audit`、`doctor`、`preset list` 七条命令比对字段树与类型；改字段名/类型会失败，只增字段需同步更新快照与 `docs/JSON-CONTRACTS.md`。`search`/`update`/`tokens` 因需联网未纳入。QA 复核后重做：`audit`/`doctor` 改为浅层校验以与宿主环境解耦，数组取全部元素的键并集（清单增删不再误报），CI 下禁止重写快照并加 `git status --porcelain` 守卫。二次修复：`audit.unmatched_sample` 去掉 `omitempty`（干净 runner 上键会消失导致 CI 红）、`doctor` 子对象键固定、空数组改为对称通配、Windows 快照分平台（Windows 上暂显式 skip，待 Windows 机器生成）。


- **静态站收尾（Round 13）**：新增 `robots.txt`（带 Sitemap 地址）与静态 `404.html`；`make site` / `make site-og` 固定带上 `--base-url` 与 `--now`（默认日期固定为 2026-11-21），避免漏参数把 canonical 抹掉、或产物跨日全量 diff。QA 复核后补：404 页不再输出悬空 og:image、`make site` 不再删掉已存在的 og 标记、无 base-url 时清理旧 sitemap。

- **分享图（Round 12）**：`sis toollist site --og-image` 用本机 Chrome/Chromium 把 HTML 卡片渲成 1200×630 PNG（每份清单一张，含标题、受众、前 6 个软件与统计），页面自动带 `og:image`；支持 `--chrome` / `SIS_CHROME` 指定浏览器。不引入 Go 绘图依赖与内嵌字体。QA 复核后补：索引页也有分享图、无 Chrome 时不落盘、长标题最多 3 行不挤掉统计。

- **静态清单站（Round 10）**：新增 `sis toollist site --out docs/catalog`，把 13 份清单渲染成无 JS、无外部资源的静态 HTML（索引页 + 每份清单页，含分类分组、许可徽标、可折叠的迁移指导），单页 7–19 KB，可直接放 GitHub Pages 或本地打开。生成器带转义测试。

- **迁移指导质量闸门 + Windows 侧补齐（Round 09）**：新增 `sis toollist lint --all`，检查 `data_fidelity` 是否短到说不清（<90 字为错误）以及是否使用「基本兼容/需核对」这类空话。Windows 侧 3 组升级到 286–297 字（RAR 不能造、PSD 图层丢失、密码库附件与通行密钥丢失），新增 Beyond Compare→WinMerge、Acrobat→SumatraPDF、Evernote→Joplin、EndNote→JabRef、Office→LibreOffice 五组平替；Windows 8 组平替均为 286–297 字的迁移说明。

- **Windows 线起步（Round 07）**：新增 `sis toollist tokens --platform windows`，把 winget id 映射到 `microsoft/winget-pkgs` 的清单目录做存在性核验（区分 missing / error / rate-limited，退出码 0/1/2 分开）；`windows-essentials` 从 19 条扩到 33 条，新增条目全部先核验后写入（期间证伪了 `LibreOffice.LibreOffice` 与 `Signal.Signal`；`Python.Python.3.12` 因我探测路径写错被误判，核实后已收录）。CI 的 tokens 任务改为 brew + winget 一起跑。

- **界面文案 i18n（Round 05）**：新增 `ui/i18n.js` 统一管理界面文案（zh-CN / en 两份同键表，缺键回退中文并露出 key）；抽取侧栏、视图标题、筛选与操作栏、空态、首启三步、计划与更新抽屉、宿主标识、安装状态徽标。**默认中文，`?lang=en` 显式切换**（不跟随浏览器语言，避免"英文界面 + 中文内容"的混合体）。规则见 `docs/I18N.md`。

- **P2 分发闭环（Round 04）**：`sis update --download` 下载对应架构 dmg 并用同一 release 的 `SHA256SUMS` 校验（`.part` 临时文件、校验失败删除、资产缺失列出可用项），与 `--fail-if-outdated` 互斥；界面新增首启三步引导（体检 → 挑清单 → 安装），空清单时隐藏筛选栏。14 组旧 Playbook 返工到 214–295 字并区分同源重复的受众视角。**已知外部依赖**：GitHub 现有 `v0.4.0` 无 dmg 资产，下载链路需下一个用新工作流产出的 tag 才能端到端验证。

- **P1 内容可信化（Round 01）**：新增清单校验层 `internal/toollist/validate.go`（必填字段、license/维护/隐私枚举、`verified_at` 格式与未来日期、`sources` 必须 http(s)、同名去重、freemium 付费墙说明、Playbook 数据保真必填），`sis toollist verify` 增加 `--strict` 与 `--all` 并接入回归门禁（PASS=28）。新增 3 份清单 students / writing / remote（41 条、12 组平替），当前 8 份 / 127 项 / 26 组平替。发现页展示「免费版够用 / 受限」、平替对照、维护与隐私标注、核验月份与「待复核」徽标。新增 `docs/ROADMAP.md`、`docs/DECISIONS.md`、`docs/DEVELOPMENT-PROCESS.md`、`docs/rounds/ROUND-01.md`。

- **原生 macOS 应用（M1）**：新增 `internal/desktop`（Wails v2 + 系统 WebKit），`make app` 产出 13 MB 的 `SwiftInstall.app`，双击即开原生窗口；`.app` 内无参数启动走 GUI、终端仍走 CLI（单二进制双身份）。不监听端口——`gui.NewHandler()` 直接挂进 WebView 的 AssetServer，无 localhost、无 CORS。新增 `internal/desktop/desktop_stub.go` 保证 Linux/Windows CI 不引入 GTK 依赖；`packaging/macos/` 提供 Info.plist（最低 macOS 13、`sis://` 深链接）与图标。决策与 Magpie 解剖见 `docs/design/NATIVE-APP-PLAN.md`。

### 变更

- **状态口径（Round 14）**：新增 `docs/STATUS.md` 作为唯一状态来源，每条状态带证据命令与"缺什么条件"，并单列 7 项明确未验证的内容（真实安装、dmg 端到端、Windows 运行时、迁移指导可执行性、部署、英文校对等）；`ROADMAP.md` 顶部指向它。新增 `scripts/check-docs.sh`（ROADMAP 必须指向 STATUS、过期数字不许回流、条目数与命令输出一致，已进 `make verify`）；新增 `make verify`：一次跑完 build / vet / test -race / regression / verify / lint / 文档一致性检查。

- **i18n 收尾 + 发布验收（Round 06）**：界面文案全部抽出（zh-CN / en 各 270 键，102 处硬编码清零），5 个视图在 `?lang=en` 下无残留中文界面串。新增 `scripts/verify-release.sh`：检查 release 是否含双架构 dmg + `SHA256SUMS`，`--download` 时下载并核对 SHA256；脚本要求 `SHA256SUMS` 同时覆盖两个架构，`--download` 会下载并校验两份；check-only 模式不再宣称"可用于自动更新"。已接入 release workflow 的 `verify` job 与 `make verify-release`。对 `v0.4.0` 实跑正确报出"缺少 dmg / SHA256SUMS"。

- **核心文档重构：新增 `docs/ROADMAP.md` 作为唯一开发路线图（P0–P5 + 验收门槛 + 北极星指标 + 不做什么）**；`POSITIONING.md` 按 2026-11 实测重写竞品矩阵（Applite 7.1k★、Cork/CaskHub/BrewUI、UniGetUI、Ninite Updater 免费、MacUpdater 停更、Setapp 定价）；`PRODUCT_BLUEPRINT.md` 的竞品与路线图章节改为引用，消除三处重复；README 增加「现在到哪了」，AGENTS.md 增加文档地图与 Wave 8–11 状态。

- **一套 UI 三种宿主（桌面 / 本地网页 / 云端）**：`gui.indexHandler()` 在返回 `index.html` 时注入 `window.__SIS_HOST__` 与版本号，前端按 `html[data-host]` 只切换窗口装饰与账号入口，组件与令牌完全共用。`sis gui --host cloud` 可预览云端形态（侧栏「登录」、徽标「云端」）。新增侧栏「免费版 / 登录」计划抽屉，明确区分本地核心功能与尚未开放的云端增强；`/api/state` 增加 `host`、`version`；新增 `TestIndexInjectsHostAndVersion` 覆盖三种宿主。商业形态与接口契约见 `docs/design/COMMERCIAL-ARCH.md`。

### 修复

- **最终一致性核对（Round 42）**：核对 STATUS / ROADMAP / RELEASE-NOTES 与 `docs-stats` 的每个数字；修正一处双括号；记录 `ROUND-15` 历史缺口（不重排）。`make rehearse` 三步通过。

- **Playbook 内容审计（Round 40）**：抽样 10 组按官方文档核对，修正 8 处事实错误——Raycast 内置功能被说成 Store 扩展、Shottr 许可证与上传能力、Jitsi 本地录制可用与发起者需登录、Handbrake 旧 cask token、RawPedia 死链；并按证据删掉 Capso 的 4K/OCR 表述。QA 复验后补：Jitsi 公共实例 95 分钟上限、Handbrake 三份清单统一 `handbrake-app`、RawPedia 换用 pixls.us 新址、Capso 语义改写；并记录 tokens 校验不区分 formula/cask 的已知缺口。

- **发布就绪汇总（Round 37）**：STATUS / ROADMAP 收口 Round 26–36 的证据；`make rehearse`、`make verify`、`make links` 全过；确认 0.5.0 只差推 tag。

- **暗色主题三态（Round 36）**：标题栏按钮从假控件变成真正的 跟随系统 / 浅色 / 深色 循环，选择写入 localStorage；暗色令牌改为 `html[data-theme]` 单一来源，补 `color-scheme` 让原生控件跟随；首屏内联脚本避免闪白。QA 复核后修：按钮状态名不再被 i18n 重置、`?theme=` 不写偏好、分享海报固定浅色（暗色下也导出白底图）。

- **键盘与无障碍（Round 35）**：抽屉打开时移入焦点、Tab 在抽屉内循环、关闭归还焦点；键盘打开详情时焦点进入关闭按钮、关闭后还给原行；侧栏与清单卡的无效 `aria-selected` 改为 `aria-current` / `aria-pressed`。QA 真键盘复核后补：j/k 打开详情关闭后焦点回落高亮行、抽屉打开时页面快捷键早退、命令面板来源消失时焦点回落、抽屉首焦点优先表单。

- **六视图截图巡检（Round 34）**：六视图 × 1280、关键视图 × 900、三视图英文逐张核对，未发现布局溢出或英文残留；修自检页「299 项」的口径含糊——拆成「252 条软件 · 47 组平替」，`/api/health` 增加 `apps`/`equivalences` 字段。QA 复核后修 375px 横向溢出（底栏、筛选条、自检按钮重新排版），并把 `/api/health` 写进 JSON 契约。

- **改动后重跑干净环境演练（Round 33）**：`make rehearse` 在新 clone 中跑通 verify → simulate-release → preflight 七项；`docs-stats` 与 STATUS 一致；官网链接复检 0 死链、0 可疑（19 个因网络超时记为未核实）。QA 复核后修：站点过期与生成失败改为阻塞 preflight、链接检查纳入平替官网、STATUS 的 dmg 体积与平替口径对齐。

- **下载失败路径（Round 32）**：`sis update --download` 新增四条测试——下载中断清理 `.part`、目录不可创建、拒绝非 https 重定向、同名资产歧义。此前已覆盖校验和不匹配、缺资产、路径穿越、覆盖拒绝与体积上限。QA 变异验证后补 8 条：资产 HTTP 500、SHA256SUMS 404、空下载地址、ctx 取消、校验和超大、非 https API、目录不可写、release 非 JSON；并把中断测试收紧为必须命中「写入」分支。

- **文档数字自动化核对（Round 25）**：`scripts/docs-stats.py` 统计清单/平替/playbook/词表/站点/包数，`check-docs.sh` 据此核对 STATUS；顺手把「14 包全绿」改为「含测试的 14 个包（共 17 个包）」。QA 复核后加固：数字带边界匹配（`2` 不会命中 `32`）、统计为 0 视为失败、补份数断言、内联平替写法与含转义引号的键都能正确计数、`.DS_Store` 不计入站点文件。

- **决策视图的安装标识（Round 24）**：决策卡保存清单时用服务端算好的 `install_id`，不再拿显示名当 token（此前 `brew install "Kdenlive"` 必失败）；`equivalences[].to` 也按平台填充，`JSON-CONTRACTS` 记录该字段只出现在 GUI 接口。

- **安装标识按平台解析（Round 23）**：`Item.InstallIDFor(goos)`——Windows 优先 winget、其余优先 brew；GUI 返回清单时由服务端填好 `install_id`，前端不再自己猜（删掉 `shell.js` 的重复解析与死三元）。修正上一轮把「brew 优先」写成契约的测试。

- **发布前置检查（Round 15）**：`scripts/preflight-release.sh` + `docs/RELEASE-CHECKLIST.md`。7 项检查：版本一致性、`make verify`、brew/winget 标识（网络失败单独判为"未完成"）、dmg 与 plist 版本及 ad-hoc 签名、站点产物与清单一致、未验证项复核、结论。修复 brew 侧把网络失败误报成 252 个 token 不可用的缺陷（与 winget 同款，补测试）。

- **静态站补 SEO 基建（Round 11）**：`sis toollist site` 新增 `--base-url`，生成 `sitemap.xml` 与 `feed.xml`；每页加 `og:*` 与 canonical；条目在其它清单中出现时显示「也出现在」跨清单推荐（最多 3 个）。修复分类名变量遮蔽文件名导致的自指链接，并加测试。QA 复核后又补：长 token 换行（360px 不再横向滚动）、保留文件名 index/feed/sitemap、XML 转义、playbook.summary 渲染、`--now` 可复现构建、拒绝覆盖符号链接。

- **Windows 清单扩到 52 条（Round 08）**：新增 WinSCP、PuTTY、Wireshark、Proton VPN、OpenVPN、CPU-Z、HWiNFO、CrystalDiskInfo、Ventoy、Flow Launcher、AutoHotkey、SumatraPDF、calibre、Joplin、JabRef、ONLYOFFICE、Go。52 条对应 52 个唯一 winget id，全部先核验存在再写入；修正 `Wireshark.Wireshark`→`WiresharkFoundation.Wireshark`，补入 balenaEtcher 与 TreeSize Free（我先前单次探测失败误判为 404），Zotero 两轮复核确不存在故不收。`toollist verify` 新增同一清单内安装标识重复检查。

- **P1 内容可信化完成（Round 03）**：清单达 **12 份 / 252 条 / 47 组平替**，**Playbook 覆盖 47/47**，其中本轮新增的 33 组明确"什么数据能过去、什么过不去"（如 Lightroom 的 `.lrcat`、Parallels 的 `.pvm`、云盘占位符静默丢文件）。新增 `internal/update` + `sis update` + `GET /api/update`（semver 含预发布、`--fail-if-outdated`、`/api/update` 405/502），界面新增「检查应用更新」。修复第二轮 QA 的 P2/P3：VLC/yt-dlp 隐私纠正、12 组平替补 `free_tier_enough` 并升级为平替必填、Raycast/Itsycal license 统一、Ice 源站、XnViewMP 商用说明、未知 id 文案统一、空切片输出 `[]`。

- **新增 `sis toollist tokens`**：并发核验 Homebrew token 是否真实可装（missing / disabled / deprecated），配定时 CI（每周一 + 手动）。一上线即抓出 4 个装不上的条目（`davinci-resolve` 已删除、`obs-studio` 改名 `obs`、`darktable` 被禁用、`homebrew` 自我循环），已全部修复。

- **P1 内容可信化（Round 02）**：清单扩到 **12 份 / 202 条 / 47 组平替**（新增摄影、音视频、效率、隐私进阶）；存量 146 条补齐 `maintenance` / `privacy` 并升级为必填，`privacy` 新增 `self-hostable` 枚举。CLI/接口修复：`verify --all` 与位置参数互斥、`--format json` 统一为 `{"catalogs":[...]}`、未知 id 报错不再暴露内部路径、导入接口跑校验并返回 400 + `problems`。前端新增发现页加载/空/出错三态、空清单状态与导入失败回显；删除测试里与 `Validate` 重复维护的 category 白名单。

- **GUI 重做为单一外壳（UI Shell）**：6 个风格各异的独立页面（index/audit/toollists/swap/health/share）收进一个 `index.html` + `ui/tokens.css` + `ui/components.css` + `ui/shell.js`。侧栏 6 个视图（清单/发现/体检/决策/自检/分享），支持侧栏点击、数字键 1–6、工具栏 ‹ ›、←/→ 与 ⌘K 切换；视图切换带方向感动效、侧栏滑动指示条、列表 22ms 错峰、统计数字滚动、决策卡 spring 回弹、抽屉滑入。统一令牌（4 级字号、6 档间距、4 档圆角、单一青瓷绿强调色），`--faint` 对比度修正到 ≥4.5:1；去掉毛玻璃与装饰投影，阴影只给浮起层。删除两套分叉的 ⌘K 与 8 个旧资产文件；所有视图路由统一返回外壳。新增 `docs/design/UI-SHELL.md` 与 `UI-REDESIGN-PLAN.md`。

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
