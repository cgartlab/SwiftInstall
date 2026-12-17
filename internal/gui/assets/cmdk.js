// Shared ⌘K command palette for every SwiftInstall page.
// Self-injects its styles and overlay; binds ⌘K / Ctrl-K. Generic navigation
// commands work on any page, so the keyboard-first experience is consistent.
(function () {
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
    '<div class="cmdk-box" role="dialog" aria-modal="true" aria-label="命令面板">' +
    '<input id="cmdkInput" class="cmdk-input" type="text" aria-label="搜索命令" placeholder="搜索命令…（环境体检 / 精选清单 / 逐条决策）" autocomplete="off" spellcheck="false">' +
    '<ul id="cmdkList" class="cmdk-list"></ul>' +
    '<div class="cmdk-foot">↑↓ 选择 · ↵ 执行 · Esc 关闭</div></div>';
  document.body.appendChild(ov);

  var CMDS = [
    { t: "环境体检", d: "扫描已装软件，看该装 / 该换什么", run: function () { location.href = "/audit"; } },
    { t: "精选清单", d: "按主题浏览免费 / 开源软件", run: function () { location.href = "/toollists"; } },
    { t: "逐条决策这些平替", d: "用平替滑卡逐条决定（当前平台默认清单）", run: function () { location.href = "/swap"; } },
    { t: "软件库", d: "搜索 winget / npm / GitHub 并直接安装", run: function () { location.href = "/store"; } },
    { t: "系统自检", d: "看包管理器 / 清单新鲜度 / AI 配置", run: function () { location.href = "/health"; } },
    { t: "设置", d: "主题 / 安装行为 / 快捷键 / 路径", run: function () { location.href = "/settings"; } },
    { t: "回到主界面", d: "返回清单管理", run: function () { location.href = "/"; } },
    { t: "回到顶部", d: "滚动到页面顶部", run: function () { close(); window.scrollTo({ top: 0, behavior: "smooth" }); } },
    { t: "刷新", d: "重新加载页面", run: function () { location.reload(); } }
  ];
  // 主界面独有的两条：只在对应元素存在时出现，别的页面看不到它们。
  // （主界面以前自己内联了一份命令面板，行为与这份不一致——现在只有一份。）
  if (document.getElementById("search")) {
    CMDS.push({ t: "在安装清单里搜索", d: "聚焦顶部搜索框", run: function () {
      close();
      var el = document.getElementById("search");
      if (el) el.focus();
    } });
  }
  if (document.getElementById("checkUpdates")) {
    CMDS.push({ t: "更新已安装软件", d: "列出可升级的已装软件，逐项更新", run: function () {
      close();
      var b = document.getElementById("checkUpdates");
      if (b) b.click();
    } });
  }
  // 只列出服务端返回的「当前平台可用」清单，避免 macOS 清单出现在 Windows 上。
  fetch("/api/toollists").then(function (r) { return r.json(); }).then(function (d) {
    (d.toollists || []).forEach(function (b) {
      if (b.equivalences > 0) {
        CMDS.push({ t: "逐条决策 · " + b.title, d: "用平替滑卡逐条决定", run: function () { location.href = "/swap?toollist=" + encodeURIComponent(b.id); } });
      }
    });
    filter("");
  }).catch(function () {});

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
  function open() { ov.hidden = false; inp.value = ""; filter(""); inp.focus(); }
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
      var c = CMDS[i], st = fscore(c.t, q), sd = fscore(c.d, q);
      var sc = st >= 0 ? st : (sd >= 0 ? sd - 300 : -1);
      if (sc >= 0) scored.push({ c: c, s: sc });
    }
    scored.sort(function (a, b) { return b.s - a.s; });
    shown = scored.map(function (x) { return x.c; });
    sel = 0; paint();
  }
  function groupOf(c) { return (c.t === "回到顶部" || c.t === "刷新") ? "动作" : "导航"; }
  function paint() {
    if (!shown.length) { list.innerHTML = '<li class="cmdk-empty">没有匹配的命令</li>'; return; }
    var html = "", lastG = null;
    shown.forEach(function (c, i) {
      var g = groupOf(c);
      if (g !== lastG) { html += '<li class="cmdk-grp">' + esc(g) + '</li>'; lastG = g; }
      html += '<li class="cmdk-item ' + (i === sel ? "on" : "") + '" data-i="' + i + '">' +
        '<div><div class="ct">' + esc(c.t) + '</div><div class="cd">' + esc(c.d) + '</div></div>' +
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
