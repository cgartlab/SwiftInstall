/* ============================================================
   SwiftInstall · i18n
   界面文案的唯一出口。中文优先，英文随后。

   规则（从 p1-content 的 ui/i18n.js 沿用）：
   - 组件里不允许再写死界面文案，一律 t("key")；
   - 数据（清单标题、why、平替说明）不属于这里——它们在 YAML 里，
     将来按内容本地化单独处理；
   - 缺键时回退中文，并原样返回 key，方便一眼看出没抽取的串。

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

      "skip.toActions": "跳到操作栏"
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

      "skip.toActions": "Skip to actions"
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
  }

  window.sisI18n = {
    t: t,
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
