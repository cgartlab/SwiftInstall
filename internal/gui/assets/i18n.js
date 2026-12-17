/* ============================================================
   SwiftInstall · i18n
   界面文案的唯一出口。中文优先，英文随后。

   规则（从 p1-content 的 ui/i18n.js 沿用）：
   - 组件里不允许再写死界面文案，一律 t("key")；
   - 数据（清单标题、why、平替说明）不属于这里——它们在 YAML 里，
     将来按内容本地化单独处理；
   - 缺键时回退中文，并原样返回 key，方便一眼看出没抽取的串。
   - **静态 HTML 用 data-i18n，JS 模板里必须直接 t()**：apply() 只在
     DOMContentLoaded 跑一次，之后由 JS 拼出来的节点（清单卡片、表格行、空状态）
     永远不会被处理，data-i18n 加了也不生效。toollists 页的 kicker 和 dt 就是
     这么漏掉的——先加了 data-i18n 没反应，改成 ${t("key")} 才对。

   语言选择：?lang=en / ?lang=zh-CN 显式指定；否则跟随
   localStorage 里的 sis.lang；都没有就用中文。
   英文是显式选项，不跟随浏览器语言——产品的主要用户是中文用户，
   浏览器语言是 en-US 的机器（包括很多开发机）不应该突然看到英文。
   ============================================================ */
(function () {
  "use strict";

  var MESSAGES = {
    "zh-CN": {
      "app.name": "SwiftInstall",
      "app.tagline": "装软件这件事，交给清单",

      "nav.rail": "主导航",
      "nav.library": "安装清单",
      "nav.discover": "软件库",
      "nav.scan": "环境体检",
      "nav.health": "系统自检",
      "nav.settings": "设置",

      "lang.switch": "切换语言",
      "lang.zh": "中文",
      "lang.en": "English",

      "skip.toActions": "跳到操作栏",

      "side.presets": "预设",
      "side.total": "总数",
      "side.installed": "已安装",
      "side.selected": "已选",
      "side.find": "找软件",
      "side.findHint": "不知道装什么？软件库里有精选清单；「环境体检」会告诉你缺什么。",
      "side.openStore": "打开软件库：搜索并安装新软件",

      "bar.clear": "清空选择",
      "bar.invert": "反选",
      "bar.all": "全选",
      "bar.uninstall": "卸载所选",
      "bar.install": "安装所选",
      "bar.pickFirstUninstall": "先勾选要卸载的软件",
      "bar.pickFirstInstall": "先勾选要安装的软件",

      "bar.selectedOf": "已选 {n} / 共 {t} 项",
      "bar.allN": "全选 {n} 项",
      "bar.selectedFilteredOut": "已选 {n}（筛选 0 项）",
      "bar.installN": "安装已勾选的 {n} 项软件",
      "bar.uninstallN": "卸载已勾选的 {n} 项软件（不能撤销）",
      "bar.selectedOut": "已选 {n} / 共 {t} 项",

      "empty.noMatch": "没有匹配的软件",

      "set.appearance": "外观",
      "set.behavior": "安装行为",
      "set.shortcuts": "快捷键",
      "set.update": "更新 SwiftInstall",
      "set.about": "关于",
      "set.paths": "路径与缓存",
      "set.reset": "重置",
      "set.theme": "主题",
      "set.themeHint": "跟随系统时会随系统的浅色/深色设置变化",
      "set.themeAuto": "跟随系统",
      "set.themeLight": "浅色",
      "set.themeDark": "深色",
      "set.lang": "语言",
      "set.langHint": "界面文字用哪种语言；数据（软件名、简介）按清单里的原文显示",
      "set.zh": "中文",
      "set.en": "English",

      "health.kicker": "系统自检",
      "health.title": "环境是否健康，一眼看清",
      "health.sub": "包管理器、已装扫描、精选清单新鲜度、AI 配置。只读检查，不改动任何东西。",
      "health.checking": "正在检查…",
      "health.copyJson": "复制诊断 JSON",
      "health.copyJsonTitle": "把这次自检的原始结果复制成 JSON，便于贴到反馈里",
      "health.recheck": "重新检测",
      "health.copied": "已复制 ✓",
      "health.copyFailed": "复制失败",
      "health.copyRejected": "浏览器拒绝了剪贴板写入。请手动选中页面文字复制，或换用新版 Edge / Chrome。",
      "health.rechecking": "正在重新检测…",

      "swap.kicker": "逐条决策 · 平替滑卡",
      "swap.title": "这些平替，值得换吗？",
      "swap.sub": "拖一下：← 保留、→ 换；点卡片翻面看「数据保真 + 迁移第一步」。也支持键盘 ←/→/Enter/Z。",
      "swap.loading": "正在读取…",
      "swap.undo": "撤销",
      "swap.detail": "详情",
      "swap.keep": "← 保留",
      "swap.swap": "换 →",
      "swap.tallySwapped": "已换",
      "swap.tallyKept": "已留",
      "swap.tallyItem": "项",
      "swap.doneTitle": "这一轮翻完了",
      "swap.doneP": "可把「已换」的这批存成安装清单，去主界面一键装。",
      "swap.again": "再来一轮",
      "swap.save": "把已换的存成安装清单",
      "swap.noItems": "这份精选清单里没有可逐条决策的平替。",
      "swap.noItemsHint": "没有要比较的项就不必在这里停留；回精选清单看别的。",
      "swap.loadFailed": "读取精选清单失败：",
      "swap.loadFailedHint": "可能是本地服务刚启动还没就绪。刷新重试。",
      "swap.youNow": "你现在",
      "swap.better": "更好的",
      "swap.dragHint": "拖动决定 · 点卡片翻面",
      "swap.howTo": "怎么换",
      "swap.noFidelity": "（暂无数据保真说明）",

      "license.oss": "开源",
      "license.free": "免费",
      "license.freemium": "免费版够用",
      "license.paid": "付费",
      "license.other": "许可",

      "share.kicker": "免费 / 开源 · 精选清单",
      "share.tag": "只收免费 / 开源 · 免费版就够用",
      "share.copy": "复制文案",
      "share.download": "下载图片",
      "share.notReady": "清单读取完成后可用",
      "share.readFailed": "读取失败",
      "share.itemsN": "{n} 款精选工具",
      "share.more": "还有 {n} 款…",
      "share.loadFailedTitle": "没能读到这份精选清单",
      "share.loadFailedSub": "发生了什么：{msg}。为什么：链接里的清单 id 可能已失效，或本地服务还没就绪。怎么办：回到<a href=\"\/toollists\">精选清单</a>重选一份。",
      "share.gen": "正在生成…",
      "share.nameSep": "、",
      "share.quote": "【{title}】{n} 款只收免费 / 开源、免费版就够用的软件，比如：{names} 等。完整清单与一键安装见 SwiftInstall。",

      "tl.intro": "精选清单 · 只收免费 / 开源",
      "tl.label": "精选清单",
      "tl.import": "导入精选清单…",
      "tl.loading": "正在读取精选清单…",
      "tl.kicker": "精选清单",
      "tl.audience": "面向",
      "tl.updated": "更新",
      "tl.collected": "收录",
      "tl.count": "{n} 款 · 平替 {m} 组",
      "tl.filter": "过滤这份清单…",
      "tl.export": "导出",
      "tl.shareCard": "生成分享卡片",
      "tl.auditBtn": "用这份精选清单体检",
      "tl.decideBtn": "逐条决定平替",
      "tl.readFailed": "读取失败",
      "tl.setAsManifest": "设为安装清单","tl.querying": "正在查询…","tl.queryFailed": "查询失败","tl.queryFailedMsg": "查询失败：{msg}","tl.guideOnly": "只给指导，不自动安装 / 卸载","store.marksCleared": "已清空标记。","swap.back": "返回","store.fetchingPlan": "正在获取安装计划…","store.planFailed": "没能拿到安装计划","store.planEmpty": "计划里没有可执行的条目","store.planTotal": "共 {n} 项","store.connecting": "正在连接安装进程…","store.progressN": "{d} / {t} 项","store.finished": "已完成","store.notFinished": "没有完成","store.nothingToSwap": "这一轮没有选择要换的。","store.installBusy": "安装进行中，请先不要关掉这个页面。","set.kicker": "设置","set.h1": "把这个工具调成你顺手的样子","set.lede": "改动会立即生效并保存到本机（不需要重启）。这里只影响窗口的显示与操作方式，不会改变安装清单里写着的东西。","set.darkHint": "深色主题是按「纸与墨」重新配过的一套颜色，不是简单反色。","tl.aiPh": "这份精选清单里没有的软件？用 AI 查它是什么、有没有免费平替（需先配置 LLM）","tl.aiAria": "要查的软件名","tl.aiQuery": "查询",

      "audit.export": "导出精选清单",
      "audit.lockLocal": "本地扫描 · 数据不外传",
      "audit.lockManifest": "安装清单不会离开这台电脑",
      "audit.selTitle": "选择要体检的精选清单",
      "audit.firstKicker": "首次启动 · 环境体检",
      "audit.start": "开始体检",
      "audit.scanning": "正在扫描已安装的应用",
      "audit.scanSub": "读取本机已安装软件…",
      "audit.doneKicker": "体检完成",
      "audit.doneTitle": "你的电脑，看清楚了。",
      "audit.sRep": "可替换（有更优平替）",
      "audit.sAdd": "建议补充",
      "audit.sKeep": "已装且够用",
      "audit.again": "重新体检",

      "store.kicker": "软件库",
      "store.title": "想装点什么，先在这里搜",
      "store.lede1": "搜一次，同时问 {pm}、npm、GitHub 三个仓库；看中哪一款，点「安装」，确认之后它就开始装。",
      "store.lede2": "不知道装什么也不要紧，下面那份精选清单是人工挑过的，每条都写了它替你解决什么问题。",
      "store.searchPlaceholder": "搜索软件名，例如：git、压缩、截图",
      "store.searchAria": "搜索软件",
      "store.clear": "清空搜索",
      "store.try": "试试",
      "store.markedTip": "已写进你的安装清单，可在「安装清单」页看到",
      "store.clearMarks": "清空标记",
      "store.clearMarksTitle": "只清掉这一页的标记；已经写进安装清单的条目要到安装清单页删除",
      "store.discoverTitle": "精选清单",
      "store.discoverSub": "人工挑过：免费或开源，免费版就够用",
      "store.browse": "浏览精选清单（按主题）→",
      "store.resultsTitle": "搜索结果",
      "store.cfTitle": "确认安装",
      "store.cfSub": "正在获取安装计划…",
      "store.close": "关闭",
      "store.cancel": "取消",
      "store.startInstall": "开始安装",
      "store.pgTitle": "安装进度",
      "store.pgSub": "正在连接安装进程…",
      "store.pgInfo": "安装进行中，请先不要关掉这个页面。",
      "store.done": "完成",
      "store.noscript": "这个页面需要 JavaScript 才能搜索和安装软件。",

      "store.marked": "已标记",
      "store.mark": "加入清单",
      "store.installed": "已安装",
      "store.install": "安装",
      "store.installedTitle": "这款软件已经装在这台电脑上",
      "store.unknownSource": "未知来源",
      "store.resultsN": "{n} 个结果",
      "store.searchUnavailable": "搜索功能暂时不可用，稍后重试；如果一直这样，去「系统自检」看看包管理器状态。",
      "store.backToDiscover": "返回精选清单",
      "store.noMatch": "没有找到与 “{q}” 匹配的软件。",
      "store.noMatchHint": "换个更短的词试试（例如 “7z” 而不是 “7zip 解压包”），或者用英文名。",
      "store.searching": "正在搜索 “{q}”…",
      "store.searchHint": "要问 {pm}、npm、GitHub 三个仓库，通常 5–15 秒",
      "store.elapsed": "已经等了 {n} 秒（要问三个仓库，慢一点是正常的）",
      "store.cancelled": "搜索已取消。",
      "store.cancelledHint": "还想找？再输入一次就好。",
      "store.searchFailed": "没能完成对 “{q}” 的搜索。",
      "store.whatHappened": "发生了什么：{msg}。",
      "store.badJson": "接口返回的不是 JSON",
      "store.httpErr": "接口返回 HTTP {n}",
      "store.retrySearch": "重新搜索",
      "store.listsFailed": "读取精选清单失败：",
      "store.canSearchHint": "可以先用上面的搜索框找软件。",
      "store.retry": "重试",
      "store.noLists": "还没有可用的精选清单，用上面的搜索框找软件吧。",
      "store.loadingLists": "正在读取清单…",
      "store.listFailed": "这份精选清单读不出来。",
      "store.itemsUnit": " 款",
      "store.updatedSuffix": " 更新",
      "store.discoverSubDyn": "人工挑过：{aud} · 免费或开源优先",

      "page.store": "SwiftInstall — 软件库",
      "page.audit": "SwiftInstall — 环境体检",
      "page.toollists": "SwiftInstall — 精选清单",
      "page.swap": "SwiftInstall · 逐条决策",
      "page.health": "SwiftInstall · 系统自检",
      "page.share": "SwiftInstall · 分享卡片",
      "page.settings": "设置 · SwiftInstall",

      "audit.firstTitleHtml": "先看看你的电脑<br>装了什么。",
      "audit.firstLedeHtml": "这一步只是「看一眼」你的电脑：<b>不会改动、也不会卸载任何东西</b>。我们扫描你已安装的软件，按可核验的维度给出客观评价，并找出其中更适合你的<b>免费 / 开源平替</b>。全程本地完成，你决定要不要换。",
      "audit.legend": "判断基于可核验维度（授权、免费版范围、维护活跃度、隐私、可导出性），非主观好坏。精选清单：",

      "cmdk.panel": "命令面板",
      "cmdk.inputAria": "搜索命令",
      "cmdk.placeholder": "搜索命令…（环境体检 / 精选清单 / 逐条决策）",
      "cmdk.footer": "↑↓ 选择 · ↵ 执行 · Esc 关闭",
      "cmdk.groupNav": "导航",
      "cmdk.groupAction": "动作",
      "cmdk.noMatch": "没有匹配的命令",
      "cmdk.audit": "环境体检",
      "cmdk.auditD": "扫描已装软件，看该装 / 该换什么",
      "cmdk.lists": "精选清单",
      "cmdk.listsD": "按主题浏览免费 / 开源软件",
      "cmdk.swap": "逐条决策这些平替",
      "cmdk.swapD": "用平替滑卡逐条决定（当前平台默认清单）",
      "cmdk.store": "软件库",
      "cmdk.storeD": "搜索 winget / npm / GitHub 并直接安装",
      "cmdk.health": "系统自检",
      "cmdk.healthD": "看包管理器 / 清单新鲜度 / AI 配置",
      "cmdk.settings": "设置",
      "cmdk.settingsD": "主题 / 安装行为 / 快捷键 / 路径",
      "cmdk.home": "回到主界面",
      "cmdk.homeD": "返回清单管理",
      "cmdk.toTop": "回到顶部",
      "cmdk.toTopD": "滚动到页面顶部",
      "cmdk.reload": "刷新",
      "cmdk.reloadD": "重新加载页面",
      "cmdk.searchMf": "在安装清单里搜索",
      "cmdk.searchMfD": "聚焦顶部搜索框",
      "cmdk.updateInstalled": "更新已安装软件",
      "cmdk.updateInstalledD": "列出可升级的已装软件，逐项更新",
      "cmdk.decideOf": "逐条决策 · {name}",
      "cmdk.decideOfD": "用平替滑卡逐条决定","side.presetSave": "＋ 另存为预设","side.openStore": "＋ 打开软件库：搜索并安装新软件","side.llmSettings": "AI / LLM 设置","side.updateApp": "更新 SwiftInstall","side.updateAppTitle": "只查 SwiftInstall 本体有没有新版本，不影响已装软件","side.refreshTitle": "重新检测安装状态","side.searchPh": "搜索软件…","side.searchAria": "搜索软件","side.searchTitle": "在安装清单里搜索，也可以搜新软件","side.srcToggleTitle": "默认只搜当前平台的包管理器；打开后同时搜 npm 与 GitHub（会慢 5-10 秒）","side.srcToggle": "也搜 npm / GitHub","side.bulk": "批量选择","side.noPresets": "尚无预设","side.pending": "{n} 待安装 · 共 {m} 项","side.allDone": "{m} 项 · 已齐","side.pickName": "选择 {name}","status.installed": "已安装","status.missing": "未安装","status.checking": "检测中","bar.clearTitle": "取消当前全部勾选","bar.invertTitle": "把当前筛选下的勾选状态反转","bar.allTitle": "选中当前筛选下的全部","bar.update": "更新软件","bar.updateTitle": "列出可升级的已装软件，不涉及 SwiftInstall 本体","bar.updateAria": "更新已安装软件","bar.kbdTitle": "键盘快捷键（?）","bar.kbdAria": "键盘快捷键帮助","bar.cmdkTitle": "命令面板（Ctrl+K）","bar.cmdkAria": "打开命令面板","bar.masterAria": "全选 / 取消全选","brand.home": "SwiftInstall 首页","side.srcToggleTitleDyn": "默认只搜 {pm}；打开后同时搜 npm 与 GitHub（会慢 5-10 秒）","bar.invertTitleN": "反转当前 {n} 项的勾选状态","bar.noneTitle": "当前没有勾选任何软件"
    },
    en: {
      "app.name": "SwiftInstall",
      "app.tagline": "Software installation, as a list",

      "nav.rail": "Main navigation",
      "nav.library": "Manifest",
      "nav.discover": "Catalog",
      "nav.scan": "Audit",
      "nav.health": "Diagnostics",
      "nav.settings": "Settings",

      "lang.switch": "Switch language",
      "lang.zh": "中文",
      "lang.en": "English",

      "skip.toActions": "Skip to actions",

      "side.presets": "Presets",
      "side.total": "Total",
      "side.installed": "Installed",
      "side.selected": "Selected",
      "side.find": "Find software",
      "side.findHint": "Not sure what to install? The catalog has curated lists, and Audit tells you what's missing.",
      "side.openStore": "Open the catalog: search and install new software",

      "bar.clear": "Clear",
      "bar.invert": "Invert",
      "bar.all": "Select all",
      "bar.uninstall": "Uninstall",
      "bar.install": "Install",
      "bar.pickFirstUninstall": "Select software to uninstall first",
      "bar.pickFirstInstall": "Select software to install first",

      "bar.selectedOf": "{n} of {t} selected",
      "bar.allN": "Select all {n}",
      "bar.selectedFilteredOut": "{n} selected (0 match filter)",
      "bar.installN": "Install the {n} selected",
      "bar.uninstallN": "Uninstall the {n} selected (cannot be undone)",
      "bar.selectedOut": "{n} of {t} selected",

      "empty.noMatch": "No matching software",

      "set.appearance": "Appearance",
      "set.behavior": "Install behaviour",
      "set.shortcuts": "Keyboard shortcuts",
      "set.update": "Update SwiftInstall",
      "set.about": "About",
      "set.paths": "Paths and cache",
      "set.reset": "Reset",
      "set.theme": "Theme",
      "set.themeHint": "Follow system tracks the OS light/dark setting",
      "set.themeAuto": "System",
      "set.themeLight": "Light",
      "set.themeDark": "Dark",
      "set.lang": "Language",
      "set.langHint": "Language for interface text; data (software names, descriptions) stays as written in the catalog",
      "set.zh": "中文",
      "set.en": "English",

      "health.kicker": "Diagnostics",
      "health.title": "See at a glance whether your environment is healthy",
      "health.sub": "Package manager, installed-app scan, catalog freshness, AI config. Read-only — nothing is changed.",
      "health.checking": "Checking…",
      "health.copyJson": "Copy diagnostics JSON",
      "health.copyJsonTitle": "Copy this run's raw result as JSON, for pasting into a report",
      "health.recheck": "Check again",
      "health.copied": "Copied ✓",
      "health.copyFailed": "Copy failed",
      "health.copyRejected": "The browser refused the clipboard write. Select the text and copy it manually, or use a newer Edge / Chrome.",
      "health.rechecking": "Checking again…",

      "swap.kicker": "One at a time · swap cards",
      "swap.title": "Are these swaps worth it?",
      "swap.sub": "Drag: ← keep, → swap. Click a card to flip it and see data fidelity plus the first migration step. Keyboard ←/→/Enter/Z also works.",
      "swap.loading": "Loading…",
      "swap.undo": "Undo",
      "swap.detail": "Details",
      "swap.keep": "← Keep",
      "swap.swap": "Swap →",
      "swap.tallySwapped": "swapped",
      "swap.tallyKept": "kept",
      "swap.tallyItem": "",
      "swap.doneTitle": "That's the whole deck",
      "swap.doneP": "You can save the swapped ones as an install manifest and install them from the main screen.",
      "swap.again": "Another round",
      "swap.save": "Save the swaps as a manifest",
      "swap.noItems": "This catalog has no equivalents to decide on one by one.",
      "swap.noItemsHint": "Nothing to compare here; go back to the catalog for more.",
      "swap.loadFailed": "Could not read the catalog: ",
      "swap.loadFailedHint": "The local service may still be starting up. Refresh to retry.",
      "swap.youNow": "You have",
      "swap.better": "Better",
      "swap.dragHint": "Drag to decide · click a card to flip",
      "swap.howTo": "how to switch",
      "swap.noFidelity": "(no data-fidelity note)",

      "license.oss": "Open source",
      "license.free": "Free",
      "license.freemium": "Free tier is enough",
      "license.paid": "Paid",
      "license.other": "License",

      "share.kicker": "Free / open source · curated lists",
      "share.tag": "Only free / open source, or a free tier that's enough",
      "share.copy": "Copy text",
      "share.download": "Download image",
      "share.notReady": "Available once the list has loaded",
      "share.readFailed": "Could not read",
      "share.itemsN": "{n} curated tools",
      "share.more": "and {n} more…",
      "share.loadFailedTitle": "Could not read this curated list",
      "share.loadFailedSub": "What happened: {msg}. Why: the list id in the link may be stale, or the local service is not ready yet. What to do: go back to <a href=\"\/toollists\">curated lists</a> and pick another one.",
      "share.gen": "Generating…",
      "share.nameSep": ", ",
      "share.quote": "{title} — {n} free / open-source tools whose free tier is enough, including {names}. Full list and one-click install in SwiftInstall.",

      "tl.intro": "Curated lists · free / open source only",
      "tl.label": "Curated lists",
      "tl.import": "Import a curated list…",
      "tl.loading": "Reading curated lists…",
      "tl.kicker": "Curated list",
      "tl.audience": "For",
      "tl.updated": "Updated",
      "tl.collected": "Contents",
      "tl.count": "{n} tools · {m} equivalents",
      "tl.filter": "Filter this list…",
      "tl.export": "Export",
      "tl.shareCard": "Make a share card",
      "tl.auditBtn": "Audit against this list",
      "tl.decideBtn": "Decide equivalents one by one",
      "tl.readFailed": "Could not read",
      "tl.setAsManifest": "Use as install manifest","tl.querying": "Querying…","tl.queryFailed": "Query failed","tl.queryFailedMsg": "Query failed: {msg}","tl.guideOnly": "Guidance only — nothing is installed or removed automatically","store.marksCleared": "Marks cleared.","swap.back": "Back","store.fetchingPlan": "Fetching the install plan…","store.planFailed": "Could not get the install plan","store.planEmpty": "The plan has nothing to run","store.planTotal": "{n} items","store.connecting": "Connecting to the installer…","store.progressN": "{d} / {t} items","store.finished": "Done","store.notFinished": "Did not finish","store.nothingToSwap": "Nothing was selected to swap this round.","store.installBusy": "Installing — please keep this page open.","set.kicker": "Settings","set.h1": "Tune this tool to fit how you work","set.lede": "Changes apply and are saved on this machine immediately (no restart). This only affects how the window looks and behaves, never what is written in your manifest.","set.darkHint": "The dark theme is a separate palette built around paper-and-ink, not a simple inversion.","tl.aiPh": "Not in this list? Ask AI what it is…","tl.aiAria": "Software name to look up","tl.aiQuery": "Look up",

      "audit.export": "Export curated list",
      "audit.lockLocal": "Local scan · nothing leaves this machine",
      "audit.lockManifest": "Your manifest never leaves this computer",
      "audit.selTitle": "Pick the curated list to audit against",
      "audit.firstKicker": "First run · environment audit",
      "audit.start": "Start the audit",
      "audit.scanning": "Scanning installed applications",
      "audit.scanSub": "Reading the software installed on this machine…",
      "audit.doneKicker": "Audit complete",
      "audit.doneTitle": "Your machine, in plain sight.",
      "audit.sRep": "Replaceable (better free alternative)",
      "audit.sAdd": "Worth adding",
      "audit.sKeep": "Installed and good enough",
      "audit.again": "Audit again",

      "store.kicker": "Catalog",
      "store.title": "Search here first",
      "store.lede1": "One search queries {pm}, npm and GitHub at once. Pick something, click Install, and it starts once you confirm.",
      "store.lede2": "Not sure what to install? The curated list below is hand-picked, and every entry says what it solves for you.",
      "store.searchPlaceholder": "Search by name, e.g. git, compression, screenshot",
      "store.searchAria": "Search software",
      "store.clear": "Clear search",
      "store.try": "Try",
      "store.markedTip": "Added to your manifest — find it on the Manifest page",
      "store.clearMarks": "Clear marks",
      "store.clearMarksTitle": "Clears only the marks on this page; entries already added to the manifest must be removed there",
      "store.discoverTitle": "Curated lists",
      "store.discoverSub": "Hand-picked: free or open source, with a free tier that's enough",
      "store.browse": "Browse curated lists by theme →",
      "store.resultsTitle": "Search results",
      "store.cfTitle": "Confirm install",
      "store.cfSub": "Fetching the install plan…",
      "store.close": "Close",
      "store.cancel": "Cancel",
      "store.startInstall": "Start installing",
      "store.pgTitle": "Install progress",
      "store.pgSub": "Connecting to the installer…",
      "store.pgInfo": "Installing — please keep this page open.",
      "store.done": "Done",
      "store.noscript": "This page needs JavaScript to search for and install software.",

      "store.marked": "Added",
      "store.mark": "Add to manifest",
      "store.installed": "Installed",
      "store.install": "Install",
      "store.installedTitle": "This software is already on this machine",
      "store.unknownSource": "unknown source",
      "store.resultsN": "{n} results",
      "store.searchUnavailable": "Search is temporarily unavailable — try again shortly. If it keeps failing, check the package manager under Diagnostics.",
      "store.backToDiscover": "Back to curated lists",
      "store.noMatch": "Nothing matched “{q}”.",
      "store.noMatchHint": "Try a shorter term (e.g. “7z” instead of “7zip archive tool”), or the English name.",
      "store.searching": "Searching for “{q}”…",
      "store.searchHint": "This queries {pm}, npm and GitHub — usually 5–15 seconds",
      "store.elapsed": "Waited {n}s so far (three sources, so a slow answer is normal)",
      "store.cancelled": "Search cancelled.",
      "store.cancelledHint": "Still looking? Just type it again.",
      "store.searchFailed": "Could not finish searching for “{q}”.",
      "store.whatHappened": "What happened: {msg}.",
      "store.badJson": "The endpoint did not return JSON",
      "store.httpErr": "Endpoint returned HTTP {n}",
      "store.retrySearch": "Search again",
      "store.listsFailed": "Could not read curated lists: ",
      "store.canSearchHint": "You can use the search box above meanwhile.",
      "store.retry": "Retry",
      "store.noLists": "No curated lists are available yet — use the search box above.",
      "store.loadingLists": "Reading lists…",
      "store.listFailed": "Could not read this curated list.",
      "store.itemsUnit": " tools",
      "store.updatedSuffix": " updated",
      "store.discoverSubDyn": "Hand-picked for {aud} · free or open source first",

      "page.store": "SwiftInstall — Catalog",
      "page.audit": "SwiftInstall — Audit",
      "page.toollists": "SwiftInstall — Curated lists",
      "page.swap": "SwiftInstall · Decide",
      "page.health": "SwiftInstall · Diagnostics",
      "page.share": "SwiftInstall · Share card",
      "page.settings": "Settings · SwiftInstall",

      "audit.firstTitleHtml": "Take a look at<br>what's on your machine.",
      "audit.firstLedeHtml": "This only <i>looks</i> at your machine: <b>nothing is changed, nothing is uninstalled</b>. We scan the software you already have, rate it on verifiable dimensions, and surface the ones that have a better <b>free / open-source equivalent</b>. Everything runs locally; you decide whether to switch.",
      "audit.legend": "Judgements rest on verifiable dimensions (licensing, free-tier scope, maintenance activity, privacy, exportability), not on taste. Curated list:",

      "cmdk.panel": "Command palette",
      "cmdk.inputAria": "Search commands",
      "cmdk.placeholder": "Search commands… (audit / curated lists / decide)",
      "cmdk.footer": "↑↓ move · ↵ run · Esc close",
      "cmdk.groupNav": "Navigate",
      "cmdk.groupAction": "Actions",
      "cmdk.noMatch": "No matching commands",
      "cmdk.audit": "Audit",
      "cmdk.auditD": "Scan installed software and see what to install or replace",
      "cmdk.lists": "Curated lists",
      "cmdk.listsD": "Browse free / open-source software by theme",
      "cmdk.swap": "Decide these equivalents",
      "cmdk.swapD": "Go through swap cards one by one (current platform's default list)",
      "cmdk.store": "Catalog",
      "cmdk.storeD": "Search winget / npm / GitHub and install directly",
      "cmdk.health": "Diagnostics",
      "cmdk.healthD": "Check the package manager / catalog freshness / AI config",
      "cmdk.settings": "Settings",
      "cmdk.settingsD": "Theme / install behaviour / shortcuts / paths",
      "cmdk.home": "Back to the manifest",
      "cmdk.homeD": "Return to list management",
      "cmdk.toTop": "Back to top",
      "cmdk.toTopD": "Scroll to the top of the page",
      "cmdk.reload": "Reload",
      "cmdk.reloadD": "Reload the page",
      "cmdk.searchMf": "Search the manifest",
      "cmdk.searchMfD": "Focus the search box at the top",
      "cmdk.updateInstalled": "Update installed software",
      "cmdk.updateInstalledD": "List upgradable packages and update them one by one",
      "cmdk.decideOf": "Decide · {name}",
      "cmdk.decideOfD": "Go through the swap cards one by one","side.presetSave": "+ Save as preset","side.openStore": "+ Open the catalog: search and install new software","side.llmSettings": "AI / LLM settings","side.updateApp": "Update SwiftInstall","side.updateAppTitle": "Checks only whether SwiftInstall itself has a new version; installed software is untouched","side.refreshTitle": "Re-check install status","side.searchPh": "Search software…","side.searchAria": "Search software","side.searchTitle": "Search the manifest, or search for new software","side.srcToggleTitle": "By default only the current platform's package manager; turning this on also queries npm and GitHub (5–10 seconds slower)","side.srcToggle": "Also search npm / GitHub","side.bulk": "Bulk selection","side.noPresets": "No presets yet","side.pending": "{n} to install · {m} total","side.allDone": "{m} items · all present","side.pickName": "Select {name}","status.installed": "Installed","status.missing": "Not installed","status.checking": "Checking","bar.clearTitle": "Clear all current selections","bar.invertTitle": "Invert the selection under the current filter","bar.allTitle": "Select everything under the current filter","bar.update": "Update software","bar.updateTitle": "List installed software with updates available; SwiftInstall itself is not involved","bar.updateAria": "Update installed software","bar.kbdTitle": "Keyboard shortcuts (?)","bar.kbdAria": "Keyboard shortcuts help","bar.cmdkTitle": "Command palette (Ctrl+K)","bar.cmdkAria": "Open the command palette","bar.masterAria": "Select all / clear all","brand.home": "SwiftInstall home","side.srcToggleTitleDyn": "By default only {pm}; turning this on also queries npm and GitHub (5–10 seconds slower)","bar.invertTitleN": "Invert the selection of the current {n} items","bar.noneTitle": "Nothing is selected right now"

    }
  };

  var LANGS = ["zh-CN", "en"];
  var STORAGE_KEY = "sis.lang";

  function detectLang() {
    // 显式指定优先：?lang=en / ?lang=zh-CN
    try {
      var q = new URLSearchParams(location.search).get("lang");
      if (q && LANGS.indexOf(q) >= 0) return q;
    } catch (_) { /* 老引擎没有 URLSearchParams */ }
    try {
      var saved = localStorage.getItem(STORAGE_KEY);
      if (saved && LANGS.indexOf(saved) >= 0) return saved;
    } catch (_) { /* 隐私模式 */ }
    return "zh-CN";
  }

  var lang = detectLang();

  // t 取文案。缺键时回退中文，再缺就原样返回 key——一眼能看出哪条没抽。
  function t(key) {
    var m = MESSAGES[lang] || {};
    if (Object.prototype.hasOwnProperty.call(m, key)) return m[key];
    var zh = MESSAGES["zh-CN"];
    if (Object.prototype.hasOwnProperty.call(zh, key)) return zh[key];
    return key;
  }

  function getLang() { return lang; }

  // tf 是带占位符的 t：把 {name} 换成 vars.name。
  //
  // 数字类文案（「已选 3 / 共 53 项」）的语序在两种语言里不同，不能靠拼接——
  // 中文是「已选 X / 共 Y 项」，英文是 "X of Y selected"，只能整句替换。
  function tf(key, vars) {
    return t(key).replace(/\{(\w+)\}/g, function (m, k) {
      return (vars && vars[k] !== undefined) ? String(vars[k]) : m;
    });
  }

  // setLang 切换语言并重绘。写 localStorage 让下一次打开还是这个语言。
  function setLang(next) {
    if (LANGS.indexOf(next) < 0) return;
    lang = next;
    try { localStorage.setItem(STORAGE_KEY, next); } catch (_) { /* 隐私模式 */ }
    apply();
    // 通知页面重新渲染（导航与页面文案都要跟着变）
    document.dispatchEvent(new CustomEvent("sis:langchange", { detail: { lang: next } }));
  }

  // apply 把带 data-i18n 的元素文案刷一遍。
  //
  // data-i18n="key"           → textContent
  // data-i18n-title="key"     → title 属性
  // data-i18n-aria="key"      → aria-label 属性
  function apply() {
    document.documentElement.lang = lang;
    var nodes = document.querySelectorAll("[data-i18n]");
    for (var i = 0; i < nodes.length; i++) {
      nodes[i].textContent = t(nodes[i].getAttribute("data-i18n"));
    }
    nodes = document.querySelectorAll("[data-i18n-title]");
    for (var j = 0; j < nodes.length; j++) {
      nodes[j].setAttribute("title", t(nodes[j].getAttribute("data-i18n-title")));
    }
    nodes = document.querySelectorAll("[data-i18n-aria]");
    for (var k = 0; k < nodes.length; k++) {
      nodes[k].setAttribute("aria-label", t(nodes[k].getAttribute("data-i18n-aria")));
    }
    nodes = document.querySelectorAll("[data-i18n-ph]");
    for (var m = 0; m < nodes.length; m++) {
      nodes[m].setAttribute("placeholder", t(nodes[m].getAttribute("data-i18n-ph")));
    }
    // data-i18n-html：文案里本身带 <br> / <b> 这类标签的段落。textContent 会
    // 把它们当文字输出，所以这类必须用 innerHTML——键值是我们自己写的常量，
    // 不含外部输入，直接赋 innerHTML 是安全的。
    nodes = document.querySelectorAll("[data-i18n-html]");
    for (var n = 0; n < nodes.length; n++) {
      nodes[n].innerHTML = t(nodes[n].getAttribute("data-i18n-html"));
    }
  }


  // 清单里的 category 是数据（YAML 写的），但它是可枚举的短标签，英文界面下留着
  // 中文很突兀。中文原样返回，英文查表；查不到就返回原文——宁可不翻，也不要给错的。
  var CAT_EN = {"安全": "Security", "办公": "Office", "备份": "Backup", "播放": "Playback", "采集": "Capture", "窗口": "Windows", "封装": "Packaging", "隔离": "Isolation", "加密": "Encryption", "剪辑": "Video editing", "开发": "Development", "媒体": "Media", "命令行": "Terminal", "排版": "Typesetting", "日程": "Scheduling", "三维": "3D", "设计": "Design", "审计": "Auditing", "矢量": "Vector", "素材管理": "Asset management", "通讯": "Communication", "同步": "Sync", "图像": "Images", "网络": "Network", "文本": "Text", "文档": "Documents", "文件": "Files", "系统": "System", "效率": "Productivity", "写作": "Writing", "压缩": "Compression", "音频": "Audio", "知识": "Knowledge", "转码": "Transcoding", "字幕": "Subtitles", "自动化": "Automation", "工具": "Tools", "社交": "Social", "游戏": "Games", "字体": "Fonts", "其他": "Other"};
  function catLabel(name) { if (!name) return name; return lang === "en" ? (CAT_EN[name] || name) : name; }
  window.sisI18n = {
    t: t,
    tf: tf,
    cat: catLabel,
    apply: apply,
    getLang: getLang,
    setLang: setLang,
    languages: LANGS.slice()
  };

  // DOM 就绪后再刷一遍（脚本在 head 里时元素还不存在）。
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", apply);
  } else {
    apply();
  }
})();
