// Shared ⌘K command palette for every SwiftInstall page.
// Self-injects its styles and overlay; binds ⌘K / Ctrl-K. Generic navigation
// commands work on any page, so the keyboard-first experience is consistent.
(function () {
  var t = function (k) { return window.sisI18n ? window.sisI18n.t(k) : k; };
  var tf = function (k, v) { return window.sisI18n ? window.sisI18n.tf(k, v) : k; };
  if (window.__cmdkInit) return;
  window.__cmdkInit = true;

  // 命令面板自己带一份转义：面板出现在每一页上，而 app.js 只在主界面加载。
  // 命令的标题/说明里有来自导入清单的文本（"逐条决策 · <清单标题>"），
  // 直接拼进 innerHTML 就等于让清单文件决定这一页执行什么脚本。
  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  // 命令面板是键盘高频动作（Ctrl+K / Esc）：打开与关闭都不做进入动画，
  // 面板也不缩放——所以不需要 transform-origin。若将来加缩放，origin 要指向
  // 触发它的那个按钮（index.html 的 Ctrl K 钮），不是屏幕中心。
  // 这里注入的样式与 styles.css 里的 .cmdk 块是同一套取值（index.html 用那份）。
  var css = `
  .cmdk{position:fixed;inset:0;z-index:var(--z-cmdk,200);display:grid;place-items:start center;padding-top:16vh;
    background:color-mix(in srgb,#0b0b0a 42%,transparent);backdrop-filter:blur(6px)}
  .cmdk[hidden]{display:none}
  .cmdk-box{width:min(560px,92vw);background:var(--card,var(--panel,#FBF8F1));
    border:1px solid var(--line,#DDD6C7);border-radius:var(--r-pop,14px);
    box-shadow:inset 0 1px 0 rgba(255,255,255,.55),0 24px 70px rgba(0,0,0,.35);overflow:hidden}
  .cmdk-box:focus-within{border-color:var(--moss,#2F5D46)}
  .cmdk-input{width:100%;border:0;border-bottom:1px solid var(--line,#DDD6C7);background:transparent;
    color:var(--ink,#1C1B17);font-size:15px;padding:16px;outline:0;
    font-family:var(--sans,-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif)}
  .cmdk-list{list-style:none;max-height:46vh;overflow-y:auto;padding:8px}
  .cmdk-item{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:8px 12px;
    border-radius:var(--r-sm,8px);cursor:pointer;color:var(--ink,#1C1B17);
    transition:transform var(--dur-press,140ms) var(--ease-out,cubic-bezier(.23,1,.32,1))}
  .cmdk-item:active{transform:scale(.97)}
  .cmdk-item.on{background:var(--moss-soft,#E7EEE8)}
  @media (hover: hover) and (pointer: fine){
    .cmdk-item:hover{background:color-mix(in srgb,var(--moss-soft,#E7EEE8) 60%,transparent)}
  }
  /* 文字块要能截断：命令名与说明都是不定长文本，长条目不许把右侧的 ↵ 挤走 */
  .cmdk-item > div{min-width:0}
  .cmdk-item .ct{font-size:13.5px;font-weight:600;line-height:1.35;
    white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .cmdk-item .cd{font-size:12px;color:var(--muted,#6E6B60);margin-top:1px;line-height:1.35;
    white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .cmdk-item .ck{font-size:11px;color:var(--faint,#746C60);flex:none}
  .cmdk-empty{padding:16px 12px;color:var(--faint,#746C60);font-size:13px}
  .cmdk-grp{list-style:none;font-size:11px;letter-spacing:.04em;color:var(--faint,#746C60);padding:8px 12px 4px}
  /* 键盘导航靠 .on 表达当前位置，焦点始终在输入框里；给列表项留一条焦点环，
     将来若加 tabindex 就自动生效。 */
  .cmdk-item:focus-visible{outline:2px solid var(--moss,#2F5D46);outline-offset:-2px}
  @media (prefers-reduced-motion: reduce){
    .cmdk-item{transition-property:background-color,color}
    .cmdk-item:active{transform:none}
  }
  @media (prefers-reduced-transparency:reduce){.cmdk{background:rgba(11,11,10,.92);backdrop-filter:none}}
  .cmdk-foot{font-size:11px;color:var(--faint,#746C60);padding:8px 16px;
    border-top:1px solid var(--line,#DDD6C7);text-align:right}
  `;
  var style = document.createElement("style");
  style.textContent = css;
  document.head.appendChild(style);

  var ov = document.createElement("div");
  ov.className = "cmdk";
  ov.hidden = true;
  ov.innerHTML =
    '<div class="cmdk-box" role="dialog" aria-modal="true" aria-label="' + esc(t("cmdk.panel")) + '">' +
    '<input id="cmdkInput" class="cmdk-input" type="text" aria-label="' + esc(t("cmdk.inputAria")) + '" placeholder="' + esc(t("cmdk.placeholder")) + '" autocomplete="off" spellcheck="false">' +
    '<ul id="cmdkList" class="cmdk-list"></ul>' +
    '<div class="cmdk-foot">' + esc(t("cmdk.footer")) + '</div></div>';
  document.body.appendChild(ov);

  var CMDS = [
    { tk: "cmdk.audit", dk: "cmdk.auditD", run: function () { location.href = "/audit"; } },
    { tk: "cmdk.lists", dk: "cmdk.listsD", run: function () { location.href = "/toollists"; } },
    { tk: "cmdk.swap", dk: "cmdk.swapD", run: function () { location.href = "/swap"; } },
    { tk: "cmdk.store", dk: "cmdk.storeD", run: function () { location.href = "/store"; } },
    { tk: "cmdk.health", dk: "cmdk.healthD", run: function () { location.href = "/health"; } },
    { tk: "cmdk.settings", dk: "cmdk.settingsD", run: function () { location.href = "/settings"; } },
    { tk: "cmdk.home", dk: "cmdk.homeD", run: function () { location.href = "/"; } },
    { tk: "cmdk.toTop", dk: "cmdk.toTopD", act: true, run: function () { close(); window.scrollTo({ top: 0, behavior: "smooth" }); } },
    { tk: "cmdk.reload", dk: "cmdk.reloadD", act: true, run: function () { location.reload(); } }
  ];
  // 主界面独有的两条：只在对应元素存在时出现，别的页面看不到它们。
  // （主界面以前自己内联了一份命令面板，行为与这份不一致——现在只有一份。）
  if (document.getElementById("search")) {
    CMDS.push({ tk: "cmdk.searchMf", dk: "cmdk.searchMfD", run: function () {
      close();
      var el = document.getElementById("search");
      if (el) el.focus();
    } });
  }
  if (document.getElementById("checkUpdates")) {
    CMDS.push({ tk: "cmdk.updateInstalled", dk: "cmdk.updateInstalledD", run: function () {
      close();
      var b = document.getElementById("checkUpdates");
      if (b) b.click();
    } });
  }
  // 只列出服务端返回的「当前平台可用」清单，避免 macOS 清单出现在 Windows 上。
  fetch("/api/toollists").then(function (r) { return r.json(); }).then(function (d) {
    (d.toollists || []).forEach(function (b) {
      if (b.equivalences > 0) {
        CMDS.push({ t: tf("cmdk.decideOf", { name: b.title }), d: t("cmdk.decideOfD"), run: function () { location.href = "/swap?toollist=" + encodeURIComponent(b.id); } });
      }
    });
    filter("");
  }).catch(function () {
  var t = function (k) { return window.sisI18n ? window.sisI18n.t(k) : k; };
  var tf = function (k, v) { return window.sisI18n ? window.sisI18n.tf(k, v) : k; };});

  var inp = ov.querySelector("#cmdkInput");
  var list = ov.querySelector("#cmdkList");
  var recent = []; // in-memory only (no persistence), most-recently-run first
  var shown = CMDS.slice();
  var sel = 0;

  function ordered() {
    var r = [];
    recent.forEach(function (c) { if (CMDS.indexOf(c) >= 0 && r.indexOf(c) < 0) r.push(c); });
    CMDS.forEach(function (c) { if (r.indexOf(c) < 0) r.push(c); });
    return r;
  }
  // 面板骨架是在脚本加载时就拼好的，而 i18n.js 在 cmdk.js 之后才加载——
  // 那时 t() 还拿不到译文，骨架上的 aria-label / placeholder / 页脚会永远停在
  // key 上（实测就是 foot 显示成 "cmdk.footer"）。所以每次打开时重刷这三处。
  function localize() {
    var box = ov.querySelector(".cmdk-box");
    if (box) box.setAttribute("aria-label", t("cmdk.panel"));
    if (inp) {
      inp.setAttribute("aria-label", t("cmdk.inputAria"));
      inp.setAttribute("placeholder", t("cmdk.placeholder"));
    }
    var foot = ov.querySelector(".cmdk-foot");
    if (foot) foot.textContent = t("cmdk.footer");
  }
  function open() { ov.hidden = false; localize(); inp.value = ""; filter(""); inp.focus(); }
  function close() { ov.hidden = true; }
  function fscore(hay, q) {
    var h = (hay || "").toLowerCase();
    var i = h.indexOf(q);
    if (i >= 0) return 1000 - i; // substring: strongest, earlier is better
    var hi = 0, s = 0;
    for (var k = 0; k < q.length; k++) {
      var p = h.indexOf(q[k], hi);
      if (p < 0) return -1; // not a subsequence
      s += (p === hi ? 2 : 1); // reward contiguity
      hi = p + 1;
    }
    return s; // weaker but valid
  }
  function filter(q) {
    q = (q || "").trim().toLowerCase();
    if (!q) { shown = ordered(); sel = 0; paint(); return; }
    var scored = [];
    for (var i = 0; i < CMDS.length; i++) {
      var c = CMDS[i], ct = c.tk ? t(c.tk) : c.t, cd = c.dk ? t(c.dk) : c.d; var st = fscore(ct, q), sd = fscore(cd, q);
      var sc = st >= 0 ? st : (sd >= 0 ? sd - 300 : -1);
      if (sc >= 0) scored.push({ c: c, s: sc });
    }
    scored.sort(function (a, b) { return b.s - a.s; });
    shown = scored.map(function (x) { return x.c; });
    sel = 0; paint();
  }
  function groupOf(c) { return c.act ? t("cmdk.groupAction") : t("cmdk.groupNav"); }
  function paint() {
    if (!shown.length) { list.innerHTML = '<li class="cmdk-empty">' + esc(t("cmdk.noMatch")) + '</li>'; return; }
    var html = "", lastG = null;
    shown.forEach(function (c, i) {
      var g = groupOf(c);
      if (g !== lastG) { html += '<li class="cmdk-grp">' + esc(g) + '</li>'; lastG = g; }
      html += '<li class="cmdk-item ' + (i === sel ? "on" : "") + '" data-i="' + i + '">' +
        '<div><div class="ct">' + esc(c.tk ? t(c.tk) : c.t) + '</div><div class="cd">' + esc(c.dk ? t(c.dk) : c.d) + '</div></div>' +
        '<span class="ck">↵</span></li>';
    });
    list.innerHTML = html;
    Array.prototype.forEach.call(list.querySelectorAll(".cmdk-item"), function (li) {
      li.onclick = function () { sel = +li.dataset.i; exec(); };
    });
  }
  function exec() { var c = shown[sel]; if (c) { recent = [c].concat(recent.filter(function (x) { return x !== c; })).slice(0, 4); close(); c.run(); } }

  inp.addEventListener("input", function (e) { filter(e.target.value); });
  inp.addEventListener("keydown", function (e) {
    if (e.key === "ArrowDown") { e.preventDefault(); sel = Math.min(shown.length - 1, sel + 1); paint(); }
    else if (e.key === "ArrowUp") { e.preventDefault(); sel = Math.max(0, sel - 1); paint(); }
    else if (e.key === "Enter") { e.preventDefault(); exec(); }
    else if (e.key === "Escape") { e.preventDefault(); close(); }
  });
  ov.addEventListener("click", function (e) { if (e.target === ov) close(); });
  // 快捷键可由用户在设置页改：有 SIS_KEYS 就按配置比对，没有就退回 Ctrl+K。
  function isPaletteKey(e) {
    if (window.SIS_KEYS) return window.SIS_KEYS.matches("palette", e);
    return (e.metaKey || e.ctrlKey) && (e.key === "k" || e.key === "K");
  }
  document.addEventListener("keydown", function (e) {
    if (isPaletteKey(e)) {
      e.preventDefault(); ov.hidden ? open() : close();
    } else if (e.key === "Escape" && !ov.hidden) { close(); }
  });
  window.__cmdkOpen = open;
})();
