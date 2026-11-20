# UI 参考研究：把「清单 + 详情 + 批量执行 + 结果」收进一个外壳

> 面向 SwiftInstall 的本地 web GUI（Go 后端 + 零依赖 vanilla JS）重设计。
> 研究对象：Raycast、Linear、Applite、Cakebrew、Setapp、macOS 系统设置（Ventura+）、CleanMyMac / AppCleaner、Apple HIG。
> 本文只做研究，不改代码。所有结论附来源；查不到就写「未查到」。

---

## 0. 阅读约定：证据分级

每条结论后面都用方括号标了证据等级，请按等级决定信任程度：

| 标记 | 含义 | 典型来源 |
|---|---|---|
| **［官方］** | 平台/标准制定方的规范原文 | Apple HIG、W3C clreq |
| **［一手］** | 产品自己发布的文档、源码注释、官方手册 | Raycast Manual / Extensions API、Linear Docs、Applite README + `CLAUDE.md`、MacPaw Support |
| **［二手］** | 媒体评测、设计分析、教程站 | 9to5Mac、Macworld、Ars Technica、Wikipedia |
| **［实测］** | 本文作者目视截图/页面的观察，可复现但有主观成分 | Applite 官方截图、Setapp 页面结构 |
| **［建议］** | 本文给出、**没有外部依据**的数字或做法（设计决策，不是规范） | — |
| **［未查到］** | 明确检索过但没有可靠公开来源 | — |

**方法说明（可复现）**：Apple HIG 的 HTML 页面是 JS 渲染的，直接抓正文为空；本文改用其文档 JSON 接口取原文，形如
`https://developer.apple.com/tutorials/data/design/human-interface-guidelines/<page>.json`（例：`.../sidebars.json`）。
下文引用一律给**人类可读的规范页面 URL**，正文内容与 JSON 一致。

---

## 1. 结论摘要（先看这 10 条）

1. **六个产品无一例外都是「单一外壳 + 视图切换」**，没有一个把主流程做成多窗口/多页面跳转。［官方］［一手］［二手］
2. 侧栏负责**去哪**（区域/集合），工具栏负责**在这里能做什么**（视图内动作 + 搜索 + 一个主按钮）。HIG 划清了这条线：toolbar 用于当前视图的动作与导航，tab bar 专管顶层区域。［官方］<https://developer.apple.com/design/human-interface-guidelines/toolbars> · <https://developer.apple.com/design/human-interface-guidelines/tab-bars>
3. 侧栏**最多两级**；更深就改成分栏视图（侧栏 → 列表 → 详情）。这条是 HIG 明文。［官方］<https://developer.apple.com/design/human-interface-guidelines/sidebars>
4. 「上一步/下一步」的翻页向导**在成熟产品里几乎不出现**。真正的三种替代是：同屏三段式（CleanMyMac：扫描→结果→执行）、push/pop 栈（Raycast，`Esc` 返回）、列表常驻 + 右侧详情（Raycast `isShowingDetail`）。［一手］［二手］
5. 列表 + 详情的正确形态是**并置**而不是"点进去再退出来"：Raycast 用 `isShowingDetail` 在列表右侧开详情区。［一手］<https://developers.raycast.com/api-reference/user-interface/list>
6. **空态与加载态不能同时争屏**。Raycast 的硬规则：`isLoading` 为真且搜索框为空时，**永远不显示 EmptyView**。［一手］同上
7. 键盘不是"快捷方式"，是**并列的输入通道**：Raycast `↵` 主操作 / `⌘K` 动作面板 / `Esc` 返回；Linear `/` 搜索、`X` 与 `Shift+X` 多选、`⌘B` 切列表/看板。［一手］
8. 字号有**官方精确值**：macOS 内置文本样式 26/22/17/15/13/13/12/11/10 pt，配 32/26/22/20/16/16/15/14/13 pt 行高。［官方］<https://developer.apple.com/design/human-interface-guidelines/typography>
9. **HIG 不给动效时长和缓动数值**——它只给原则（简短、精确、可取消、高频不加动效）。具体 ms 与 cubic-bezier 必须自定或在别处找基准。［官方］<https://developer.apple.com/design/human-interface-guidelines/motion>
10. 最危险的反面教材是 macOS 系统设置本身：侧栏化之后**键盘可导航性变差、分组被打散、对比度下降**（Ars Technica 点名批评）。重组栏目时"看起来更现代"不等于"更好找"。［二手］<https://arstechnica.com/gadgets/2022/10/macos-13-ventura-the-ars-technica-review/>

---

## 2. 导航模型

### 2.1 六个产品的模型对照

| 产品 | 外壳形态 | 主区位 | 视图切换机制 | 详情承载 | 来源 |
|---|---|---|---|---|---|
| **Raycast** | 单窗口 + 固定搜索框 | 顶部单一输入框 + 结果列表（Root Search 是"home screen"） | push/pop 导航栈，`Esc` 自动弹回上一层；`⌘K` 动作面板叠在列表上 | `isShowingDetail` 在列表**右侧**开详情区；或 `push` 新视图 | ［一手］<https://manual.raycast.com/search-bar> · <https://developers.raycast.com/api-reference/user-interface/navigation> |
| **Linear** | 单外壳 web app | 左侧栏（团队/视图/收藏）→ 主区列表或看板 | 点侧栏换视图；`⌘B` 在同层切换 list/board 布局；命令菜单随时跳转 | 详情在右侧面板/浮层，不离开当前列表 | ［一手］<https://linear.app/docs/board-layout> · <https://linear.app/docs/favorites> |
| **Applite** | 单窗口 `NavigationSplitView` | 侧栏（Discover / Updates / Installed / Active Tasks / App Migration + Categories 组） | 侧栏选择驱动 detail；**打字搜索会抢走 selection**，`Esc` 恢复上次选中 | detail 区按 tab 驱动切换；搜索时 detail 换成 `SearchView` | ［一手］Applite `CLAUDE.md`（源码在库内，见 <https://github.com/milanvarady/Applite>）·［实测］官方截图 |
| **Cakebrew** | 单窗口 + 传统 NSToolbar | 工具栏 + 列表 | 菜单/工具栏动作 | 无独立详情列（老式实现） | ［一手］<https://www.cakebrew.com> · <https://github.com/brunophilipe/Cakebrew> |
| **Setapp** | web 目录 + 桌面 App | 平台分段（Mac / iOS / Web）+ 列表 | 分段控件筛平台；分类/搜索 | 独立详情页（评分、元数据表、功能小节） | ［实测］<https://setapp.com/apps> · <https://setapp.com/apps/cleanmymac> |
| **macOS 系统设置** | 单窗口 | 左侧**单一连续滚动侧栏** + 右侧详情 | 点侧栏项，右侧原地换面板（Ventura 起重构：图标网格 → 侧栏列表） | 右侧面板（含更深层级与模态） | ［二手］<https://en.wikipedia.org/wiki/System_Settings> · <https://9to5mac.com/2022/06/06/macos-13-ventura-system-settings-first-look/> |

**结论**：这个产品类别里，"多窗口"只用于**真正独立的辅助任务**（HIG 定义：auxiliary window 只服务一个体验、不允许再导航、自带关闭按钮），主流程一律单外壳。HIG 同时明确：**不要默认开新窗口**，只会制造杂乱。［官方］<https://developer.apple.com/design/human-interface-guidelines/windows>

### 2.2 侧栏 / 顶栏 / 分段控件：什么时候用哪个

| 控件 | 该用 | 不该用 | 依据 |
|---|---|---|---|
| **侧栏** | 顶层区域导航（去哪）、顶层集合（清单/目录）；允许用户自定义顺序；可隐藏 | 承载动作按钮；超过两级层级；放关键信息或关键动作在**底部**（窗口可能被拖到屏幕外，底边被遮） | ［官方］<https://developer.apple.com/design/human-interface-guidelines/sidebars> |
| **工具栏（顶栏）** | 当前视图的标题、当前视图内的动作、搜索、**恰好一个**主操作（`.prominent`，放右侧） | 放设置按钮（设置应进 App 菜单 + `⌘,`）；堆太多项 | ［官方］<https://developer.apple.com/design/human-interface-guidelines/toolbars> · <https://developer.apple.com/design/human-interface-guidelines/settings> |
| **分段控件 / tab** | 同一对象的不同**呈现形态**（列表↔网格、全部↔已安装）；区域导航的轻量替代 | 承载动作（"tab bar 用于导航，不用于动作"）；隐藏或禁用某一项（界面会显得不稳定） | ［官方］<https://developer.apple.com/design/human-interface-guidelines/tab-bars> |
| **分栏视图** | 需要同时看到"层级的两层以上"（侧栏→列表→详情） | 屏幕太窄时硬塞（HIG：紧凑环境下不要用） | ［官方］<https://developer.apple.com/design/human-interface-guidelines/split-views> |

分栏的技术细节也有一条官方硬指标：**优先 1pt 细分割线**（thin divider 宽 1 point），除非两侧都是强线性元素才考虑加粗。［官方］同上

### 2.3 到底有没有"上一步 / 下一步"的翻页范式？

有，但**只在两种场景**，且都不做成独立页面：

**(A) 同屏三段式（首选）** —— CleanMyMac 的 Smart Care：
侧栏五类工具 + 顶部 Smart Care 入口 → **Scan** → 结果按模块出"tile"，**默认全选**，每个 tile 左上角有勾选框、每个 tile 有 **Review** 打开条目级列表 → **Run**。
关键设计：**扫描结果永远先给人看，不点 Run 不动任何东西**；可把某项加入忽略名单；排除的模块仍然显示（灰掉）而不是消失。［一手］<https://macpaw.com/support/cleanmymac-x/knowledgebase/start-smart-scan> ［二手］<https://www.macworld.com/article/1993544/how-to-use-cleanmymac-x.html> ［二手］<https://koffret.com/learn/cleanmymac-tsukaishikata>

**(B) 阻塞式覆盖层（仅在"不做完就无法用"时）** —— Applite 的 Homebrew 引导：
首次启动时用一个**不可关闭的 modal 覆盖主窗口**（`ComponentsInstallView`），装完才露出主 UI；作者明确写了"**没有独立的 onboarding 流程，app 直接进主界面**"。［一手］Applite `CLAUDE.md`
这正是 HIG 说的"杜绝为了信息而弹窗、也不要一启动就弹 alert"的合规做法：用环境内的、上下文里的覆盖层，而不是 alert。［官方］<https://developer.apple.com/design/human-interface-guidelines/alerts>

**(C) push/pop 栈**（次级，用于"看更深的详情"而非"走流程"）：Raycast 的 `push`/`pop`，`Esc` 自动回退。［一手］<https://developers.raycast.com/api-reference/user-interface/navigation>

**明确不存在的东西**：这六个产品里没有一个用"第 1 步 / 第 2 步 / 下一步"的全屏向导做主线。CleanMyMac 的三段全部在同一窗口内原地换内容。［二手］同 Macworld

### 2.4 一条值得抄的交互细节：搜索与选中的抢占规则

Applite 的源码注释把这个状态机写得很清楚，可以直接照搬：

- 在搜索框打字 → 把当前侧栏选中项**存进 `lastSelection`**，清空 `selection`（让侧栏点击能打断搜索）；
- 搜索中点侧栏 → 清空 `searchInput`；
- 清空搜索（`Esc`）→ 恢复 `lastSelection`；
- 搜索用 `.task(id: query)` + **200ms 防抖**；空结果用系统 `ContentUnavailableView.search(text:)`。
［一手］Applite `CLAUDE.md`

**为什么重要**：它解决了"搜索是一个视图，还是列表的过滤"这个反复撕扯的问题——在 Applite 里搜索**是一个临时视图**，但它不破坏用户原来的位置。

---

## 3. 信息架构

### 3.1 三个参照产品怎么切栏目

| 产品 | 顶层栏目 | 观察 |
|---|---|---|
| **Applite**［实测］截图 | 工作区（Discover / Updates / Installed / Active Tasks / App Migration）+ **Categories 组**（Browsers / AI / Communication / Productivity / Office Tools / Creative Tools / Media / Gaming / Menu Bar / Utilities / Maintenance） | 上组是**任务/状态**（会用很多次），下组是**内容分类**（用来看）；两组用分组标题分隔，图标单色 |
| **CleanMyMac**［二手］Macworld | 侧栏五类：Cleanup / Protection / Performance / Applications / My Clutter + 顶部 Smart Care | 分类即"我关心的问题"（清理/安全/性能/应用/杂物），不是功能清单 |
| **Linear**［一手］[team-pages](https://linear.app/docs/default-team-pages) · [favorites](https://linear.app/docs/favorites) | 侧栏：团队 → 默认页（Triage / Issues / Cycles / Projects / Views）+ 收藏（favorites 可以是 issue/project/view/doc/label/team…） | "收藏"是**跨类型**的个人快捷入口，不是又一个分类树 |
| **macOS 系统设置**［二手］Ars / 9to5 | 单一连续侧栏，类别分组（Appearance、Control Center、Desktop…）；**搜索框在侧栏顶部** | 搜索放在侧栏顶部而不是窗口右上角（Ventura 起） |

**共性**：顶层栏目数量都在 **5–12 个一级项**之间，一定分组；**"状态/任务"类目排在"内容/分类"类目之前**；搜索在侧栏顶部或窗口顶部，永远有。

### 3.2 推荐给 SwiftInstall 的视图清单

一个「清单浏览 + 详情 + 批量执行 + 结果」的产品，栏目按**用户此刻的问题**切，不按代码模块切：

| # | 视图 | 承载 | **不承载**（写清楚，避免膨胀） |
|---|---|---|---|
| 1 | **清单**（Bundles） | 我打算装什么：清单列表、清单内条目、勾选、顺序、"开始安装" | 目录搜索、体检结果、执行进度 |
| 2 | **目录**（Catalog） | 发现与挑选：FTS 搜索、分类、详情（版本/来源/是否已装/是否 cask） | 批量执行状态；不清单的保存/命名（那是清单视图的事） |
| 3 | **体检**（Health） | 环境诊断：后端探测（brew / winget）、镜像与代理、已装/过期、可清理项、建议 | 安装执行本身（只产出"建议清单"，交回视图 1/4） |
| 4 | **执行**（Run） | 队列、逐项进度、日志、暂停/取消、结果汇总与失败重试 | 目录浏览；不允许在执行页"再挑一个装" |
| 5 | **预设**（Presets） | 命名清单的保存/加载/导入导出（Brewfile / YAML / TXT） | 当作主视图常驻——它是低频的，更适合 `⌘,` 或侧栏底部一个入口 |
| 6 | **设置** | 镜像源、后端路径、语言、动效偏好 | 任何"任务型选项"（HIG：任务内的选项就地放在任务里）［官方］<https://developer.apple.com/design/human-interface-guidelines/settings> |

**栏目划分的两条硬约束**（都来自官方规范）：

- 侧栏**不超过两级**；需要更深就上分栏（侧栏 → 列表 → 详情）。［官方］<https://developer.apple.com/design/human-interface-guidelines/sidebars>
- **关键动作不能只放底部**：HIG 在窗口、侧栏、布局三处重复了同一条"不要把关键信息/动作放在窗口底部，因为人会把窗口拖到底边之外"。［官方］<https://developer.apple.com/design/human-interface-guidelines/windows> · <https://developer.apple.com/design/human-interface-guidelines/layout>
  → 这条直接影响"执行进度条 + 取消按钮"放哪（见 §8.3）。

### 3.3 反面案例：系统设置的重组教训

Ars Technica 的评测列了三条可迁移的警告［二手］<https://arstechnica.com/gadgets/2022/10/macos-13-ventura-the-ars-technica-review/>：

1. **"重新分组"比"换外观"危险得多**：把原来同属一页的设置拆到三四个地方（Users & Groups 拆三处、Battery 拆三处、Privacy & Security 拆四处），用户会找不到。
2. **键盘可导航性退化**："System Settings 不如旧的 System Preferences 那样可用键盘导航，这可能是无障碍问题。"
3. **对比度下降**：灰背景 + 灰按钮，让人分不清哪些可点。

对照到 SwiftInstall：**清单 → 目录 → 体检 → 执行** 这条链路里的对象（一个包）在四个视图都要能找到"我在哪、它现在什么状态"，不能各视图各说一套。

---

## 4. 布局规范

### 4.1 分栏与窗口尺寸

| 项 | 值 | 依据 |
|---|---|---|
| 侧栏是否可隐藏 | 应该可以，且提供菜单命令（View > Show/Hide Sidebar）+ 工具栏按钮 | ［官方］<https://developer.apple.com/design/human-interface-guidelines/sidebars> |
| 侧栏宽度 | **未查到**官方 px 值（HIG 只给 small/medium/large 三档概念，取决于整体尺寸） | ［官方］同上 |
| 侧栏实测占比 | Applite 官方截图里侧栏约占窗口宽度 **17%**（≈1/5） | ［实测］<https://raw.githubusercontent.com/milanvarady/Applite/main/docs/screenshots/discover-light.png> |
| 分割线 | **1pt** 细线 | ［官方］<https://developer.apple.com/design/human-interface-guidelines/split-views> |
| 分栏比例 | HIG 只在 tvOS 段落给了"默认 1/3 + 2/3"，**不能当 macOS 通则** | ［官方］同上（注意适用范围） |
| 内容密度总原则 | "利用大屏在**更少的嵌套层级**里呈现更多内容、减少模态，同时保持舒适的信息密度" | ［官方］<https://developer.apple.com/design/human-interface-guidelines/designing-for-macos> |

### 4.2 间距刻度：4 还是 5？

- **HIG 不给间距刻度**。［未查到］（HIG 的 layout 页只讲层级、对齐、分组、渐进披露，没有任何 4/8/5/10 的数值。）［官方］<https://developer.apple.com/design/human-interface-guidelines/layout>
- SwiftInstall 现有设计系统已经定了 **4 / 8 / 12 / 16 / 20 / 24 / 32**——这是 4 的倍数（等价于 8 的倍数 + 半步 4），与 macOS 界面里 20pt 段落间距、4pt 微调的常见做法相容。**继续用它，不要中途改成 5/10**：混用两套刻度是"看起来差一点但说不出哪里差"的头号来源。［建议］（内部依据：`docs/DESIGN-SYSTEM.md` §二）

### 4.3 行高密度（列表 / 卡片）

| 场景 | 行高 | 说明 | 依据 |
|---|---|---|---|
| 紧凑列表（目录、搜索结果） | **36px** | 单行标题 + 尾部动作 | ［建议］ |
| 标准列表（清单条目） | **44px** | 图标 20 + 标题 13 + 次要 12 + 尾部按钮 | ［建议］ |
| 双行列表（标题 + 副标题） | **64px** | 对应 Applite 目录项形态 | ［实测］Applite 截图 |
| 设置行 / 表单行 | **40–48px** | 行内控件右对齐 | ［建议］ |
| 触控/大目标下限 | **44px** | 与现有设计系统红线一致 | ［建议］·内部 `docs/INTERACTION-DESIGN.md` §五 |

**密度原则的来源**：HIG 说列表/表格要"保持条目文案简短，让行内容舒适易读；若每条内容很长，就只列标题、让详情去承载正文"。这等于官方支持"清单行只放 1 行标题 + 1 行元数据，长文进详情"。［官方］<https://developer.apple.com/design/human-interface-guidelines/lists-and-tables>

### 4.4 留白策略

- **对齐与缩进必须有意为之**：人对齐就认为相关，缩进就认为从属——"用对齐和缩进传达层级"。［官方］<https://developer.apple.com/design/human-interface-guidelines/layout>
- **分组三选一**：负空间 / 容器形状 / 分割线。三者混着用会互相削弱；SwiftInstall 建议**发丝线 + 负空间**，不用卡片边框堆层次。［官方］同上
- **渐进披露**：内容太多时用折叠/菜单/嵌套视图，而不是把一屏塞满。［官方］同上

### 4.5 内容最大宽度

- **未查到**任何一家公布"内容最大宽度"数值（Raycast 是固定尺寸小窗、Linear 是全宽自适应、Setapp 是流式网格）。［未查到］
- HIG 只给原则：窗口要能自由缩放，布局要随尺寸变化保持熟悉感。［官方］<https://developer.apple.com/design/human-interface-guidelines/layout>
- **本文建议**：列表/网格区不限宽（跟随窗口）；**阅读型文本**（说明、报告正文、迁移指南）限 `max-width: 68ch ≈ 720px`；统计/结果汇总块限 `1080px` 并居中。理由：一行超过 ~80 字符，回行时眼睛容易丢行（这是排版通识，非 HIG 条文）。［建议］

---

## 5. 字体规范

### 5.1 macOS 内置文本样式：官方精确值

这是本文最有价值的一张表——Apple 直接给了 pt 与行高，可以 1:1 映射成 px（1pt 按 1px 处理，macOS 逻辑点即 CSS px）。［官方］<https://developer.apple.com/design/human-interface-guidelines/typography>

| 文本样式 | 字重 | 字号 (pt) | 行高 (pt) | 强调时字重 |
|---|---|---|---|---|
| Large Title | Regular | 26 | 32 | Bold |
| Title 1 | Regular | 22 | 26 | Bold |
| Title 2 | Regular | 17 | 22 | Bold |
| Title 3 | Regular | 15 | 20 | Semibold |
| Headline | Bold | 13 | 16 | Heavy |
| **Body** | Regular | **13** | **16** | Semibold |
| Callout | Regular | 12 | 15 | Semibold |
| Subheadline | Regular | 11 | 14 | Semibold |
| Footnote | Regular | 10 | 13 | Semibold |
| Caption 1 | Regular | 10 | 13 | Medium |
| Caption 2 | Medium | 10 | 13 | Semibold |

配套的硬指标：

- macOS **默认字号 13pt，最小 10pt**。［官方］同上
- **避免 Light/Thin/Ultralight 字重**，只用 Regular / Medium / Semibold / Bold。［官方］同上
- **尽量减少字体家族数量**——混用多种字体会破坏层级、让界面显得不一致。［官方］同上
- macOS **不支持 Dynamic Type**（那是 iOS/iPadOS/tvOS/visionOS/watchOS 的机制）。［官方］同上 —— 对我们的意义：网页可以放心用固定 px，但仍应尊重浏览器的缩放。

### 5.2 建议的 SwiftInstall 字号层级（收敛到 6 级）

现有设计系统已有"衬线标题 / 无衬线正文 / 等宽代码"三族。建议把 web GUI 的字号压到 6 级，全部落在官方表格的格子上：

| 层级 | 字号 / 行高 | 字重 | 用途 | 取自已 |
|---|---|---|---|---|
| `--fs-display` | **32 / 36** | Semibold，`tabular-nums` | 体检报告大数字、结果汇总（"已装 12 / 失败 1"） | ［建议］（介于 Large Title 之上，仅数字） |
| `--fs-title` | **22 / 26** | Semibold | 视图大标题（"清单"、"目录"） | Title 1 ［官方］ |
| `--fs-section` | **15 / 20** | Semibold | 分组标题（"Categories"、"可替换项"） | Title 3 ［官方］ |
| `--fs-headline` | **13 / 16** | Semibold | 行标题、卡片标题、按钮 | Headline ［官方］ |
| `--fs-body` | **13 / 16** | Regular | 正文、次要描述 | Body ［官方］ |
| `--fs-caption` | **11 / 14** | Regular / Medium | 标签、时间、快捷键提示、分组 overline | Subheadline ［官方］ |

> 上表"取自已"列的 Title 1 / Title 3 / Headline / Body / Subheadline 数值，全部取自 HIG macOS 内置文本样式表：［官方］<https://developer.apple.com/design/human-interface-guidelines/typography>

注意：**不要用 10pt（Footnote/Caption）做常规信息**，只留给"永远可以忽略"的东西；现有产品里 10pt 常常变成不可读的灰字。

### 5.3 中西文混排

- **官方依据（W3C，不是 Apple）**：汉字与西文字母/阿拉伯数字之间，使用**不超过 1/4 个汉字宽的字距或空白**；西文出现在行首或行尾时不需要额外加空白。［官方］<https://www.w3.org/TR/clreq/>（§6.1.4 / §6.2.3「西文使用比例字体时的混排处理」）
- **没有查到** Apple 的中英混排规范（HIG typography 只讲 SF/NY 与语言支持范围）。［未查到］
- 实操三条［建议］：
  1. **文案层加空格**：源码里直接写 `安装 Chrome 后再体检`、`来自 Homebrew Cask`。比 CSS 自动插空可靠，且能进 grep/翻译。
  2. **数字与单位用 thin space（U+2009）或 NBSP**：`12 MB`、`3 项`，避免断行时数字与单位分家。
  3. **中文不加负字距**：`letter-spacing: 0`；只有全大写拉丁 overline（如 `CATEGORIES`）用 `0.04em` 正字距。中文标题靠字号和字重拉层级，不靠字距。

### 5.4 字体栈（可直接用）

```
--sans: -apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC",
        "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans SC", sans-serif;
--serif: "Iowan Old Style", "New York", Palatino, "Songti SC",
         "Noto Serif SC", Georgia, serif;      /* 仅标题/品牌语气 */
--mono: ui-monospace, "SF Mono", Menlo, Consolas, "Noto Sans Mono", monospace;
```

依据：HIG 明确 macOS 系统字体是 **SF Pro**，NY 可用于 Mac Catalyst；文本样式与系统字体配合时自动获得正确字重/字号匹配。［官方］<https://developer.apple.com/design/human-interface-guidelines/typography>
现有 `docs/DESIGN-SYSTEM.md` 已经接近这套，补 **Microsoft YaHei**（Windows 端）即可——SwiftInstall 是 macOS/Windows 双端。

### 5.5 数字对齐

统计、计数、进度百分比、版本号、包大小一律 `font-variant-numeric: tabular-nums`。理由不是官方条文，而是列表里数字跳动会抖动列宽。［建议］（现有设计系统 §二「动态字体」已含此条）

---

## 6. 动效规范

### 6.1 先说清楚：HIG 不给数值

HIG Motion 页的全文是原则，没有任何 ms 或 cubic-bezier。可提炼的 5 条硬规则［官方］<https://developer.apple.com/design/human-interface-guidelines/motion>：

1. **有目的才动**，不要为了动而动；多余动画会让人分心甚至生理不适。
2. **动效必须可选**：不能把动效当成传达关键信息的唯一手段，要有替代（视觉/文字/触觉）。
3. **反馈动效要短、要准**："简短的反馈动画显得轻，且常常比夸张动画更有效。"
4. **高频 UI 交互不要加动效**："在 app 里，一般避免给频繁发生的 UI 交互加动效。"
5. **允许取消**："尽量不要让人必须等动画播完才能操作，尤其是他们会反复经历的动画。"

无障碍侧还有一条量化要求：开启 Reduce Motion 时，要**减少自动与重复动画，包括缩放与周边视野运动**，具体做法包括**把 x/y/z 轴位移换成淡入淡出**。［官方］<https://developer.apple.com/design/human-interface-guidelines/accessibility>

### 6.2 可引用的数值基准（跨平台，非 Apple）

在找不到 Apple 数值的情况下，用 Material 3 的 token 当"刻度尺"是合理的——它是公开的、有 CSS 值的规范：

| 类型 | 值 | 来源 |
|---|---|---|
| 标准缓动 | `cubic-bezier(0.2, 0, 0, 1)` | ［官方］<https://m3.material.io/styles/motion/easing-and-duration/tokens-specs> |
| 强调减速（进场/展开） | `cubic-bezier(0.05, 0.7, 0.1, 1)` | 同上 |
| 强调加速（退场/收起） | `cubic-bezier(0.3, 0, 0.8, 0.15)` | 同上 |
| 短时长刻度 | 50 / 100 / 150 / 200 ms | 同上 |
| 中时长刻度 | 250 / 300 / 350 / 400 ms | 同上 |
| 长时长刻度 | 450 / 500 / 550 / 600 ms | 同上 |

（该页同时注明：M3 Expressive 之后组件动效转向弹簧物理，缓动/时长系统仅用于转场与未迁移的产品——所以我们**只借它的数值刻度，不借它的世界观**。）

### 6.3 给 SwiftInstall 的动效表（本文建议）

现有设计系统已定 `120 / 200 / 320 / 520ms` + `cubic-bezier(.22,.61,.36,1)`。下表在这套刻度上细化到"哪个交互用哪个"：

| 交互 | 时长 | 缓动 | 属性 | 说明 |
|---|---|---|---|---|
| hover / focus 环 | **90–120ms** | `ease-out` | `background-color`, `border-color`, `box-shadow` | 高频，必须几乎无感（HIG 规则 4） |
| 列表行选中 | **120ms** | `cubic-bezier(.22,.61,.36,1)` | `background-color` | 不做位移 |
| 侧栏切换视图 | **180ms** | `cubic-bezier(.2,0,0,1)` | 主区 `opacity` 0→1 + `translateY(4px)`→0 | 同层切换，**不横向滑动**（滑动会被读成"层级"） |
| 打开详情列（右侧） | **240ms** | `cubic-bezier(.05,.7,.1,1)`（减速） | `transform: translateX(16px)→0`, `opacity` | 从右进 = 从属层；关闭用 **200ms** + 加速曲线，退得比进快 |
| 命令面板 `⌘K` | **120ms** 淡入 + `scale(.98)→1` | `cubic-bezier(.2,0,0,1)` | `opacity`, `transform` | 高频；不要弹跳、不要遮罩渐暗超过 120ms |
| 抽屉 / sheet | **320ms** | `cubic-bezier(.05,.7,.1,1)` | `translateY(12px)→0`, `opacity` | 低频 |
| 执行进度条宽度 | **200ms linear** | linear | `width` 或 `transform: scaleX` | 线性才诚实；抖动/弹性会让人误判进度 |
| 首次体检 Scan→Report | **480–520ms** | `cubic-bezier(.22,.61,.36,1)` | shared-element（环 → 报告卡） | **只做一次**，之后同流程 200ms |
| 完成态确认（勾选 → 对勾） | **160ms** | `cubic-bezier(.2,0,0,1)` | `stroke-dashoffset` | 不缩放、不弹跳 |
| 错误行出现 | **200ms** | `ease-out` | `opacity` + 左侧 2px 红条淡入 | **不做抖动**（shake 属"装饰性动效"，违反 HIG 规则 1） |

### 6.4 层级切换怎么表达空间关系

依据 HIG 的两条原则——"反馈动效要跟随人的手势与预期"、"如果从顶部滑下来的视图不能横向滑走"（方向语义要一致）［官方］<https://developer.apple.com/design/human-interface-guidelines/motion>：

| 语义 | 视觉表达 | 反例 |
|---|---|---|
| **同层切换**（清单 ↔ 目录 ↔ 体检） | 交叉淡入 + 4px 纵向位移；侧栏选中态立即变 | 横向 slide（会被误读为"进入子层级"） |
| **进入下一层**（列表 → 单品详情） | 从右侧进入 / 详情列展开；前进 240ms | 从底部升起（那是 sheet 的语义） |
| **退出当前层** | 反向、且**更快**（200ms），或直接淡出 | 与进入同速（会显得粘滞） |
| **模态/临时任务**（⌘K、导入导出） | 从中间轻微 `scale(.98→1)` + 淡入；`Esc` 立即消失 | 全屏遮罩 + 长动画 |
| **阻塞前置**（后端未装） | 覆盖层，无进出动画（它就是当前状态） | 弹 alert |

### 6.5 列表 stagger（错峰进场）

- **只在"内容整体换掉"时用**（切视图、搜索结果首次返回、体检报告出结果），**不在滚动、不在每行更新时用**。［建议］，依据 HIG 规则 4（高频不加动效）。
- 参数：每项延迟 **24ms**，单项 **160ms**，**最多 8 项参与**（第 9 项起延迟为 8×24=192ms 封顶），总时长不超过 **~400ms**。
- 为什么封顶：60 项 × 24ms = 1.44s，用户会盯着最后一行动不了手，违反 HIG 规则 5（"不要让人等动画"）。
- 反向（删除/移除）：**不 stagger**，直接重新布局（`transform` 过渡 160ms）。

### 6.6 reduced-motion 降级矩阵

| 原效果 | `prefers-reduced-motion: reduce` 下 |
|---|---|
| 位移/滑动/缩放 | **全部改成淡入淡出**（HIG 原话：把 x/y/z 轴转场换成 fades）［官方］<https://developer.apple.com/design/human-interface-guidelines/accessibility> |
| stagger | 取消，全部同时出现 |
| 进度条流动/扫光 | 保留（它传达信息，不是装饰），但去掉循环辉光 |
| 数字滚动/计数上涨 | 直接显示终值 |
| 骨架屏 shimmer 扫光 | 静态灰块 |
| 首次仪式（520ms） | 120ms 淡入 |
| 时长 | 全局不超过 **120ms**，或 `0ms`（直切） |

现有设计系统已声明这条红线（`docs/INTERACTION-DESIGN.md` §五），继续保持。

---

## 7. 交互状态机

### 7.1 六个状态，一张图

```
                 ┌───────────────┐
   首次进入 ────► │  ① 空 Empty   │  为什么空 + 一个动作 + 一条替代路径
                 └───────┬───────┘
                         │ 选清单 / 输入查询 / 点"开始"
                         ▼
                 ┌───────────────┐
                 │ ② 骨架 Skeleton│  仅当等待 > 300ms 才出现（否则闪一下更差）
                 └───────┬───────┘
                         ▼
        ┌────────►┌───────────────┐
        │         │ ③ 有数据 Ready │  ← 主工作态，键盘可全操作
        │         └───────┬───────┘
        │                 │ ↵ / 点主按钮
        │                 ▼
        │         ┌───────────────┐   不可逆？──是──► 确认（alert 或行内两步）
        │         │ ④ 执行中 Running│                    │
        │         └───┬───────┬───┘◄───────────────────┘
        │             │       │
   "返回编辑"         ▼       ▼
        └───────┌────────┐ ┌──────────────┐
                │⑤ 完成   │ │⑥ 部分失败     │  汇总 + 逐项状态 + 重试失败项 + 复制日志
                └────────┘ └──────────────┘
```

### 7.2 每个状态怎么表达

| 状态 | 界面表达 | 依据/参考 |
|---|---|---|
| **① 空** | 居中：一句标题 + 一句"为什么现在是空的" + **一个**主按钮；不要三四个并列选项 | Raycast 的 `EmptyView` 有 `icon` / `title` / `description` / `actions` 四个槽位，就是这套结构［一手］<https://developers.raycast.com/api-reference/user-interface/list> |
| **② 骨架** | 只在首屏加载用；结构必须与真实内容同形（同高度行、同列宽） | ［建议］；HIG 无骨架屏规范［未查到］ |
| **③ 有数据** | 列表 + 右侧详情；所有动作有键盘路径；尾部动作按"主/次/更多"分层 | Raycast：`↵` 主操作、`⌘K` 全部动作、`List.Item.accessories` 放右侧状态［一手］<https://manual.raycast.com/action-panel> |
| **④ 执行中** | **determinate 优先**；逐项行内进度 + 总计；**必须能暂停/取消**；进度条不停滞 | HIG 进度指示器：优先确定型、如实反映进度、别让指示器停住、可行时让用户中止［官方］<https://developer.apple.com/design/human-interface-guidelines/progress-indicators> |
| **⑤ 完成** | 汇总一句话（成功 N / 跳过 M / 失败 K）+ 逐项结果 + "复制日志" | 同上（"跨 5 秒到 90% 再花 5 分钟收尾会让人觉得被骗"——所以汇总要诚实分项） |
| **⑥ 失败** | 失败项**留在原位**并标红，提供"重试失败项"；不要整页跳错误页 | HIG：进程停住时要给出"发生了什么 + 能做什么"［官方］同上 |

### 7.3 空态 vs 加载态的优先级（一条可直接照抄的硬规则）

Raycast 明确规定：**当 `isLoading` 为真、且搜索框为空时，永远不显示 EmptyView**。［一手］<https://developers.raycast.com/api-reference/user-interface/list>

翻译成我们的规则：**加载中不要先闪一下"没有结果"**。判定顺序必须是
`在执行? → 在加载? → 查询为空? → 无匹配? → 真空状态(首次)`，只有最后两个才显示空文案，且两者文案要不同（"没有匹配『xxx』，试试 ⌘K 换关键词" vs "还没有清单，从目录开始建一个"）。

### 7.4 不可逆操作的确认策略

HIG Alerts 给了非常实用的分级，直接照抄［官方］<https://developer.apple.com/design/human-interface-guidelines/alerts>：

| 情形 | 该怎么做 | 依据（HIG 原意） |
|---|---|---|
| 常见、且可撤销的破坏性动作 | **不弹窗**；做完了给撤销 | "不要为常见、可撤销的动作弹 alert，即使它是破坏性的" |
| 少见、且不可撤销的破坏性动作 | **弹 alert**，按钮用动词（"卸载并删除数据"），不要用 OK | "少见且不可撤销时要弹，以防误触" |
| 用户**主动选择**的破坏性动作 | 不标红、允许 `Return` 直接确认 | "当人主动选择了破坏性动作（如清空废纸篓），alert 不该再给它 destructive 样式" |
| 中断会有副作用（丢进度） | 弹 alert **说明后果**，并给"取消/继续" | 进度指示器页："当中止会丢进度时，用 alert 说明并可确认中止或恢复" |
| 纯信息 | 不弹窗，就地显示 | "不要只为了提供信息而弹 alert" |
| 启动时的问题（如网络不通） | 不弹窗；显示缓存/占位 + 一个不打扰的标签 | "不要在启动时弹 alert" |
| 按钮布局 | 默认/最可能选的放**右侧**（或堆叠时下方）；Cancel 放左侧；**Cancel 不能是默认** | 同上 |
| 快捷键 | `Esc` 或 `⌘.` 取消 | 同上（表格里明确列了 macOS 的 Esc / Command-Period） |

**映射到 SwiftInstall**：

| 操作 | 可逆性 | 策略 |
|---|---|---|
| 安装（单个/批量） | 可逆但耗时 | **不弹确认**，直接进执行页；执行页有"取消" |
| 跳过已安装 / 覆盖已安装 | 改变结果 | 执行前在**行内**给出选择（分段：跳过 / 重装 / 升级），不弹窗 |
| 卸载（尤其带 `--zap` 清数据） | 部分不可逆 | 弹 alert；按钮写"卸载并删除配置"；`Cancel` 在左 |
| 清空清单 / 删除预设 | 可撤销 | 不弹窗，做 + 5s 撤销条 |
| 中断执行中队列 | 会丢进度 | 弹 alert 说清"已完成的 N 项会保留，未完成的将取消" |
| 切换镜像源 | 影响后续所有安装 | 不弹窗，但执行页顶部常驻显示当前源（状态而非警告） |

---

## 8. 反面清单（这些产品明确避免什么）

| # | 反面做法 | 依据（原文要点） | 来源 | SwiftInstall 对策 |
|---|---|---|---|---|
| 1 | 默认行为是开新窗口 | "避免把开新窗口当成默认行为" | ［官方］[windows](https://developer.apple.com/design/human-interface-guidelines/windows) | 全流程单窗口；只在"分享/对比"这类辅助任务开窗 |
| 2 | 自定义窗口边框/控件，仿系统外观 | "不要做自定义窗口 UI，也别试图复制系统外观" | ［官方］同上 | 不做 fake traffic light；若需桌面壳再议 |
| 3 | 把关键信息或关键动作放窗口底部 | "人常把窗口移到底边超出屏幕" | ［官方］[windows](https://developer.apple.com/design/human-interface-guidelines/windows)、[layout](https://developer.apple.com/design/human-interface-guidelines/layout)、[sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars) | 取消按钮同时出现在工具栏；底部只放**被动**信息（计数/进度） |
| 4 | 侧栏做到三级以上 | "侧栏一般不超过两级层级；更深请用分栏视图" | ［官方］[sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars) | 侧栏只有"工作台/系统"两组，深层用列表+详情 |
| 5 | 侧栏底部放关键项 | "避免在侧栏底部放关键信息或动作" | ［官方］同上 | 侧栏底部只放版本号/后端状态（被动） |
| 6 | 给高频交互加动画 | "一般避免给频繁发生的 UI 交互加动效" | ［官方］[motion](https://developer.apple.com/design/human-interface-guidelines/motion) | 行 hover 90–120ms、无位移；列表滚动零动效 |
| 7 | 让人必须等动画播完 | "尽量不让人等动画完成才能操作" | ［官方］同上 | 所有过渡可打断/可跳过；`Esc` 立刻生效 |
| 8 | 用动效作为唯一信息通道 | "不能把动效当成传达关键信息的唯一方式" | ［官方］同上 | 进度同时有文字"N/M"和百分比 |
| 9 | tab/分段控件放动作 | "tab bar 用于导航，不用于动作" | ［官方］[tab-bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars) | 分段只切"列表/网格""全部/已装" |
| 10 | 隐藏或禁用 tab 项 | "不要禁用或隐藏 tab 按钮，即使内容不可用" | ［官方］同上 | 某视图无内容时给空态解释，不下架入口 |
| 11 | 为常见可撤销操作弹确认 | "不要为常见、可撤销的动作弹 alert" | ［官方］[alerts](https://developer.apple.com/design/human-interface-guidelines/alerts) | 见 §7.4 分级表 |
| 12 | 用 OK 当确认按钮标题 | "OK 的含义可能不清楚……用 Erase/Clear/Delete 这类具体动词" | ［官方］同上 | 按钮永远是动词 |
| 13 | 一启动就弹 alert | "不要在 app 启动时弹 alert" | ［官方］同上 | 后端缺失用**覆盖层**（Applite 做法），不用 alert |
| 14 | 厚分割线 | "优先用 1pt 细分割线" | ［官方］[split-views](https://developer.apple.com/design/human-interface-guidelines/split-views) | 1px 发丝线 |
| 15 | Light 字重 + <10pt 小字 | "避免 Light 系字重""macOS 最小 10pt" | ［官方］[typography](https://developer.apple.com/design/human-interface-guidelines/typography) | 只用 Regular/Medium/Semibold；正文 13px |
| 16 | 多字体家族混排 | "尽量减少字体家族数量" | ［官方］同上 | 衬线只给视图大标题与品牌语气 |
| 17 | 设置项塞进主界面 | "设置应进 App 菜单 + `⌘,`；任务型选项就地放在任务里" | ［官方］[settings](https://developer.apple.com/design/human-interface-guidelines/settings) | 设置走 `⌘,`；"跳过已装""镜像源"留在执行页 |
| 18 | 工具栏里塞设置按钮 | "不要往窗口工具栏加设置按钮，会挤掉常用命令" | ［官方］同上 | 同上 |
| 19 | 重新分组却不保留旧路径 | 系统设置把 Users & Groups 拆三处、Battery 拆三处，被评测点名"更找不到" | ［二手］[Ars Technica](https://arstechnica.com/gadgets/2022/10/macos-13-ventura-the-ars-technica-review/) | 重设计时一个概念**只有一个家**；旧入口保留转发 |
| 20 | 牺牲键盘可导航性换视觉 | "System Settings 不如旧版可用键盘导航，可能是无障碍问题" | ［二手］同上 | 侧栏全键盘可达（↑↓ + ↵），焦点环 2px 可见 |
| 21 | 灰底灰字低对比 | "灰背景与灰按钮对比不足，分不清是否可点" | ［二手］同上 | 正文对比 ≥4.5:1；可点元素必须有边框或底色差异 |
| 22 | 每个卡片/行各弹一个 alert | Applite 明确写了"一个窗口只有一处 alert 出口，绑在窗口根，绝不在重复视图里绑"（那是真实 bug 修复记录） | ［一手］Applite `CLAUDE.md` | 全局单一 toast/alert 通道 |
| 23 | 空态与加载态同屏打架 | Raycast：`isLoading` 且查询为空时**永不**显示 EmptyView | ［一手］[Raycast List](https://developers.raycast.com/api-reference/user-interface/list) | 见 §7.3 |
| 24 | 进度指示器原地停住 | "停住的指示器会被当成卡死/崩溃" | ［官方］[progress-indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators) | 至少有心跳文本（"正在下载 3/12"） |

---

## 9. 可直接落地到 SwiftInstall 的具体建议

### 9.1 导航结构（最终决议）

**单外壳三区 + 一个状态条**，不做多页面跳转：

```
┌ 工具栏（52px）：[侧栏开关] 视图标题 ······· [全局搜索 ⌘K] [主按钮：开始安装 (3)]
├ 侧栏（240px）：工作台（清单 / 目录 / 体检）· 系统（预设 / 设置 ⌘,）· 底部：后端状态
├ 主区（自适应）：当前视图；右侧可开详情列（340px，1px 分割）
└ 状态条（32px）：被动信息（当前源 · 已选 N · 上次体检时间）＋ 执行中显示"3/12 · 取消"
```

- 视图切换**只换主区**，侧栏与工具栏不重建（这是"单一外壳"的关键，也是 HIG"保持定向感"的落法）。［官方］[sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars)
- 详情**并置**不跳转（Raycast `isShowingDetail` 模式）。［一手］[Raycast List](https://developers.raycast.com/api-reference/user-interface/list)
- "执行"不是一个侧栏项，而是**主区的一个状态**（`mode: 'run'`）；可最小化为状态条，此时侧栏仍可用（但主区禁止再挑选安装，避免队列歧义）。［建议］

### 9.2 间距 / 字号 / 行高 / 动效：可直接抄进 CSS 的 token

```css
:root{
  /* ── 间距：4 的倍数，沿用现有设计系统 ── */
  --sp-1: 4px;  --sp-2: 8px;  --sp-3: 12px; --sp-4: 16px;
  --sp-5: 20px; --sp-6: 24px; --sp-7: 32px; --sp-8: 48px;

  /* ── 结构尺寸 ── */
  --toolbar-h: 52px;
  --sidebar-w: 240px;      /* 200–300 之间可拖；<900px 窗口自动收起 */
  --detail-w: 340px;       /* 280–420 */
  --statusbar-h: 32px;
  --hairline: 1px;         /* HIG: thin divider = 1pt */

  /* ── 行高密度 ── */
  --row-h-compact: 36px;
  --row-h: 44px;
  --row-h-two-line: 64px;
  --touch-min: 44px;

  /* ── 字号（映射 HIG macOS 文本样式）── */
  --fs-display: 32px; --lh-display: 36px;  /* 仅数字，tabular-nums */
  --fs-title:   22px; --lh-title:   26px;  /* Title 1 */
  --fs-section: 15px; --lh-section: 20px;  /* Title 3 */
  --fs-headline:13px; --lh-headline:16px;  /* Headline */
  --fs-body:    13px; --lh-body:    16px;  /* Body */
  --fs-caption: 11px; --lh-caption: 14px;  /* Subheadline */

  /* ── 圆角 / 描边 ── */
  --r-1: 6px; --r-2: 10px; --r-3: 14px;

  /* ── 动效 ── */
  --dur-hover: 120ms;
  --dur-fast:  160ms;
  --dur-view:  180ms;   /* 同层视图切换（见 §6.3） */
  --dur-base:  200ms;
  --dur-panel: 240ms;   /* 进 */
  --dur-exit:  200ms;   /* 出，比进快 */
  --dur-sheet: 320ms;
  --dur-rite:  520ms;   /* 仅首次仪式 */

  --ease-brand: cubic-bezier(.22,.61,.36,1);   /* 现有主曲线 */
  --ease-std:   cubic-bezier(.2,0,0,1);        /* 同层切换 */
  --ease-in:    cubic-bezier(.05,.7,.1,1);     /* 进场 */
  --ease-out:   cubic-bezier(.3,0,.8,.15);     /* 退场 */

  --stagger: 24ms;     /* 每项 */
  --stagger-max: 8;    /* 超过 8 项不再累加 */
}
@media (prefers-reduced-motion: reduce){
  :root{ --dur-hover:0ms; --dur-fast:0ms; --dur-base:120ms;
         --dur-view:120ms; --dur-panel:120ms; --dur-exit:0ms; --dur-sheet:120ms;
         --dur-rite:120ms; --stagger:0ms; }
}
```

### 9.3 视图 → 主区状态映射（一棵状态树，不要路由跳页）

| `state.view` | 主区渲染 | 侧栏高亮 | 工具栏主按钮 |
|---|---|---|---|
| `bundles` | 清单列表（左）+ 清单内容（右）或单列 | 清单 | 开始安装 (N) |
| `catalog` | 搜索结果列表 + 右侧详情列 | 目录 | 加入清单 (N) |
| `health` | 报告：概览数字 → 问题分组 → 建议动作 | 体检 | 重新体检 |
| `presets` | 预设列表 + 导入/导出 | 预设 | 保存当前清单 |
| `run` | 队列 + 进度 + 日志（覆盖主区，侧栏保留但降权） | —（不高亮） | 取消 / 完成 |

### 9.4 键盘映射（对齐 Raycast / Linear 已有肌肉记忆）

| 键 | 动作 | 参照 |
|---|---|---|
| `⌘K` | 命令面板（所有动作 + 跳转 + 作用域前缀） | Raycast 动作面板［一手］[manual](https://manual.raycast.com/action-panel) |
| `⌘1`–`⌘5` | 切到 清单/目录/体检/预设/执行 | ［建议］数字键切视图是通行做法；**Linear/Raycast 官方文档未记载具体键位**［未查到］ |
| `/` 或 `⌘F` | 聚焦搜索（`/` 全库、`⌘F` 当前视图内过滤） | Linear：`/` 打开搜索、`⌘F` 在当前视图内找［一手］[search](https://linear.app/docs/search) |
| `↵` | 主操作（安装 / 加入清单） | Raycast：`↵` 运行主操作［一手］[manual](https://manual.raycast.com/action-panel) |
| `⌘↵` | 执行整个清单 | Raycast：`⌘↵` 提交表单（同键位语义）［一手］[manual](https://manual.raycast.com/action-panel) |
| `X` / `Shift+X` | 选中一项 / 连续多选 | Linear［一手］[board-layout](https://linear.app/docs/board-layout) |
| `Space` | 切换当前行勾选 | ［建议］（列表通例） |
| `Esc` | 关面板 → 清搜索 → 恢复上次选中（三级） | Raycast `Esc` 弹栈［一手］[action-panel](https://manual.raycast.com/action-panel)；Applite 恢复 `lastSelection`［一手］[CLAUDE.md](https://github.com/milanvarady/Applite/blob/main/CLAUDE.md) |
| `⌘.` | 中止执行 | HIG alerts 列的 macOS 取消键［官方］[alerts](https://developer.apple.com/design/human-interface-guidelines/alerts) |
| `⌥↑/⌥↓` | 清单内上移/下移 | Linear 的 `⌥⇧↑↓` 变体［一手］[board-layout](https://linear.app/docs/board-layout) |
| `⌘,` | 设置 | HIG［官方］[settings](https://developer.apple.com/design/human-interface-guidelines/settings) |

**命令面板的作用域前缀**（Linear 的做法，成本极低、收益很高）：`i␣` 只搜清单项、`p␣` 只搜预设、`c␣` 只搜目录（cask/formula）、`h␣` 只搜体检项。Linear 原文：`i` + 空格聚焦 issue 结果，`p` 项目、`u` 用户、`t` 团队、`l` 标签、`f` 收藏、`d` 文档。［一手］[search](https://linear.app/docs/search)

### 9.5 迁移路径（现有页面 → 新结构）

| 现有 | 新归属 | 动作 |
|---|---|---|
| `index.html`（主 GUI） | 视图「清单」+ 工具栏 | 拆出侧栏/工具栏为主壳组件 |
| `toollists.html` | 视图「目录」 | 保留 FTS 搜索；加右侧详情列 |
| `audit.html` | 视图「体检」 | 改成同屏三段（扫描→报告→建议），去掉跳转 |
| `health.html` | 并入「体检」的"环境"分组 | 不单独成页（同一概念只留一个家，见反面清单 #19） |
| `swap.html` | 「体检」报告里的"可替换"分组 | 保留滑卡，但作为分组内的交互模式 |
| `share.html` | `⌘K` 的"导出/分享"动作 + sheet | 不占侧栏 |
| `cmdk.js` | 提到主壳层，作为全局组件 | 加作用域前缀 |

---

## 10. 单外壳线框图（推荐布局）

> 线框图按「中文占 2 个字符宽」对齐，请在等宽字体下阅读（GitHub / Obsidian / 编辑器预览均可）。

```
┌─────────────────────┬──────────────────────────────────────────────┬────────────────────┐
│ SwiftInstall                     Cmd-K 搜索或输入命令      [重新体检] [开始安装 3]      │
├─────────────────────────────────────────────────────────────────────────────────────────┤
│ 搜索清单/预设       │ 清单                            Cmd-1        │ Chrome             │
│                     │                                              │ ─────────────      │
│ 工作台              │ ┌──────────────────────────────────────┐     │ Google Chrome      │
│  > 清单        3    │ │ [x] Google Chrome  cask·已装·最新    │     │ cask               │
│    目录             │ │ [x] Visual Studio Code  cask·有更新  │     │ 版本 131.0         │
│    体检        !2   │ │ [ ] Raycast        cask·未装         │     │ 来源 Homebrew      │
│                     │ │ [x] iTerm2         cask·已装         │     │                    │
│ 系统                │ │ [ ] Docker Desktop cask·未装·需 sudo │     │ 依赖 3             │
│    预设             │ │ [!] Figma          cask·安装失败     │     │ 大小 420 MB        │
│    设置      Cmd-,  │ └──────────────────────────────────────┘     │                    │
│                     │                                              │ [加入清单]         │
│ ──────────          │ 已选 3 项 · 预计 6 分 12 秒 · 源 USTC        │ [Cmd-K 更多动作]   │
│ 后端 brew 就绪      │                                              │                    │
│ 版本 0.4.2          │                                              │                    │
├─────────────────────┴──────────────────────────────────────────────┴────────────────────┤
│ 已选 3 · 上次体检 2 小时前 · 2 项建议         执行中 3/12   [取消]                      │
└─────────────────────────────────────────────────────────────────────────────────────────┘
   <---- 240px ---->          <--- 自适应 --->          <--- 340px 可关 --->
```

**主区同一位置的六种状态**（切换而不是跳页）：

```
① 空                       ② 骨架                       ③ 有数据
┌────────────────────┐   ┌────────────────────┐   ┌──────────────────────────┐
│                    │   │ ###############    │   │ [x] Chrome        已装   │
│      （图标）      │   │ #############      │   │ [x] VSCode        有更新 │
│    还没有清单      │   │ ###############    │   │ [ ] Raycast       未装   │
│    从目录挑几个    │   │ #############      │   │ [ ] Docker        需权限 │
│    [ 打开目录 ]    │   │ #############      │   │ [ ] Figma         失败   │
│                    │   │                    │   │                          │
└────────────────────┘   └────────────────────┘   └──────────────────────────┘

④ 执行中                                   ⑤ 完成 / ⑥ 部分失败
┌──────────────────────────────────┐   ┌──────────────────────────────────┐
│ 正在安装 3 / 12                  │   │ 成功 9    跳过 2    失败 1       │
│ ##############---------  25%     │   │ ─────────────────────────────    │
│ [v] Chrome        完成           │   │ [v] Chrome        12s            │
│ [v] VSCode        完成           │   │ [x] Docker        需要管理员权限 │
│ [>] iTerm2        下载中 45%     │   │   [ 重试失败项 ]  [ 复制日志 ]   │
│ [ ] Raycast       等待           │   │                                  │
│ [暂停]   [取消 Cmd-.]            │   └──────────────────────────────────┘
└──────────────────────────────────┘
```

---

## 11. 未查到 / 证据缺口（诚实清单）

| 缺口 | 说明 |
|---|---|
| **Linear 官方动效数值** | Linear 从未公开发布动效 token；网上流传的"200–350ms / ease-out-expo"均为二手推测。本文只采用其**交互模型**（`⌘B`、`X`/`Shift+X`、`/` 搜索），不采用其时长数字。［未查到］ |
| **Raycast 行高/窗口尺寸/圆角的具体 px** | Manual 与 Extensions API 都是行为与语义描述，没有给视觉数值。［未查到］ |
| **Setapp 桌面客户端的网格列数、卡片尺寸** | 只能确认 web 目录页结构（平台分段 + 单列 + 评分/平台标签），桌面端没有可靠的公开 UI 规格。［未查到］ |
| **HIG 侧栏行高的具体 px** | 只说 small/medium/large 三档随整体尺寸变化。［未查到］ |
| **Apple 官方中英混排规范** | HIG 只讲 SF/NY 与语言覆盖，没有中西文间距条款；本文改用 W3C clreq。［未查到］ |
| **CleanMyMac 官方 UI 规格文档** | 只有营销页 + MacPaw 支持 KB + 媒体评测；本文的三段式描述基于支持文档与两篇评测交叉验证。［一手/二手混合］ |
| **骨架屏（skeleton）的官方规范** | Apple HIG 没有 skeleton 条目；本文的"仅 >300ms 才显示"属自定阈值。［未查到］ |
| **"内容最大宽度"的行业数值** | 无公开规范；本文的 68ch / 1080px 是排版通识推导。［建议］ |

---

## 附录 A：来源清单

**官方规范（Apple HIG）** —— 均经 JSON 接口 `developer.apple.com/tutorials/data/design/human-interface-guidelines/<page>.json` 取原文

- Windows <https://developer.apple.com/design/human-interface-guidelines/windows>
- Sidebars <https://developer.apple.com/design/human-interface-guidelines/sidebars>
- Split views <https://developer.apple.com/design/human-interface-guidelines/split-views>
- Toolbars <https://developer.apple.com/design/human-interface-guidelines/toolbars>
- Tab bars <https://developer.apple.com/design/human-interface-guidelines/tab-bars>
- Lists and tables <https://developer.apple.com/design/human-interface-guidelines/lists-and-tables>
- Progress indicators <https://developer.apple.com/design/human-interface-guidelines/progress-indicators>
- Alerts <https://developer.apple.com/design/human-interface-guidelines/alerts>
- Sheets <https://developer.apple.com/design/human-interface-guidelines/sheets>
- Motion <https://developer.apple.com/design/human-interface-guidelines/motion>
- Typography <https://developer.apple.com/design/human-interface-guidelines/typography>
- Layout <https://developer.apple.com/design/human-interface-guidelines/layout>
- Settings <https://developer.apple.com/design/human-interface-guidelines/settings>
- Accessibility <https://developer.apple.com/design/human-interface-guidelines/accessibility>
- Designing for macOS <https://developer.apple.com/design/human-interface-guidelines/designing-for-macos>

**官方标准（W3C）**

- Requirements for Chinese Text Layout（中文排版需求）<https://www.w3.org/TR/clreq/>

**官方规范（Material 3，跨平台数值基准）**

- Easing and duration tokens <https://m3.material.io/styles/motion/easing-and-duration/tokens-specs>

**一手产品文档**

- Raycast Manual · Search Bar <https://manual.raycast.com/search-bar>
- Raycast Manual · Action Panel <https://manual.raycast.com/action-panel>
- Raycast Extensions API · List（`isShowingDetail` / `EmptyView` / `isLoading`）<https://developers.raycast.com/api-reference/user-interface/list>
- Raycast Extensions API · Navigation（push/pop、Esc）<https://developers.raycast.com/api-reference/user-interface/navigation>
- Raycast Extensions API · Actions <https://developers.raycast.com/api-reference/user-interface/actions>
- Linear Docs · Display options <https://linear.app/docs/display-options>
- Linear Docs · Board layout（`⌘B`、`X`/`Shift+X`）<https://linear.app/docs/board-layout>
- Linear Docs · Search（`/`、`O I`、作用域前缀）<https://linear.app/docs/search>
- Linear Docs · Custom Views <https://linear.app/docs/custom-views>
- Linear Docs · Favorites <https://linear.app/docs/favorites>
- Linear Docs · Team pages <https://linear.app/docs/default-team-pages>
- Applite README <https://github.com/milanvarady/Applite>
- Applite 架构笔记 `CLAUDE.md` <https://github.com/milanvarady/Applite/blob/main/CLAUDE.md>
- Applite 官方截图 <https://github.com/milanvarady/Applite/tree/main/docs/screenshots>
- Cakebrew 官网 <https://www.cakebrew.com>
- Cakebrew README <https://github.com/brunophilipe/Cakebrew>
- Setapp 全部应用 <https://setapp.com/apps>
- Setapp 应用详情页示例 <https://setapp.com/apps/cleanmymac>
- Setapp 开发者文档（含 UX checklist）<https://docs.setapp.com/>
- CleanMyMac 官方产品页 <https://macpaw.com/cleanmymac>
- MacPaw 支持 · Start Your First Scan <https://macpaw.com/support/cleanmymac-x/knowledgebase/start-smart-scan>
- AppCleaner 官网 <https://freemacsoft.net/appcleaner/>

**二手分析**

- Ars Technica · macOS 13 Ventura review（系统设置的批评）<https://arstechnica.com/gadgets/2022/10/macos-13-ventura-the-ars-technica-review/>
- 9to5Mac · System Settings first look <https://9to5mac.com/2022/06/06/macos-13-ventura-system-settings-first-look/>
- Macworld · System Preferences vs System Settings <https://www.macworld.com/article/803390/macos-ventura-system-preferences-settings.html>
- Macworld · How to use CleanMyMac <https://www.macworld.com/article/1993544/how-to-use-cleanmymac-x.html>
- Koffret · CleanMyMac 使用流程（tile 勾选与 Review）<https://koffret.com/learn/cleanmymac-tsukaishikata>
- Go360 · Smart Care explained <https://go360canada.com/en/cleanmymac-smart-care-explained/>
- Wikipedia · System Settings <https://en.wikipedia.org/wiki/System_Settings>

**内部既有文档（本文对齐的对象）**

- `docs/DESIGN-SYSTEM.md`（颜色/字体/间距/动效 token）
- `docs/INTERACTION-DESIGN.md`（三级动效预算、reduced-motion 红线、键盘等价）
- `docs/UI-CASES.md`
