/* ============================================================
   SwiftInstall · i18n
   界面文案的唯一出口。中文优先，英文随后。
   规则：
   - 组件里不允许再写死界面文案，一律 t("key")；
   - 数据（清单标题、why、平替说明）不属于这里——它们在 YAML 里，
     将来按内容本地化单独处理；
   - 缺键时回退中文，并原样返回 key，方便一眼看出没抽取的串。
   ============================================================ */
(function () {
  "use strict";

  const MESSAGES = {
    "zh-CN": {
      "app.name": "SwiftInstall",
      "nav.library": "清单",
      "nav.discover": "发现",
      "nav.scan": "体检",
      "nav.decide": "决策",
      "nav.health": "自检",
      "nav.share": "分享",
      "nav.settings": "设置",
      "nav.plan": "免费版",
      "nav.login": "登录",

      "titlebar.palette": "命令面板",
      "titlebar.theme": "切换主题",
      "titlebar.themeHint": "主题跟随系统设置",
      "pager.prev": "上一个视图",
      "pager.next": "下一个视图",

      "meta.library": "清单",
      "meta.library.sub": "{n} 个软件",
      "meta.discover": "发现",
      "meta.discover.sub": "{n} 份精选清单",
      "meta.scan": "体检",
      "meta.scan.sub": "只做检查，不改动任何东西",
      "meta.decide": "决策",
      "meta.decide.sub": "逐条决定要不要换",
      "meta.health": "自检",
      "meta.health.sub": "环境是否就绪",
      "meta.share": "分享",
      "meta.share.sub": "把清单变成一张图",

      "filter.placeholder": "过滤清单",
      "filter.all": "全部",
      "filter.missing": "未安装",
      "filter.installed": "已安装",
      "action.refresh": "刷新状态",
      "action.outdated": "检查更新",
      "action.clear": "取消选择",
      "action.install": "安装所选",
      "action.uninstall": "卸载所选",
      "action.selected": "已选 {n}",
      "action.selectedLabel": "已选",
      "action.import": "导入清单",
      "action.export": "导出",
      "action.setAsPreset": "设为安装清单",
      "action.scanCatalog": "用这份清单体检",
      "action.decideCatalog": "逐条决策平替",

      "empty.library.title": "清单还是空的",
      "empty.library.body": "去「发现」挑一份精选清单，或导入你自己的清单文件。",
      "empty.noMatch.title": "没有匹配的软件",
      "empty.noMatch.body": "换个关键词，或把筛选切回「全部」。",
      "empty.catalogs.title": "这台机器上还没有可用的清单",
      "empty.catalogs.body": "可以导入一份 YAML 清单，或检查当前系统的包管理器是否可用。",
      "empty.catalogsFailed.title": "清单加载失败",
      "empty.catalogEmpty.title": "这份清单还没有条目",
      "empty.catalogEmpty.body": "清单文件里 items 为空。可以导入一份新的清单，或等它更新。",
      "empty.loading": "正在读取清单…",

      "onboarding.title": "先花两分钟，把该装的挑出来",
      "onboarding.sub": "不用先懂包管理器。三步走完，你会得到一份属于自己的软件清单。",
      "onboarding.s1.title": "体检这台机器",
      "onboarding.s1.body": "看看已经装了什么、哪些有免费平替。只读，不改动任何东西。",
      "onboarding.s2.title": "挑一份清单",
      "onboarding.s2.body": "12 份精选，只收免费或开源、免费版够用的工具。",
      "onboarding.s3.title": "勾选并安装",
      "onboarding.s3.body": "回到这里勾选，一次装完；装完可以直接卸载不想要的。",
      "onboarding.cta.pick": "去挑清单",
      "onboarding.cta.scan": "先体检",

      "plan.title": "免费版",
      "plan.sub": "本地功能全部可用，不联网",
      "plan.local.title": "本地核心功能",
      "plan.local.body": "清单、发现、体检、决策、自检、分享；安装与卸载都在本机完成，数据不出机器。",
      "plan.cloud.title": "云端增强",
      "plan.cloud.tag": "尚未开放",
      "plan.cloud.body": "更细的评估数据、按人推荐的软件清单、跨设备同步。需要登录账号。",
      "plan.team.title": "团队与共享",
      "plan.team.body": "把一份清单发给同事，对方用自己的机器体检后再决定。",
      "plan.update.title": "应用更新",
      "plan.update.body": "检查 SwiftInstall 自身有没有新版本，不擅自下载替换。",
      "plan.cta.wait": "云端服务准备中",

      "update.title": "应用更新",
      "update.current": "当前版本 v{v}",
      "update.checking": "正在检查…",
      "update.hasNew": "有新版本 v{v}",
      "update.latest": "最新版本 v{v}",
      "update.uptodate": "已是最新",
      "update.check": "检查",
      "update.openRelease": "打开发布页",
      "update.failed": "检查失败",

      "host.native": "桌面版",
      "host.web": "网页版",
      "host.cloud": "云端",
      "common.close": "关闭",
      "common.cancel": "取消",
      "common.save": "保存",
      "common.retry": "重试",
      "status.installed": "已安装",
      "status.missing": "未安装"
    },

    en: {
      "app.name": "SwiftInstall",
      "nav.library": "Library",
      "nav.discover": "Discover",
      "nav.scan": "Checkup",
      "nav.decide": "Decide",
      "nav.health": "Health",
      "nav.share": "Share",
      "nav.settings": "Settings",
      "nav.plan": "Free",
      "nav.login": "Sign in",

      "titlebar.palette": "Command palette",
      "titlebar.theme": "Theme",
      "titlebar.themeHint": "Theme follows the system setting",
      "pager.prev": "Previous view",
      "pager.next": "Next view",

      "meta.library": "Library",
      "meta.library.sub": "{n} apps",
      "meta.discover": "Discover",
      "meta.discover.sub": "{n} curated lists",
      "meta.scan": "Checkup",
      "meta.scan.sub": "Read-only, changes nothing",
      "meta.decide": "Decide",
      "meta.decide.sub": "Go through replacements one by one",
      "meta.health": "Health",
      "meta.health.sub": "Is the environment ready?",
      "meta.share": "Share",
      "meta.share.sub": "Turn a list into an image",

      "filter.placeholder": "Filter this list",
      "filter.all": "All",
      "filter.missing": "Not installed",
      "filter.installed": "Installed",
      "action.refresh": "Refresh status",
      "action.outdated": "Check updates",
      "action.clear": "Clear selection",
      "action.install": "Install selected",
      "action.uninstall": "Uninstall selected",
      "action.selected": "{n} selected",
      "action.selectedLabel": "Selected",
      "action.import": "Import list",
      "action.export": "Export",
      "action.setAsPreset": "Use as my list",
      "action.scanCatalog": "Check up with this list",
      "action.decideCatalog": "Decide replacements",

      "empty.library.title": "Your list is empty",
      "empty.library.body": "Pick a curated list in Discover, or import your own file.",
      "empty.noMatch.title": "No matching apps",
      "empty.noMatch.body": "Try another keyword, or switch the filter back to All.",
      "empty.catalogs.title": "No lists available on this machine",
      "empty.catalogs.body": "Import a YAML list, or check that a package manager is available.",
      "empty.catalogsFailed.title": "Could not load lists",
      "empty.catalogEmpty.title": "This list has no entries yet",
      "empty.catalogEmpty.body": "The items array is empty. Import a new list or wait for an update.",
      "empty.loading": "Loading lists…",

      "onboarding.title": "Two minutes to pick what you actually need",
      "onboarding.sub": "No package-manager knowledge required. Three steps and you own a list.",
      "onboarding.s1.title": "Check this machine",
      "onboarding.s1.body": "See what is already installed and what has a free replacement. Read-only.",
      "onboarding.s2.title": "Pick a list",
      "onboarding.s2.body": "12 curated lists, only free or open source, free tier must be enough.",
      "onboarding.s3.title": "Select and install",
      "onboarding.s3.body": "Come back, tick what you want, install in one go.",
      "onboarding.cta.pick": "Pick a list",
      "onboarding.cta.scan": "Check up first",

      "plan.title": "Free",
      "plan.sub": "All local features included, nothing leaves your Mac",
      "plan.local.title": "Local core",
      "plan.local.body": "Library, discover, checkup, decide, health, share. Install and uninstall run on this machine.",
      "plan.cloud.title": "Cloud extras",
      "plan.cloud.tag": "Coming later",
      "plan.cloud.body": "Deeper evaluation data, personalised recommendations and cross-device sync.",
      "plan.team.title": "Teams and sharing",
      "plan.team.body": "Send a list to a colleague; they run their own checkup before deciding.",
      "plan.update.title": "App updates",
      "plan.update.body": "Check whether SwiftInstall itself has a new version. Never replaces it silently.",
      "plan.cta.wait": "Cloud service is being prepared",

      "update.title": "App updates",
      "update.current": "Current version v{v}",
      "update.checking": "Checking…",
      "update.hasNew": "Version v{v} is available",
      "update.latest": "Latest version v{v}",
      "update.uptodate": "You are up to date",
      "update.check": "Check",
      "update.openRelease": "Open release page",
      "update.failed": "Check failed",

      "host.native": "Desktop",
      "host.web": "Web",
      "host.cloud": "Cloud",
      "common.close": "Close",
      "common.cancel": "Cancel",
      "common.save": "Save",
      "common.retry": "Retry",
      "status.installed": "Installed",
      "status.missing": "Not installed"
    }
  };

  function detectLang() {
    // 显式指定优先：?lang=en / ?lang=zh-CN
    try {
      const q = new URLSearchParams(location.search).get("lang");
      if (q && MESSAGES[q]) return q;
    } catch (_) {}
    // 中文优先：产品定位与内容（清单/why）都是中文，界面默认中文。
    // 英文是显式选项（?lang=en，后续做设置项），不跟随浏览器语言——
    // 否则英文系统会得到"英文界面 + 中文内容"的混合体。
    return "zh-CN";
  }

  let lang = detectLang();

  function t(key, vars) {
    const hit = (MESSAGES[lang] && MESSAGES[lang][key]) || (MESSAGES["zh-CN"] && MESSAGES["zh-CN"][key]);
    let s = hit == null ? key : hit;
    if (vars) {
      for (const k in vars) {
        s = s.replace(new RegExp("\\{" + k + "\\}", "g"), () => String(vars[k]));
      }
    }
    return s;
  }

  // 把带 data-i18n 的静态节点填上文案；data-i18n-title 用于 title/aria-label。
  function apply(root) {
    const scope = root || document;
    scope.querySelectorAll("[data-i18n]").forEach((el) => {
      el.textContent = t(el.dataset.i18n);
    });
    scope.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      el.setAttribute("placeholder", t(el.dataset.i18nPlaceholder));
    });
    scope.querySelectorAll("[data-i18n-title]").forEach((el) => {
      const v = t(el.dataset.i18nTitle);
      el.setAttribute("title", v);
      if (el.hasAttribute("aria-label")) el.setAttribute("aria-label", v);
    });
  }

  document.documentElement.lang = lang;

  window.sisI18n = {
    t,
    apply,
    get lang() { return lang; },
    setLang(next) {
      if (!MESSAGES[next]) return false;
      lang = next;
      document.documentElement.lang = lang;
      apply(document);
      try { document.dispatchEvent(new CustomEvent("sis:lang", { detail: lang })); } catch (_) {}
      return true;
    }
  };
})();
