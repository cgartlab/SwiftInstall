/* ============================================================
   SwiftInstall · shell
   单一外壳：视图切换 / 数据层 / 动效 / 命令面板
   零依赖，无构建步骤。
   ============================================================ */
(function () {
  "use strict";

  /* ---------------- 基础工具 ---------------- */
  const $ = (s, r) => (r || document).querySelector(s);
  const t = (window.sisI18n && window.sisI18n.t) || ((k) => k);
  const $$ = (s, r) => Array.prototype.slice.call((r || document).querySelectorAll(s));
  const esc = (s) => String(s == null ? "" : s).replace(/[&<>"']/g, (c) => (
    { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]
  ));
  const icon = (slug, name) => {
    if (!slug) return `<span class="row-icon">${esc((name || "?").slice(0, 1).toUpperCase())}</span>`;
    return `<span class="row-icon"><img src="/icons/${esc(slug)}.svg" alt="" loading="lazy"
      onerror="this.remove();this.parentNode.textContent='${esc((name || "?").slice(0, 1).toUpperCase())}'"></span>`;
  };

  const ICONS = {
    git: "git", gh: "github", "python@3.12": "python", node: "nodedotjs", pnpm: "pnpm",
    go: "go", bat: "bat", htop: "htop", neovim: "neovim", tmux: "tmux", zsh: "zsh",
    starship: "starship", "visual-studio-code": "vscode", iterm2: "iterm2", figma: "figma",
    krita: "krita", blender: "blender", "unity-hub": "unity", telegram: "telegram",
    wechat: "wechat", notion: "notion", obsidian: "obsidian", raycast: "raycast",
    loop: "loop", steam: "steam", scrcpy: "android", "squirrel-app": "rime", mas: "appstore",
    keka: "keka", "imageoptim": "imageoptim", inkscape: "inkscape", gimp: "gimp",
  };

  const LIC = { oss: "license.oss", free: "license.free", freemium: "license.freemium", paid: "license.paid" };
  const licLabel = (v) => (LIC[v] ? t(LIC[v]) : "");

  // 许可徽标：唯一出口。"够不够用"是产品判断，不能只在一个界面显示。
  function licenseChip(it) {
    if (it.license === "freemium") {
      if (it.free_tier_enough === true) return `<span class="chip">${esc(t("license.freemiumEnough"))}</span>`;
      if (it.free_tier_enough === false) return `<span class="chip chip-warn">${esc(t("license.freemiumLimited"))}</span>`;
      return `<span class="chip chip-accent">${esc(t("license.freemium"))}</span>`;
    }
    const l = licLabel(it.license);
    return l ? `<span class="chip chip-accent">${esc(l)}</span>` : "";
  }

  // 距上次核验的天数。坏日期/空值一律按"待复核"处理，不能比空值更显新鲜。
  function verifiedDays(v) {
    const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(v || ""));
    if (!m) return Infinity;
    const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
    const t = new Date();
    t.setHours(0, 0, 0, 0);
    return Math.round((t - d) / 86400000);
  }

  const KIND = { cask: "kind.app", formula: "kind.cli", winget: "kind.app" };

  async function api(path, opts) {
    const r = await fetch(path, opts);
    const ct = r.headers.get("content-type") || "";
    const body = ct.includes("json") ? await r.json() : await r.text();
    if (!r.ok) {
      const err = new Error((body && body.error) || t("error.requestFailed", { status: r.status }));
      err.body = body;
      throw err;
    }
    return body;
  }

  /* ---------------- 状态 ---------------- */
  const S = {
    view: "library",
    packages: [],
    installed: {},
    stateLoaded: false,
    statusLoaded: false,
    selected: new Set(),
    catalogs: [],
    catalogsLoaded: false,
    catalogsError: "",
    catalogId: "",
    catalog: null,
    audit: null,
    health: null,
    deck: [],
    deckIndex: 0,
    decidedSwap: [],
    decidedKeep: [],
    query: "",
    filter: "all",
    running: false,
    detailId: "",
  };

  /* ---------------- toast ---------------- */
  let toastEl = null;
  function toast(msg) {
    if (!toastEl) {
      toastEl = document.createElement("div");
      toastEl.className = "toast";
      toastEl.setAttribute("role", "status");
      toastEl.setAttribute("aria-live", "polite");
      document.body.appendChild(toastEl);
    }
    toastEl.textContent = msg;
    toastEl.classList.add("show");
    clearTimeout(toastEl._t);
    toastEl._t = setTimeout(() => toastEl.classList.remove("show"), 2200);
  }

  /* ---------------- 路由 ---------------- */
  const ORDER = ["library", "discover", "scan", "decide", "health", "share"];
  const META = {
    library: { k: "meta.library", s: () => t("meta.library.sub", { n: S.packages.length }) },
    discover: { k: "meta.discover", s: () => t("meta.discover.sub", { n: S.catalogs.length }) },
    scan: { k: "meta.scan", s: () => t("meta.scan.sub") },
    decide: { k: "meta.decide", s: () => t("meta.decide.sub") },
    health: { k: "meta.health", s: () => t("meta.health.sub") },
    share: { k: "meta.share", s: () => t("meta.share.sub") },
  };

  function go(view, dir) {
    if (!ORDER.includes(view)) view = "library";
    const forward = dir == null ? ORDER.indexOf(view) >= ORDER.indexOf(S.view) : dir > 0;
    if (view !== S.view) {
      const oldEl = $(`.view[data-view="${S.view}"]`);
      const newEl = $(`.view[data-view="${view}"]`);
      if (oldEl) oldEl.hidden = true;
      if (newEl) {
        newEl.hidden = false;
        newEl.classList.remove("enter-forward", "enter-back");
        void newEl.offsetWidth;
        newEl.classList.add(forward ? "enter-forward" : "enter-back");
      }
    }
    if (view !== "library" && $("#detailCol") && !$("#detailCol").hidden) closeDetail();
    S.view = view;
    $$(".rail-item[data-view]").forEach((b) => {
      if (b.dataset.view === view) b.setAttribute("aria-current", "page");
      else b.removeAttribute("aria-current");
    });
    $("#viewTitle").textContent = t(META[view].k);
    $("#viewSub").textContent = META[view].s();
    if (location.hash !== "#/" + view) history.replaceState(null, "", "#/" + view);
    moveIndicator();
    render(view);
  }

  function moveIndicator() {
    const active = $('.rail-item[aria-current="page"]');
    const ind = $("#railIndicator");
    if (!active || !ind) return;
    const r = active.getBoundingClientRect();
    const rail = $(".rail").getBoundingClientRect();
    ind.style.height = "18px";
    ind.style.transform = `translateY(${r.top - rail.top + (r.height - 18) / 2}px)`;
  }

  function updateSub() {
    const el = $("#viewSub");
    if (el) el.textContent = META[S.view].s();
  }

  function render(view) {
    if (view === "library") renderLibrary();
    if (view === "discover") renderDiscover();
    if (view === "scan") renderScan();
    if (view === "decide") renderDecide();
    if (view === "health") renderHealth();
    if (view === "share") renderShare();
    updateSub();
  }

  /* ---------------- 数据 ---------------- */
  async function loadState() {
    try {
      const st = await api("/api/state");
      S.packages = st.packages || [];
      $("#stBackend").textContent = st.backend || "—";
      $("#stSource").textContent = st.first_run ? t("status.firstRun") : (st.source || "");
      S.stateLoaded = true;
      renderLibrary();
      updateSub();
    } catch (e) {
      $("#libList").innerHTML = `<div class="empty"><strong>${t("empty.stateFailed.title")}</strong><p>${esc(e.message)}</p></div>`;
    }
  }

  async function loadStatus() {
    try {
      const st = await api("/api/status");
      S.installed = st.installed || {};
      S.statusLoaded = true;
      renderLibrary();
      updateSub();
      if (S.detailId && $("#detailCol") && !$("#detailCol").hidden) openDetail(S.detailId);
    } catch (e) {
      toast(t("toast.statusFailed", { msg: e.message }));
    }
  }

  async function loadCatalogs() {
    try {
      const r = await api("/api/toollists");
      S.catalogs = Array.isArray(r) ? r : (r.toollists || []);
      if (!S.catalogId && S.catalogs.length) S.catalogId = S.catalogs[0].id;
      S.catalogsLoaded = true;
      S.catalogsError = "";
      renderDiscover();
      updateSub();
      if (S.view === "decide" || S.view === "share") render(S.view);
    } catch (e) {
      S.catalogsLoaded = true;
      S.catalogsError = e.message;
      renderDiscover();
    }
  }

  async function loadCatalog(id) {
    try {
      S.catalog = await api("/api/toollist?toollist=" + encodeURIComponent(id));
      S.catalogId = id;
      renderDiscover();
      if (S.view === "share") renderShare();
    } catch (e) {
      toast(t("toast.catalogFailed", { msg: e.message }));
    }
  }

  /* ---------------- 清单视图 ---------------- */
  function visiblePackages() {
    const q = S.query.trim().toLowerCase();
    return S.packages.filter((p) => {
      if (q && !(p.id.toLowerCase().includes(q) || (p.category || "").toLowerCase().includes(q))) return false;
      if (S.filter === "installed") return !!S.installed[p.id];
      if (S.filter === "missing") return !S.installed[p.id];
      return true;
    });
  }

  function renderLibrary() {
    const host = $("#libList");
    if (!host) return;
    // 没有清单时，筛选栏没有意义——隐藏它，让首启引导成为唯一焦点。
    const filterBar = $("#view-library .listbar");
    if (filterBar) filterBar.style.display = S.packages.length ? "" : "none";
    const skeleton = () => {
      host.innerHTML = Array.from({ length: 6 }).map(() =>
        `<div class="skeleton-row"><span class="skeleton"></span><span class="skeleton" style="width:38%"></span></div>`).join("");
    };

    // 优先级：加载中 → 真空态 → 无匹配（避免"先闪一下没结果"）
    if (!S.stateLoaded) { skeleton(); return; }
    if (!S.packages.length) {
      // 首启：给出三步路径，而不是一句"去发现"。三步是真实顺序，所以用编号。
      host.innerHTML = `<div class="onboarding">
        <h2 class="view-title">${t("onboarding.title")}</h2>
        <p class="view-sub">${t("onboarding.sub")}</p>
        <ol class="steps">
          <li><span class="step-n">1</span>
            <div><b>${t("onboarding.s1.title")}</b><span>${t("onboarding.s1.body")}</span></div></li>
          <li><span class="step-n">2</span>
            <div><b>${t("onboarding.s2.title")}</b><span>${t("onboarding.s2.body")}</span></div></li>
          <li><span class="step-n">3</span>
            <div><b>${t("onboarding.s3.title")}</b><span>${t("onboarding.s3.body")}</span></div></li>
        </ol>
        <div class="listbar" style="padding-top:0">
          <button class="btn btn-primary" id="goDiscover">${t("onboarding.cta.pick")}</button>
          <button class="btn" id="goScan">${t("onboarding.cta.scan")}</button>
          <span class="toolbar-spacer"></span>
          <label class="btn btn-ghost" style="cursor:pointer">${t("action.import")}<input id="importOnboard" type="file" accept=".yaml,.yml,.txt" hidden></label>
        </div>
      </div>`;
      const b = $("#goDiscover");
      if (b) b.onclick = () => go("discover", 1);
      const sc = $("#goScan");
      if (sc) sc.onclick = () => go("scan", 1);
      const im = $("#importOnboard");
      if (im) im.onchange = importCatalog;
      updateSelBar();
      return;
    }
    if (!S.statusLoaded) { skeleton(); return; }

    const list = visiblePackages();
    if (!list.length) {
      host.innerHTML = `<div class="empty"><strong>${t("empty.noMatch.title")}</strong><p>${t("empty.noMatch.body")}</p></div>`;
      updateSelBar();
      return;
    }

    const groups = new Map();
    list.forEach((p) => {
      const c = p.category || t("category.none");
      if (!groups.has(c)) groups.set(c, []);
      groups.get(c).push(p);
    });

    let html = "";
    groups.forEach((items, cat) => {
      html += `<div class="group-head">${esc(cat)}<span class="count num">${items.length}</span></div><div class="rows stagger">`;
      items.forEach((p) => {
        const on = !!S.installed[p.id];
        html += `<div class="row" data-id="${esc(p.id)}" role="listitem" tabindex="0" aria-current="${String(p.id === S.detailId)}">
          <input type="checkbox" ${S.selected.has(p.id) ? "checked" : ""} aria-label="${esc(t("action.selectItem", { name: p.id }))}">
          ${icon(ICONS[p.id], p.id)}
          <span class="row-main">
            <span class="row-name">${esc(p.id)}</span>
            ${p.kind === "cask" || p.kind === "winget" ? `<span class="chip row-kind">${esc(t(KIND[p.kind]))}</span>` : ""}
            ${p.homepage ? `<a class="row-site" href="${esc(p.homepage)}" target="_blank" rel="noopener noreferrer" title="${esc(t("detail.site"))} · ${esc(domainOf(p.homepage))}" aria-label="${esc(t("detail.site"))}: ${esc(p.id)}">↗</a>` : ""}
          </span>
          <span class="pill ${on ? "pill-on" : "pill-off"}"><span class="dot"></span>${on ? t("status.installed") : t("status.missing")}</span>
        </div>`;
      });
      html += "</div>";
    });
    host.innerHTML = html;

    // stagger 上限，避免长列表全在动
    $$(".rows.stagger", host).forEach((g) => {
      Array.prototype.forEach.call(g.children, (row, i) => {
        row.style.animationDelay = Math.min(i, 8) * 22 + "ms";
      });
    });

    $$(".row", host).forEach((row) => {
      const id = row.dataset.id;
      const cb = $('input[type="checkbox"]', row);
      cb.onchange = (e) => {
        e.stopPropagation();
        if (cb.checked) S.selected.add(id); else S.selected.delete(id);
        updateSelBar();
      };
      cb.onclick = (e) => e.stopPropagation();
      // 官网是行内的独立链接：点它不能顺带打开详情。
      $$(".row-site", row).forEach((a) => (a.onclick = (e) => e.stopPropagation()));
      row.onclick = () => openDetail(id, false);
      row.onkeydown = (e) => {
        // 行内的官网链接/复选框有自己的键盘行为；只有焦点在行本身时才打开详情。
        if (e.target !== row) return;
        if (e.key === "Enter" || e.key === " ") { e.preventDefault(); openDetail(id, true); }
      };
    });
    updateSelBar();
  }

  function updateSelBar() {
    const n = S.selected.size;
    const c = $("#selCount");
    if (c) c.textContent = n;
    const inst = $("#installBtn"), unin = $("#uninstallBtn");
    if (inst) inst.disabled = S.running || n === 0;
    if (unin) unin.disabled = S.running || n === 0;
    const bar = $("#actionbar");
    if (bar) bar.classList.toggle("show", n > 0);
    const hint = $("#stHint");
    if (hint) hint.textContent = n ? t("action.selected", { n }) : "";
  }

  /* ---------------- 详情（右侧并置列） ---------------- */
  let drawerEl = null;
  let drawerReturnFocus = null;

  // 抽屉是 aria-modal 对话框：打开时把焦点移进去，关闭时还给来源，Tab 不跑出抽屉。
  function mountDrawer() {
    document.body.appendChild(drawerEl);
    drawerReturnFocus = document.activeElement;
    const first = drawerEl.querySelector("input:not([type=hidden]), select, textarea, button, a[href]");
    if (first) first.focus();
    drawerEl.addEventListener("keydown", (e) => {
      if (e.key !== "Tab" || !drawerEl) return;
      const items = Array.from(drawerEl.querySelectorAll("button, input, select, textarea, a[href]"))
        .filter((el) => !el.disabled && el.offsetParent !== null);
      if (!items.length) return;
      const firstEl = items[0], lastEl = items[items.length - 1];
      if (e.shiftKey && document.activeElement === firstEl) { e.preventDefault(); lastEl.focus(); }
      else if (!e.shiftKey && document.activeElement === lastEl) { e.preventDefault(); firstEl.focus(); }
    });
  }

  function closeDrawer() {
    if (drawerEl) { drawerEl.remove(); drawerEl = null; }
    if (drawerReturnFocus && drawerReturnFocus.isConnected) {
      drawerReturnFocus.focus();
    } else {
      const fallback = $("#cmdkBtn");
      if (fallback) fallback.focus();
    }
    drawerReturnFocus = null;
  }

  // 只显示域名，用户能一眼看出是不是官方站点。
  function domainOf(u) {
    try { return new URL(u).hostname.replace(/^www\./, ""); } catch { return u; }
  }

  let detailReturnFocus = null;

  function closeDetail() {
    const col = $("#detailCol");
    if (!col) return;
    const hadFocusInside = !!(document.activeElement && col.contains(document.activeElement));
    S.detailId = "";
    col.hidden = true;
    col.innerHTML = "";
    const main = $(".main");
    if (main) main.classList.remove("detail-open");
    const sel = $('.row[aria-current="true"]');
    if (sel) sel.removeAttribute("aria-current");
    if (location.hash.indexOf("#/library/") === 0) history.replaceState(null, "", "#/library");
    if (hadFocusInside) {
      // j/k 高亮后 Enter 打开时，document.activeElement 是 BODY；
      // 这种情况回落到当前高亮行，而不是把焦点丢回文档开头。
      const fallback = $(".row.kb");
      const target = detailReturnFocus && detailReturnFocus !== document.body && detailReturnFocus.isConnected
        ? detailReturnFocus
        : fallback;
      if (target && target.isConnected) target.focus();
    }
    detailReturnFocus = null;
  }

  async function openDetail(id, focusInto) {
    const col = $("#detailCol");
    if (!col) return;
    detailReturnFocus = document.activeElement;
    const p = S.packages.find((x) => x.id === id) || { id };
    // 官网来自清单本身，离线可用；不依赖 /api/info 的 Homebrew 查询。
    const item = (S.catalog && S.catalog.items || []).find(
      (x) => x.brew === id || x.winget === id || x.name === id,
    );
    const on = !!S.installed[id];

    S.detailId = id;
    col.hidden = false;
    col.setAttribute("aria-label", t("detail.aria", { name: id }));
    $(".main").classList.add("detail-open");
    $$("#libList .row").forEach((r) => r.setAttribute("aria-current", String(r.dataset.id === id)));

    col.innerHTML = `
      <div class="drawer-head">
        ${icon(ICONS[id], id)}
        <div style="flex:1;min-width:0">
          <div class="drawer-title">${esc(id)}</div>
          <div class="view-sub">${esc(p.category || t("category.none"))}</div>
        </div>
        <button class="btn btn-ghost btn-icon" data-close aria-label="${t("detail.close")}">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </button>
      </div>
      <div class="drawer-body">
        <dl class="kv">
          <dt>${t("detail.kind")}</dt><dd>${esc(KIND[p.kind] ? t(KIND[p.kind]) : t("detail.auto"))}</dd>
          <dt>${t("detail.status")}</dt><dd>${on ? t("status.installed") : t("status.missing")}</dd>
          ${item && item.homepage ? `<dt>${t("detail.site")}</dt><dd><a class="ext-link" href="${esc(item.homepage)}" target="_blank" rel="noopener noreferrer" title="${esc(item.homepage)}">${esc(domainOf(item.homepage))}</a></dd>` : ""}
        </dl>
        <div id="detailInfo" class="view-sub">${t("detail.loading")}</div>
      </div>
      <div class="drawer-foot">
        <button class="btn" data-close>${t("common.close")}</button>
        <span class="toolbar-spacer"></span>
        <button class="btn btn-primary" id="detailAct">${on ? t("detail.uninstall") : t("detail.install")}</button>
      </div>`;

    $$("[data-close]", col).forEach((b) => (b.onclick = closeDetail));
    if (focusInto) {
      const close = $("[data-close]", col);
      if (close) close.focus();
    }
    const act = $("#detailAct", col);
    act.onclick = () => { closeDetail(); run(S.installed[id] ? "uninstall" : "install", [id]); };
    if (location.hash !== "#/library/" + id) history.replaceState(null, "", "#/library/" + id);

    try {
      const info = await api("/api/info?name=" + encodeURIComponent(id));
      const box = $("#detailInfo");
      if (!box) return;
      const rows = [];
      if (info.desc) rows.push(`<p>${esc(info.desc)}</p>`);
      if (info.version) rows.push(`<dl class="kv"><dt>${t("detail.version")}</dt><dd class="mono">${esc(info.version)}</dd></dl>`);
      // 清单里已有官网就不重复；否则用 /api/info 的（服务端已优先返回清单值）。
      if (info.homepage && !(item && item.homepage)) {
        rows.push(`<dl class="kv"><dt>${t("detail.site")}</dt><dd><a class="ext-link" href="${esc(info.homepage)}" target="_blank" rel="noopener noreferrer" title="${esc(info.homepage)}">${esc(domainOf(info.homepage))}</a></dd></dl>`);
      }
      box.innerHTML = rows.join("") || `<span class="view-sub">${t("detail.noInfo")}</span>`;
    } catch (e) {
      const box = $("#detailInfo");
      if (box) box.innerHTML = `<span class="view-sub">${esc(t("detail.infoFailed", { msg: e.message }))}</span>`;
    }
  }

  /* ---------------- 执行（SSE） ---------------- */
  function run(action, ids) {
    if (S.running || !ids.length) return;
    S.running = true;
    updateSelBar();

    const dock = document.createElement("div");
    dock.className = "progress-dock";
    dock.innerHTML = `
      <div class="pd-head"><span id="pdTitle">${action === "install" ? t("run.installing") : t("run.uninstalling")}</span>
        <span class="num" id="pdCount">0 / ${ids.length}</span></div>
      <div class="bar"><i id="pdBar"></i></div>
      <div class="pd-list" id="pdList"></div>`;
    document.body.appendChild(dock);

    const bar = $("#pdBar", dock), cnt = $("#pdCount", dock), list = $("#pdList", dock);
    let done = 0, failed = 0;

    const es = new EventSource(`/api/run?action=${action}&ids=${encodeURIComponent(ids.join(","))}`);
    es.addEventListener("start", (ev) => {
      const d = JSON.parse(ev.data);
      cnt.textContent = `0 / ${d.total}`;
    });
    es.addEventListener("progress", (ev) => {
      const d = JSON.parse(ev.data);
      done = d.index;
      if (d.status === "failed") failed++;
      const row = document.createElement("div");
      row.className = "pd-row";
      row.innerHTML = `<span class="pd-ic ${d.status === "failed" ? "check-no" : "check-ok"}">${d.status === "failed" ? "!" : "✓"}</span>
        <span class="mono">${esc(d.id)}</span>
        <span class="toolbar-spacer"></span>
        <span class="view-sub num">${(d.duration_ms / 1000).toFixed(1)}s</span>`;
      list.appendChild(row);
      list.scrollTop = list.scrollHeight;
      cnt.textContent = `${done} / ${d.total}`;
      bar.style.transform = `scaleX(${Math.min(1, done / Math.max(1, d.total))})`;
    });
    es.addEventListener("done", (ev) => {
      let d = {};
      try { d = JSON.parse(ev.data); } catch (_) {}
      es.close();
      S.running = false;
      bar.style.transform = "scaleX(1)";
      if (d.error) {
        $("#pdTitle", dock).textContent = t("run.failedTitle");
        toast(t("toast.runFailed", { msg: d.error }));
      } else {
        const failN = d.failed != null ? d.failed : failed;
        $("#pdTitle", dock).textContent = failN > 0
          ? t("run.partial", { n: failN })
          : (action === "install" ? t("run.installDone") : t("run.uninstallDone"));
      }
      const close = document.createElement("button");
      close.className = "btn btn-sm";
      close.textContent = t("run.collapse");
      close.style.marginTop = "var(--s-2)";
      close.onclick = () => dock.remove();
      dock.appendChild(close);
      S.selected.clear();
      updateSelBar();
      loadStatus();
      toast(action === "install" ? t("toast.installed", { n: done }) : t("toast.uninstalled", { n: done }));
      setTimeout(() => { if (dock.parentNode) dock.remove(); }, 6000);
    });
    es.onerror = () => {
      es.close();
      S.running = false;
      updateSelBar();
      $("#pdTitle", dock).textContent = t("run.interrupted");
      toast(t("toast.interrupted"));
      setTimeout(() => { if (dock.parentNode) dock.remove(); }, 4000);
    };
  }

  /* ---------------- 发现视图 ---------------- */
  // 目录卡片上的"待复核"数量必须与列表里的徽标同源，否则两处对不上。
  function refreshCatMeta() {
    const c = S.catalog;
    if (!c) return;
    const staleItems = (c.items || []).filter((it) => verifiedDays(it.verified_at) > 365).length;
    const staleEqs = (c.equivalences || []).filter((eq) => verifiedDays(eq.verified_at) > 365).length;
    const stale = staleItems + staleEqs;
    const card = document.querySelector(`.cat-card[data-cat="${c.id}"] .cat-meta`);
    if (!card) return;
    card.textContent = t("discover.cardMeta", { n: (c.items || []).length, m: (c.equivalences || []).length }) +
      (stale ? t("discover.cardStale", { n: stale }) : "");
  }

  async function renderDiscover() {
    const grid = $("#catGrid");
    if (!grid) return;
    if (!S.catalogs.length) {
      if (S.catalogsError) {
        grid.innerHTML = `<div class="empty">
          <strong>${t("empty.catalogsFailed.title")}</strong><p>${esc(S.catalogsError)}</p>
          <button class="btn" id="catRetry">${t("common.retry")}</button></div>`;
        const r = $("#catRetry");
        if (r) r.onclick = () => { S.catalogsError = ""; S.catalogsLoaded = false; loadCatalogs(); };
        return;
      }
      if (!S.catalogsLoaded) {
        grid.innerHTML = Array.from({ length: 3 }).map(() =>
          `<div class="cat-card"><span class="skeleton" style="width:70%"></span><span class="skeleton" style="width:40%;margin-top:8px"></span></div>`).join("");
        return;
      }
      grid.innerHTML = `<div class="empty">
        <strong>${t("empty.catalogs.title")}</strong>
        <p>${t("empty.catalogs.body")}</p>
        <label class="btn btn-primary" style="cursor:pointer">${t("action.import")}<input id="importEmpty" type="file" accept=".yaml,.yml,.txt" hidden></label>
      </div>`;
      const f = $("#importEmpty");
      if (f) f.onchange = importCatalog;
      return;
    }
    grid.innerHTML = S.catalogs.map((c) => `
      <button class="cat-card" data-cat="${esc(c.id)}" aria-pressed="${String(c.id === S.catalogId)}">
        <span class="cat-title">${esc(c.title)}</span>
        <span class="cat-meta num">${esc(t("discover.cardMeta", { n: c.items, m: c.equivalences }) + (c.stale ? t("discover.cardStale", { n: c.stale }) : ""))}</span>
      </button>`).join("");
    $$(".cat-card", grid).forEach((b) => (b.onclick = () => loadCatalog(b.dataset.cat)));

    const host = $("#catDetail");
    if (!S.catalog || S.catalog.id !== S.catalogId) {
      if (!S.catalog) await loadCatalog(S.catalogId);
      return;
    }
    const c = S.catalog;
    const byCat = new Map();
    (c.items || []).forEach((it) => {
      const k = it.category || t("category.other");
      if (!byCat.has(k)) byCat.set(k, []);
      byCat.get(k).push(it);
    });
    let items = "";
    byCat.forEach((arr, cat) => {
      items += `<div class="group-head">${esc(cat)}<span class="count num">${arr.length}</span></div><div class="stagger">`;
      arr.forEach((it) => {
        const meta = [];
        if (it.alternative_to) meta.push(esc(t("discover.alternativeTo", { name: it.alternative_to })));
        if (it.maintenance === "slow" || it.maintenance === "dormant") {
          meta.push(esc(it.maintenance === "dormant" ? t("discover.dormant") : t("discover.slow")));
        }
        if (it.privacy === "local-only") meta.push(esc(t("discover.localOnly")));
        else if (it.privacy === "cloud-required") meta.push(esc(t("discover.cloudRequired")));
        if (it.verified_at) meta.push(esc(t("discover.verified", { date: String(it.verified_at).slice(0, 7) })));

        const stale = verifiedDays(it.verified_at) > 365;

        items += `<div class="item">
          ${icon(ICONS[it.name], it.name)}
          <div>
            <div class="item-name">${esc(it.name)}
              ${licenseChip(it)}
              ${stale ? `<span class="chip chip-warn">${esc(t("common.stale"))}</span>` : ""}
            </div>
            <div class="item-why">${esc(it.why || "")}</div>
            ${meta.length ? `<div class="item-meta-row">${meta.map((m) => `<span class="item-meta">${m}</span>`).join("")}</div>` : ""}
          </div>
          <span class="row-meta">${esc(it.role || "")}</span>
        </div>`;
      });
      items += "</div>";
    });

    const itemCount = (c.items || []).length;
    host.innerHTML = `
      <div style="display:flex;align-items:baseline;gap:var(--s-3);flex-wrap:wrap">
        <h2 class="view-title">${esc(c.title)}</h2>
        <span class="view-sub">${esc(c.audience || "")}</span>
      </div>
      <div class="listbar">
        <button class="btn btn-primary" id="catAsPreset">${t("action.setAsPreset")}</button>
        <button class="btn" id="catScan">${t("action.scanCatalog")}</button>
        <button class="btn" id="catDecide">${t("action.decideCatalog")}</button>
        <a class="btn" href="/api/toollist/export?toollist=${encodeURIComponent(c.id)}" download>${t("action.export")}</a>
        <span class="toolbar-spacer"></span>
        <label class="btn" style="cursor:pointer">${t("action.import")}<input id="importFile" type="file" accept=".yaml,.yml,.txt" hidden></label>
      </div>
      ${itemCount ? items : `<div class="empty"><strong>${t("empty.catalogEmpty.title")}</strong>
        <p>${t("empty.catalogEmpty.body")}</p>
        <label class="btn" style="cursor:pointer">${t("action.import")}<input id="importEmptyCat" type="file" accept=".yaml,.yml,.txt" hidden></label>
      </div>`}`;

    const fe = $("#importEmptyCat");
    if (fe) fe.onchange = importCatalog;

    $("#catAsPreset").onclick = () => saveAsPreset(c);
    $("#catScan").onclick = () => { go("scan", 1); startScan(c.id); };
    $("#catDecide").onclick = () => { buildDeck(c); go("decide", 1); };
    $("#importFile").onchange = importCatalog;
    refreshCatMeta();
  }

  async function saveAsPreset(c) {
    try {
      // install_id 由服务端按当前平台算好（Windows 优先 winget），前端不再自己猜。
      const packages = (c.items || []).map((it) => ({
        id: it.install_id || it.name,
        category: it.category || "",
      })).filter((p) => p.id);
      const r = await api("/api/preset?action=save", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: c.id, packages }),
      });
      toast(t("toast.presetSaved", { n: r.total }));
      await loadState();
      go("library", 0);
    } catch (e) {
      toast(t("toast.saveFailed", { msg: e.message }));
    }
  }

  async function importCatalog(ev) {
    const file = ev.target.files && ev.target.files[0];
    if (!file) return;
    try {
      const text = await file.text();
      const r = await api("/api/toollist/import", { method: "POST", headers: { "Content-Type": "application/x-yaml" }, body: text });
      toast(t("toast.imported", { title: r.title || r.id, n: r.items }));
      await loadCatalogs();
      await loadCatalog(r.id);
    } catch (e) {
      const ps = (e.body && e.body.problems) || [];
      if (ps.length) {
        const head = ps.slice(0, 3).map((p) => `${p.where}: ${p.msg}`).join(t("common.problemSep"));
        toast(t("toast.importRejected", {
          msg: head + (ps.length > 3 ? t("toast.importMore", { n: ps.length }) : ""),
        }));
      } else {
        toast(t("toast.importFailed", { msg: e.message }));
      }
    }
  }

  /* ---------------- 体检视图 ---------------- */
  function renderScan() {
    const host = $("#scanBody");
    if (!host) return;
    if (S.audit) { renderReport(host); return; }
    if (S._scanning) { renderScanning(host); return; }
    host.innerHTML = `
      <div class="scan-idle">
        <div class="scan-idle-copy">
          <h2>${t("scan.idleTitle")}</h2>
          <p>${t("scan.idleBody")}</p>
          <button class="btn btn-lg btn-primary" id="scanStart">${t("scan.start")}</button>
          <span class="view-sub">${t("scan.idleHint")}</span>
        </div>
        <div class="scan-checks">
          <div class="scan-check"><i aria-hidden="true"></i><div>${t("scan.check1.title")}<span><br>${t("scan.check1.desc")}</span></div></div>
          <div class="scan-check"><i aria-hidden="true"></i><div>${t("scan.check2.title")}<span><br>${t("scan.check2.desc")}</span></div></div>
          <div class="scan-check"><i aria-hidden="true"></i><div>${t("scan.check3.title")}<span><br>${t("scan.check3.desc")}</span></div></div>
          <div class="scan-check"><i aria-hidden="true"></i><div>${t("scan.check4.title")}<span><br>${t("scan.check4.desc")}</span></div></div>
        </div>
      </div>`;
    $("#scanStart").onclick = () => startScan(S.catalogId);
  }

  function renderScanning(host) {
    host.innerHTML = `<div class="scan-run">
      <div class="ring">
        <svg viewBox="0 0 100 100"><circle class="track" cx="50" cy="50" r="46"/><circle class="fill" id="ringFill" cx="50" cy="50" r="46" stroke-dasharray="289" stroke-dashoffset="289"/></svg>
        <span class="n num" id="ringN">0</span>
      </div>
      <div class="hint" id="ringHint">${t("scan.reading")}</div>
    </div>`;
  }

  function startScan(catalogId) {
    if (S._scanning) return;
    S._scanning = true;
    S.audit = null;
    renderScan();
    const steps = [t("scan.step1"), t("scan.step2"), t("scan.step3"), t("scan.step4")];
    const t0 = performance.now(), dur = 1500;
    const fill = () => {
      const p = Math.min(1, (performance.now() - t0) / dur);
      const n = $("#ringN"), f = $("#ringFill"), h = $("#ringHint");
      if (n) n.textContent = Math.round(98 * p);
      if (f) f.style.strokeDashoffset = String(289 * (1 - p));
      if (h) h.textContent = steps[Math.min(steps.length - 1, Math.floor(p * steps.length))];
      if (p < 1) requestAnimationFrame(fill);
    };
    requestAnimationFrame(fill);

    const url = "/api/audit" + (catalogId ? "?toollist=" + encodeURIComponent(catalogId) : "");
    api(url).then((rep) => {
      // 让进度条走完再切报告，避免跳变
      setTimeout(() => { S._scanning = false; S.audit = rep; renderScan(); }, 260);
    }).catch((e) => {
      S._scanning = false;
      $("#scanBody").innerHTML = `<div class="empty"><strong>${t("scan.failedTitle")}</strong><p>${esc(e.message)}</p>
        <button class="btn" id="scanRetry">${t("common.retry")}</button></div>`;
      const b = $("#scanRetry");
      if (b) b.onclick = () => renderScan();
    });
  }

  function renderReport(host) {
    const r = S.audit;
    host.innerHTML = `
      <div class="stats stagger">
        <div class="stat"><div class="stat-v num" data-count="${r.installed_count || 0}">0</div><div class="stat-l">${t("scan.statInstalled")}</div></div>
        <div class="stat"><div class="stat-v num" data-count="${(r.replaces || []).length}">0</div><div class="stat-l">${t("scan.statReplaces")}</div></div>
        <div class="stat"><div class="stat-v num" data-count="${(r.adds || []).length}">0</div><div class="stat-l">${t("scan.statAdds")}</div></div>
        <div class="stat"><div class="stat-v num" data-count="${(r.keeps || []).length}">0</div><div class="stat-l">${t("scan.statKeeps")}</div></div>
      </div>
      <div class="listbar">
        <span class="view-sub">${esc(r.catalog_title || "")}</span>
        <span class="toolbar-spacer"></span>
        <button class="btn" id="scanAgain">${t("scan.again")}</button>
        ${(r.replaces || []).length ? `<button class="btn btn-primary" id="scanDecide">${t("action.decideCatalog")}</button>` : ""}
      </div>
      <div id="scanSections"></div>`;
    countUp($$("[data-count]", host));

    const secs = [];
    if ((r.replaces || []).length) {
      secs.push(`<div class="group-head">${t("scan.secReplaces")}<span class="count num">${r.replaces.length}</span></div>` +
        r.replaces.map((x) => `<div class="item">
          ${icon(ICONS[x.from], x.from)}
          <div>
            <div class="item-name">${esc(x.from)} → <span style="color:var(--accent)">${esc(x.name)}</span>
              ${licenseChip(x)}${x.stale === "stale" ? ` <span class="chip chip-warn">${esc(t("common.stale"))}</span>` : ""}</div>
            <div class="item-why">${esc(x.why || "")}</div>
            ${x.homepage ? `<a class="ext-link" href="${esc(x.homepage)}" target="_blank" rel="noopener noreferrer" title="${esc(t("detail.site"))} · ${esc(domainOf(x.homepage))}">${esc(t("detail.site"))} · ${esc(domainOf(x.homepage))}</a>` : ""}
          </div>
          <span class="row-meta">${esc(x.role || "")}</span>
        </div>`).join(""));
    }
    if ((r.adds || []).length) {
      secs.push(`<div class="group-head">${t("scan.statAdds")}<span class="count num">${r.adds.length}</span></div>` +
        r.adds.map((x) => `<div class="item">
          ${icon(ICONS[x.name], x.name)}
          <div><div class="item-name">${esc(x.name)} <span class="chip chip-accent">${esc(licLabel(x.license))}</span></div>
          <div class="item-why">${esc(x.why || "")}</div>
            ${x.homepage ? `<a class="ext-link" href="${esc(x.homepage)}" target="_blank" rel="noopener noreferrer" title="${esc(t("detail.site"))} · ${esc(domainOf(x.homepage))}">${esc(t("detail.site"))} · ${esc(domainOf(x.homepage))}</a>` : ""}</div>
          <span class="row-meta">${esc(x.role || "")}</span>
        </div>`).join(""));
    }
    if ((r.keeps || []).length) {
      secs.push(`<div class="group-head">${t("scan.statKeeps")}<span class="count num">${r.keeps.length}</span></div>
        <div class="item"><div class="item-why">${r.keeps.map((k) => esc(k)).join(esc(t("common.listSep")))}</div></div>`);
    }
    if (!secs.length) secs.push(`<div class="empty"><p>${t("scan.emptyBody")}</p></div>`);
    $("#scanSections").innerHTML = secs.join("");

    $("#scanAgain").onclick = () => { S.audit = null; renderScan(); };
    const d = $("#scanDecide");
    if (d) d.onclick = () => { buildDeckFromReport(r); go("decide", 1); };
  }

  function countUp(nodes) {
    nodes.forEach((n) => {
      const to = Number(n.dataset.count || 0);
      const t0 = performance.now(), dur = 520;
      const tick = () => {
        const p = Math.min(1, (performance.now() - t0) / dur);
        n.textContent = String(Math.round(to * (1 - Math.pow(1 - p, 3))));
        if (p < 1) requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    });
  }

  /* ---------------- 决策视图 ---------------- */
  function buildDeck(cat) {
    S.deck = (cat.equivalences || []).map((eq) => ({
      from: (eq.from || [""])[0],
      fromRole: eq.from_role || "",
      name: eq.to.name,
      id: eq.to.install_id || eq.to.name,
      homepage: eq.to.homepage || "",
      license: eq.to.license,
      why: eq.why,
      playbook: eq.playbook || null,
    }));
    S.deckIndex = 0;
    S.decidedSwap = [];
    S.decidedKeep = [];
  }
  function buildDeckFromReport(r) {
    // /api/audit 的 replaces 已经带 homepage；这里必须一并映射，
    // 否则从体检进入决策的卡片会没有官网链接（QA 第三十轮 P1）。
    S.deck = (r.replaces || []).map((x) => ({
      from: x.from, fromRole: x.role || "", name: x.name, license: x.license,
      why: x.why, playbook: x.playbook || null,
      id: x.brew || x.name, homepage: x.homepage || "",
    }));
    S.deckIndex = 0; S.decidedSwap = []; S.decidedKeep = [];
  }

  async function renderDecide() {
    const host = $("#decideBody");
    if (!host) return;
    if (!S.catalogId && S.catalogs.length) S.catalogId = S.catalogs[0].id;
    if (!S.catalog && S.catalogId) {
      host.innerHTML = `<div class="empty"><p>${t("decide.loading")}</p></div>`;
      await loadCatalog(S.catalogId);
      if (!host.isConnected) return;
    }
    if (!S.deck.length && S.catalog) buildDeck(S.catalog);
    const rest = S.deck.length - S.deckIndex;
    if (!S.deck.length) {
      host.innerHTML = `<div class="empty"><strong>${t("empty.decide.title")}</strong>
        <p>${t("empty.decide.body")}</p>
        <button class="btn btn-primary" id="decideGo">${t("empty.decide.cta")}</button></div>`;
      const b = $("#decideGo"); if (b) b.onclick = () => go("discover", 1);
      return;
    }
    if (!rest) {
      host.innerHTML = `<div class="empty"><strong>${t("decide.doneTitle")}</strong>
        <p>${esc(t("decide.doneBody", { swap: S.decidedSwap.length, keep: S.decidedKeep.length }))}</p>
        ${S.decidedSwap.length ? `<button class="btn btn-primary" id="decideSave">${t("decide.save")}</button>` : ""}
        <button class="btn" id="decideReset">${t("decide.reset")}</button></div>`;
      const sv = $("#decideSave");
      if (sv) sv.onclick = () => saveDecisions();
      $("#decideReset").onclick = () => { S.deckIndex = 0; S.decidedSwap = []; S.decidedKeep = []; renderDecide(); };
      return;
    }

    const cards = [];
    for (let d = 0; d < Math.min(3, rest); d++) {
      const it = S.deck[S.deckIndex + d];
      cards.push(`<div class="deck-card d${d}" data-d="${d}">
        <div class="deck-flip">
          <div class="deck-face">
            <div class="deck-who">${esc(t("decide.using"))}${it.fromRole ? esc(t("decide.usingRole", { role: it.fromRole })) : ""}</div>
            <div class="deck-names">
              <span class="deck-from">${esc(it.from)}</span>
              <span style="color:var(--faint)">→</span>
              <span class="deck-to">${esc(it.name)}</span>
            </div>
            <div class="deck-why">${esc(it.why || "")}</div>
            ${it.homepage ? `<a class="ext-link deck-site" href="${esc(it.homepage)}" target="_blank" rel="noopener noreferrer" title="${esc(t("detail.site"))} · ${esc(domainOf(it.homepage))}">${esc(t("detail.site"))} · ${esc(domainOf(it.homepage))}</a>` : ""}
            <div class="deck-foot">
              <span class="view-sub">${t("decide.hint")}</span>
            </div>
          </div>
          <div class="deck-face deck-back">
            <div class="deck-who">${t("decide.backTitle")}</div>
            <div class="deck-why">${it.playbook && it.playbook.data_fidelity ? esc(it.playbook.data_fidelity) : t("decide.noPlaybook")}</div>
            ${it.playbook && it.playbook.steps ? `<ol class="kv" style="grid-template-columns:1fr;margin-top:var(--s-3)">${it.playbook.steps.slice(0, 3).map((s) => `<li>${esc(s.title)}</li>`).join("")}</ol>` : ""}
            <div class="deck-foot"><span class="view-sub">${t("decide.backHint")}</span></div>
          </div>
        </div>
      </div>`);
    }

    host.innerHTML = `
      <div style="text-align:center;margin-top:var(--s-3)">
        <h2 class="view-title">${t("decide.title")}</h2>
        <p class="view-sub" style="margin-top:var(--s-1)">${t("decide.sub")}</p>
      </div>
      <div class="deck-stage" id="deckStage">${cards.join("")}</div>
      <div class="deck-controls">
        <button class="btn" id="dKeep">${t("decide.keep")}</button>
        <button class="btn btn-primary" id="dSwap">${t("decide.swap")}</button>
        <button class="btn" id="dDetail">${t("decide.detail")}</button>
        <button class="btn btn-ghost" id="dUndo">${t("common.undo")}</button>
      </div>
      <div class="tally"><span>${t("decide.tallySwap")} <b class="num">${S.decidedSwap.length}</b></span><span>${t("decide.tallyKeep")} <b class="num">${S.decidedKeep.length}</b></span><span>${t("decide.tallyRest")} <b class="num">${rest}</b></span></div>`;

    const top = $('.deck-card[data-d="0"]', host);
    bindDrag(top);
    $("#dKeep").onclick = () => decide("keep");
    $("#dSwap").onclick = () => decide("swap");
    $("#dDetail").onclick = () => top.classList.toggle("flipped");
    $("#dUndo").onclick = undoDecide;
  }

  function decide(kind) {
    const it = S.deck[S.deckIndex];
    if (!it) return;
    if (kind === "swap") S.decidedSwap.push(it); else S.decidedKeep.push(it);
    S.deckIndex++;
    renderDecide();
  }
  function undoDecide() {
    if (S.deckIndex === 0) return;
    S.deckIndex--;
    S.decidedSwap.pop(); // 近似回退：最后一个决定
    renderDecide();
  }

  function bindDrag(card) {
    if (!card) return;
    let sx = 0, sy = 0, dx = 0, st = 0, dragging = false;
    card.addEventListener("pointerdown", (e) => {
      if (e.target.closest("[data-flip]")) { card.classList.toggle("flipped"); return; }
      // 卡片上的官网链接是普通链接，不能触发拖拽。
      if (e.target.closest("a")) return;
      dragging = true; sx = e.clientX; sy = e.clientY; st = performance.now();
      card.classList.add("dragging"); card.setPointerCapture(e.pointerId);
    });
    card.addEventListener("pointermove", (e) => {
      if (!dragging) return;
      dx = e.clientX - sx;
      const dy = (e.clientY - sy) * 0.25;
      card.style.transform = `translate(${dx}px, ${dy}px) rotate(${dx / 24}deg)`;
    });
    const end = () => {
      if (!dragging) return;
      dragging = false;
      card.classList.remove("dragging");
      const dt = Math.max(1, performance.now() - st);
      const v = Math.abs(dx) / dt;
      if (dx > 96 || (v > 0.5 && dx > 24)) { flyOut(card, 1); decide("swap"); }
      else if (dx < -96 || (v > 0.5 && dx < -24)) { flyOut(card, -1); decide("keep"); }
      else { card.classList.add("snap"); card.style.transform = ""; setTimeout(() => card.classList.remove("snap"), 320); }
      dx = 0;
    };
    card.addEventListener("pointerup", end);
    card.addEventListener("pointercancel", end);
  }
  function flyOut(card, dir) {
    card.style.transform = `translate(${dir * 420}px, -20px) rotate(${dir * 12}deg)`;
    card.style.opacity = "0";
  }

  async function saveDecisions() {
    // 用服务端按平台算好的 install_id，避免把显示名当安装标识（brew install "Kdenlive" 会失败）
    const packages = S.decidedSwap.map((it) => ({ id: it.id || it.name, kind: "", category: t("decide.presetCategory") }));
    try {
      const r = await api("/api/preset?action=save", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: t("decide.presetName"), packages }),
      });
      toast(t("toast.presetSaved", { n: r.total }));
      await loadState();
      go("library", 1);
    } catch (e) { toast(t("toast.saveFailed", { msg: e.message })); }
  }

  /* ---------------- 自检视图 ---------------- */
  async function renderHealth() {
    const host = $("#healthBody");
    if (!host) return;
    if (!S.health) host.innerHTML = `<div class="empty"><p>${t("health.loading")}</p></div>`;
    try {
      const h = await api("/api/health");
      S.health = h;
      const pm = h.package_manager || {};
      const ins = h.installed || {};
      const tt = h.toollists_total || {};
      const llm = h.llm || {};
      const rows = [
        chk(true, t("health.system"), `${h.goos}/${h.goarch}`, ""),
        chk(pm.ok === true, t("health.pkgManager") + (pm.name ? t("health.pkgManagerName", { name: pm.name }) : ""),
          pm.ok ? t("health.available") : (pm.error || t("health.unavailable")), ""),
        chk(ins.ok === true, t("health.installedScan"), ins.ok ? t("health.installedCount", { n: ins.count }) : (ins.error || t("health.failed")), ""),
        chk((tt.stale || 0) === 0, t("health.lists"), t("health.listsSummary", { lists: tt.lists, items: tt.apps, eq: tt.equivalences }),
          (tt.stale ? t("health.staleCount", { n: tt.stale }) : t("health.allFresh"))),
        chk(true, t("health.ai"), llm.configured ? (llm.model || t("health.configured")) : t("health.aiNotConfigured"),
          llm.configured ? "" : t("health.aiHint")),
      ];
      host.innerHTML = `
        <div class="checks stagger">${rows.join("")}</div>
        <div class="listbar"><span class="view-sub">${t("health.footer")}</span>
          <span class="toolbar-spacer"></span>
          <button class="btn" id="healthAgain">${t("health.again")}</button>
          <button class="btn" id="healthCopy">${t("health.copy")}</button></div>`;
      $$(".checks > *", host).forEach((n, i) => (n.style.animationDelay = i * 24 + "ms"));
      $("#healthAgain").onclick = () => { S.health = null; renderHealth(); };
      $("#healthCopy").onclick = () => {
        navigator.clipboard.writeText(JSON.stringify(h, null, 2)).then(() => toast(t("toast.diagCopied")));
      };
    } catch (e) {
      host.innerHTML = `<div class="empty"><strong>${t("health.failedTitle")}</strong><p>${esc(e.message)}</p></div>`;
    }
  }
  function chk(ok, label, detail, value) {
    return `<div class="check">
      <span class="check-ic ${ok ? "check-ok" : "check-no"}">${ok ? "✓" : "!"}</span>
      <span><span class="check-l">${esc(label)}</span><br><span class="check-d">${esc(detail)}</span></span>
      <span class="check-v">${esc(value)}</span></div>`;
  }

  /* ---------------- 分享视图 ---------------- */
  // 只有整份清单都带官网时才显示"每条附官网"——导入的自建清单不保证。
  // 返回 ""（不显示）/ "weak"（每条附官网）/ "strong"（只指向官方站点）。
  // 导入清单的官网没有经过我们核验，只能用弱措辞。
  function trustLevel(c) {
    const items = c.items || [];
    if (!items.length || !items.every((it) => it.homepage)) return "";
    if (!(c.equivalences || []).every((eq) => eq && eq.to && eq.to.homepage)) return "";
    return c.imported ? "weak" : "strong";
  }
  function trustText(level) {
    return level === "strong" ? t("share.trust") : t("share.trustWeak");
  }

  async function renderShare() {
    const host = $("#shareBody");
    if (!host) return;
    if (!S.catalog) {
      if (!S.catalogId && S.catalogs.length) S.catalogId = S.catalogs[0].id;
      if (S.catalogId) await loadCatalog(S.catalogId);
      if (!S.catalog) { host.innerHTML = `<div class="empty"><p>${t("empty.loading")}</p></div>`; return; }
    }
    const c = S.catalog;
    const items = (c.items || []).slice(0, 14);
    host.innerHTML = `
      <div class="poster" id="poster">
        <div class="poster-head">
          <div class="poster-title">${esc(c.title)}</div>
          <div class="poster-sub num">${esc(t("share.count", { n: (c.items || []).length }))}</div>
        </div>
        <div class="poster-sub" style="margin-top:var(--s-1)">${esc(c.audience || "")}</div>
        <div class="poster-grid">
          ${items.map((it) => `<div class="poster-item"><span class="poster-name">${esc(it.name)}</span>${licenseChip(it)}</div>`).join("")}
        </div>
        ${(c.items || []).length > items.length ? `<div class="poster-sub" style="margin-top:var(--s-2)">${esc(t("share.more", { n: (c.items || []).length - items.length }))}</div>` : ""}
        <div class="poster-foot">
          <div><div class="poster-brand">SwiftInstall</div><div class="poster-tag">${t("share.tagline")}</div></div>
          ${trustLevel(c) ? `<div class="poster-tag poster-trust">${trustText(trustLevel(c))}</div>` : ""}
        </div>
      </div>
      <div class="listbar" style="justify-content:center">
        <select class="select" id="shareCat">${S.catalogs.map((x) => `<option value="${esc(x.id)}" ${x.id === c.id ? "selected" : ""}>${esc(x.title)}</option>`).join("")}</select>
        <button class="btn btn-primary" id="sharePng">${t("share.download")}</button>
        <button class="btn" id="shareCopy">${t("share.copy")}</button>
      </div>`;
    $("#shareCat").onchange = (e) => loadCatalog(e.target.value);
    $("#sharePng").onclick = () => downloadPoster(c);
    $("#shareCopy").onclick = () => {
      const names = (c.items || []).slice(0, 10).map((i) => i.name).join(t("common.listSep"));
      const txt = t("share.text", { title: c.title, n: (c.items || []).length, names });
      navigator.clipboard.writeText(txt).then(() => toast(t("toast.textCopied")));
    };
  }

  function downloadPoster(c) {
    const W = 1080, pad = 72, rows = Math.ceil(Math.min(14, (c.items || []).length) / 2);
    const H = 560 + rows * 46;
    const cv = document.createElement("canvas");
    cv.width = W; cv.height = H;
    const g = cv.getContext("2d");
    // 海报是品牌物料：固定浅色，不跟随应用主题；读数取 .poster 上的作用域令牌。
    const posterEl = $("#poster");
    const css = getComputedStyle(posterEl || document.documentElement);
    const v = (n, fb) => (css.getPropertyValue(n) || "").trim() || fb;

    g.fillStyle = v("--surface", "#fff"); g.fillRect(0, 0, W, H);
    g.fillStyle = v("--ink", "#1a1917");
    g.font = '600 44px -apple-system,"PingFang SC",sans-serif';
    g.fillText(c.title || "", pad, pad + 32);
    g.fillStyle = v("--muted", "#6e6a62");
    g.font = '400 22px -apple-system,"PingFang SC",sans-serif';
    g.fillText(t("share.posterMeta", { n: (c.items || []).length, audience: c.audience || "" }), pad, pad + 72);

    const colW = (W - pad * 2 - 48) / 2;
    (c.items || []).slice(0, 14).forEach((it, i) => {
      const col = i % 2, row = Math.floor(i / 2);
      const x = pad + col * (colW + 48), y = 220 + row * 46;
      g.fillStyle = v("--ink", "#1a1917");
      g.font = '500 24px -apple-system,"PingFang SC",sans-serif';
      g.fillText(it.name, x, y);
      g.strokeStyle = v("--line", "#e2ddd3");
      g.beginPath(); g.moveTo(x, y + 16); g.lineTo(x + colW, y + 16); g.stroke();
    });

    g.fillStyle = v("--ink", "#1a1917");
    g.font = '600 26px -apple-system,"PingFang SC",sans-serif';
    g.fillText("SwiftInstall", pad, H - pad - 28);
    g.fillStyle = v("--muted", "#6e6a62");
    g.font = '400 20px -apple-system,"PingFang SC",sans-serif';
    g.fillText(t("share.tagline"), pad, H - pad);

    // 用户真正分享出去的是这张图：信任行必须画进 canvas，而不只是 DOM 预览。
    const level = trustLevel(c);
    if (level) {
      let label = trustText(level);
      const tagW = g.measureText(t("share.tagline")).width;
      const avail = W - pad * 2 - tagW - 32;
      let size = 20;
      g.font = `400 ${size}px -apple-system,"PingFang SC",sans-serif`;
      while (size > 14 && g.measureText(label).width > avail) {
        size -= 2;
        g.font = `400 ${size}px -apple-system,"PingFang SC",sans-serif`;
      }
      if (g.measureText(label).width > avail) {
        while (label.length > 4 && g.measureText(label + "…").width > avail) label = label.slice(0, -1);
        label += "…";
      }
      g.textAlign = "right";
      g.fillText(label, W - pad, H - pad);
      g.textAlign = "left";
    }

    cv.toBlob((b) => {
      const a = document.createElement("a");
      a.href = URL.createObjectURL(b);
      a.download = `swiftinstall-${c.id}.png`;
      a.click();
      URL.revokeObjectURL(a.href);
      toast(t("toast.imageSaved"));
    }, "image/png");
  }

  /* ---------------- 命令面板（唯一实现） ---------------- */
  // 只存键，渲染/检索时再取当前语言，切换语言后无需重建。
  const CMDS = [
    { t: "cmdk.library", d: "cmdk.library.d", k: "1", run: () => go("library") },
    { t: "cmdk.discover", d: "cmdk.discover.d", k: "2", run: () => go("discover") },
    { t: "cmdk.scan", d: "cmdk.scan.d", k: "3", run: () => go("scan") },
    { t: "cmdk.decide", d: "cmdk.decide.d", k: "4", run: () => go("decide") },
    { t: "cmdk.health", d: "cmdk.health.d", k: "5", run: () => go("health") },
    { t: "cmdk.share", d: "cmdk.share.d", k: "6", run: () => go("share") },
    { t: "action.refresh", d: "cmdk.refresh.d", run: () => loadStatus() },
    { t: "action.outdated", d: "cmdk.outdated.d", run: () => checkOutdated() },
    { t: "cmdk.appUpdate", d: "cmdk.appUpdate.d", run: () => openUpdate() },
    { t: "nav.settings", d: "cmdk.settings.d", run: () => openSettings() },
  ];
  const cmdTitle = (c) => t(c.t);
  const cmdDesc = (c) => t(c.d);
  let cmdkEl = null, cmdSel = 0, cmdShown = CMDS, recents = [];

  function fuzzy(hay, q) {
    const h = (hay || "").toLowerCase();
    const i = h.indexOf(q);
    if (i >= 0) return 1000 - i;
    let hi = 0, s = 0;
    for (const ch of q) {
      const p = h.indexOf(ch, hi);
      if (p < 0) return -1;
      s += p === hi ? 2 : 1;
      hi = p + 1;
    }
    return s;
  }

  function openCmdk() {
    if (cmdkEl) return;
    cmdkEl = document.createElement("div");
    cmdkEl.className = "cmdk-scrim";
    cmdkEl.innerHTML = `<div class="cmdk" role="dialog" aria-modal="true" aria-label="${t("cmdk.aria")}">
      <input id="cmdInput" placeholder="${t("cmdk.placeholder")}" autocomplete="off" spellcheck="false">
      <div class="cmdk-list" id="cmdList"></div>
      <div class="cmdk-foot">${t("cmdk.foot")}</div></div>`;
    document.body.appendChild(cmdkEl);
    const input = $("#cmdInput", cmdkEl);
    cmdkEl.addEventListener("click", (e) => { if (e.target === cmdkEl) closeCmdk(); });
    input.addEventListener("input", () => filterCmd(input.value));
    input.addEventListener("keydown", (e) => {
      if (e.key === "ArrowDown") { e.preventDefault(); cmdSel = Math.min(cmdShown.length - 1, cmdSel + 1); paintCmd(); }
      else if (e.key === "ArrowUp") { e.preventDefault(); cmdSel = Math.max(0, cmdSel - 1); paintCmd(); }
      else if (e.key === "Enter") { e.preventDefault(); execCmd(); }
      else if (e.key === "Escape") { e.preventDefault(); closeCmdk(); }
    });
    filterCmd("");
    input.focus();
  }
  function closeCmdk() { if (cmdkEl) { cmdkEl.remove(); cmdkEl = null; } }
  function orderedCmds() {
    const r = [];
    recents.forEach((c) => { if (CMDS.includes(c) && !r.includes(c)) r.push(c); });
    CMDS.forEach((c) => { if (!r.includes(c)) r.push(c); });
    return r;
  }
  function filterCmd(q) {
    q = (q || "").trim().toLowerCase();
    if (!q) cmdShown = orderedCmds();
    else {
      const scored = [];
      CMDS.forEach((c) => {
        const st = fuzzy(cmdTitle(c), q), sd = fuzzy(cmdDesc(c), q);
        const sc = st >= 0 ? st : sd >= 0 ? sd - 300 : -1;
        if (sc >= 0) scored.push({ c, sc });
      });
      scored.sort((a, b) => b.sc - a.sc);
      cmdShown = scored.map((x) => x.c);
    }
    cmdSel = 0;
    paintCmd();
  }
  function paintCmd() {
    const list = $("#cmdList", cmdkEl);
    if (!cmdShown.length) { list.innerHTML = `<div class="cmdk-grp">${t("cmdk.noMatch")}</div>`; return; }
    list.innerHTML = cmdShown.map((c, i) =>
      `<button class="cmdk-item ${i === cmdSel ? "on" : ""}" data-i="${i}">
        <span class="cmdk-main"><span>${esc(cmdTitle(c))}</span><span class="cmdk-desc">${esc(cmdDesc(c))}</span></span>
        <span class="k">${esc(c.k || "")}</span></button>`).join("");
    $$(".cmdk-item", list).forEach((b) => (b.onclick = () => { cmdSel = Number(b.dataset.i); execCmd(); }));
  }
  function execCmd() {
    const c = cmdShown[cmdSel];
    if (!c) return;
    recents = [c].concat(recents.filter((x) => x !== c)).slice(0, 4);
    closeCmdk();
    c.run();
  }

  /* ---------------- 设置抽屉 ---------------- */
  async function openSettings() {
    closeDrawer();
    let cfg = { base_url: "", api_key: "", model: "", configured: false };
    try { cfg = await api("/api/llm"); } catch (_) {}
    drawerEl = document.createElement("div");
    drawerEl.innerHTML = `<div class="drawer-scrim" data-close></div>
      <aside class="drawer" role="dialog" aria-modal="true" aria-label="${t("nav.settings")}">
        <div class="drawer-head"><div style="flex:1"><div class="drawer-title">${t("nav.settings")}</div>
          <div class="view-sub">${t("settings.sub")}</div></div>
          <button class="btn btn-ghost btn-icon" data-close aria-label="${t("common.close")}">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg></button></div>
        <div class="drawer-body">
          <form class="form" id="llmForm">
            <label>${t("settings.baseUrl")}<input class="input" id="llmBase" placeholder="https://api.openai.com/v1" value="${esc(cfg.base_url || "")}"></label>
            <label>${t("settings.apiKey")}<input class="input" id="llmKey" type="password" placeholder="${cfg.configured ? t("settings.keyConfigured") : "sk-…"}" value=""></label>
            <label>${t("settings.model")}<input class="input" id="llmModel" placeholder="gpt-4o-mini" value="${esc(cfg.model || "")}"></label>
          </form>
          <p class="view-sub">${t("settings.note")}</p>
        </div>
        <div class="drawer-foot"><button class="btn" data-close>${t("common.cancel")}</button><span class="toolbar-spacer"></span>
          <button class="btn btn-primary" id="llmSave">${t("common.save")}</button></div></aside>`;
    mountDrawer();
    $$("[data-close]", drawerEl).forEach((b) => (b.onclick = closeDrawer));
    $("#llmSave", drawerEl).onclick = async () => {
      const body = {
        base_url: $("#llmBase", drawerEl).value.trim(),
        api_key: $("#llmKey", drawerEl).value.trim(),
        model: $("#llmModel", drawerEl).value.trim(),
      };
      try {
        const r = await api("/api/llm", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
        closeDrawer();
        toast(r.configured ? t("toast.saved") : t("toast.savedPartial"));
      } catch (e) { toast(t("toast.saveFailed", { msg: e.message })); }
    };
  }

  // 应用更新：本地只做"检查 + 指路"，不擅自下载替换。
  async function openUpdate() {
    closeDrawer();
    drawerEl = document.createElement("div");
    drawerEl.innerHTML = `<div class="drawer-scrim" data-close></div>
      <aside class="drawer" role="dialog" aria-modal="true" aria-label="${t("update.title")}">
        <div class="drawer-head">
          <div style="flex:1"><div class="drawer-title">${t("update.title")}</div>
            <div class="view-sub">${t("update.current", { v: esc(VERSION || "dev") })}</div></div>
          <button class="btn btn-ghost btn-icon" data-close aria-label="${t("common.close")}">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
          </button>
        </div>
        <div class="drawer-body" id="updateBody">
          <div class="view-sub">${t("update.checking")}</div>
        </div>
        <div class="drawer-foot">
          <button class="btn" data-close>${t("common.close")}</button>
          <span class="toolbar-spacer"></span>
          <button class="btn btn-primary" id="updateCheck">${t("update.check")}</button>
        </div></aside>`;
    mountDrawer();
    $$("[data-close]", drawerEl).forEach((b) => (b.onclick = closeDrawer));

    const body = $("#updateBody", drawerEl);
    const runCheck = async () => {
      body.innerHTML = `<div class="view-sub">${t("update.checking")}</div>`;
      try {
        const u = await api("/api/update");
        if (u.has_update) {
          body.innerHTML = `
            <div class="plan-item"><span class="plan-ic on">↑</span>
              <div>${t("update.hasNew", { v: esc(String(u.latest || "").replace(/^v/, "")) })}
                <div class="plan-desc">${esc(t("update.published", { date: String(u.published || "").slice(0, 10) }))}</div></div></div>
            ${u.notes ? `<p class="view-sub" style="white-space:pre-wrap">${esc(u.notes)}</p>` : ""}`;
          const cta = $("#updateCheck", drawerEl);
          if (cta && u.url) {
            cta.textContent = t("update.openRelease");
            cta.onclick = () => window.open(u.url, "_blank", "noopener");
          }
        } else {
          body.innerHTML = `<div class="plan-item"><span class="plan-ic on">✓</span>
            <div>${t("update.uptodate")}<div class="plan-desc">${t("update.latest", { v: esc(String(u.latest || VERSION || "?").replace(/^v/, "")) })}</div></div></div>`;
        }
      } catch (e) {
        body.innerHTML = `<div class="empty"><strong>${t("update.failed")}</strong><p>${esc(e.message)}</p></div>`;
      }
    };
    $("#updateCheck", drawerEl).onclick = runCheck;
    runCheck();
  }

  // 计划 / 账号抽屉：本地免费，云端增强（尚未开放，界面先搭好）
  function openPlan() {
    closeDrawer();
    const cloud = HOST === "cloud";
    drawerEl = document.createElement("div");
    drawerEl.innerHTML = `<div class="drawer-scrim" data-close></div>
      <aside class="drawer" role="dialog" aria-modal="true" aria-label="${t("plan.aria")}">
        <div class="drawer-head">
          <div style="flex:1">
            <div class="drawer-title">${cloud ? t("nav.login") : t("plan.title")}</div>
            <div class="view-sub">${cloud ? t("plan.cloud.body") : t("plan.sub")}</div>
          </div>
          <button class="btn btn-ghost btn-icon" data-close aria-label="${t("common.close")}">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
          </button>
        </div>
        <div class="drawer-body">
          <div class="plan-item"><span class="plan-ic on">✓</span>
            <div>${t("plan.local.title")}
              <div class="plan-desc">${t("plan.local.body")}</div>
            </div>
          </div>
          <div class="plan-item"><span class="plan-ic off">–</span>
            <div>${t("plan.cloud.title")}<span class="chip" style="margin-left:var(--s-2)">${t("plan.cloud.tag")}</span>
              <div class="plan-desc">${t("plan.cloud.body")}</div>
            </div>
          </div>
          <div class="plan-item"><span class="plan-ic on">↑</span>
            <div>${t("plan.update.title")}
              <div class="plan-desc">${t("plan.update.body")}</div>
            </div>
          </div>
          <div class="plan-item"><span class="plan-ic off">–</span>
            <div>${t("plan.team.title")}
              <div class="plan-desc">${t("plan.team.body")}</div>
            </div>
          </div>
        </div>
        <div class="drawer-foot">
          <button class="btn" data-close>${t("common.close")}</button>
          <span class="toolbar-spacer"></span>
          <button class="btn btn-primary" id="planCta" ${cloud ? "" : "disabled"}>${cloud ? t("nav.login") : t("plan.cta.wait")}</button>
        </div></aside>`;
    mountDrawer();
    $$("[data-close]", drawerEl).forEach((b) => (b.onclick = closeDrawer));
    const cta = $("#planCta", drawerEl);
    cta.onclick = () => toast(t("toast.cloudNotReady"));
  }

  async function checkOutdated() {
    try {
      const r = await api("/api/outdated");
      const list = (r.outdated || []).map((x) => (typeof x === "string" ? x : x.name)).filter(Boolean);
      toast(list.length
        ? t("toast.outdated", { n: list.length, list: list.slice(0, 4).join(t("common.listSep")) })
        : t("toast.allFresh"));
    } catch (e) { toast(t("toast.outdatedFailed", { msg: e.message })); }
  }

  /* ---------------- 键盘 ---------------- */
  document.addEventListener("keydown", (e) => {
    const tag = (e.target && e.target.tagName || "").toLowerCase();
    const typing = tag === "input" || tag === "textarea" || tag === "select";
    const cmdOpen = !!cmdkEl;

    if (e.key === "Escape") {
      if (cmdOpen) { closeCmdk(); return; }
      const col = $("#detailCol");
      if (col && !col.hidden) { closeDetail(); return; }
      if (drawerEl) { closeDrawer(); return; }
    }
    if ((e.metaKey || e.ctrlKey) && (e.key === "k" || e.key === "K")) {
      e.preventDefault();
      cmdOpen ? closeCmdk() : openCmdk();
      return;
    }
    // 抽屉是模态：1–6 / ←→ / j k 等页面级快捷键不能操作遮罩后的页面。
    if (drawerEl) return;
    if (typing || cmdOpen) return;

    if (e.key === "?") { e.preventDefault(); toast(t("toast.shortcuts")); return; }

    if (/^[1-6]$/.test(e.key)) { e.preventDefault(); go(ORDER[Number(e.key) - 1]); return; }

    if (S.view === "library") {
      if (e.key === "j" || e.key === "k" || e.key === " " || e.key === "Enter") {
        const rows = $$("#libList .row");
        let idx = rows.findIndex((r) => r.classList.contains("kb"));
        if (e.key === "j") { e.preventDefault(); idx = Math.min(rows.length - 1, idx + 1); }
        else if (e.key === "k") { e.preventDefault(); idx = Math.max(0, idx - 1); }
        else if (e.key === " " && idx >= 0) {
          e.preventDefault();
          const cb = $('input[type="checkbox"]', rows[idx]);
          cb.checked = !cb.checked; cb.dispatchEvent(new Event("change"));
          return;
        } else if (e.key === "Enter" && idx >= 0) { e.preventDefault(); openDetail(rows[idx].dataset.id, true); return; }
        else return;
        rows.forEach((r, i) => r.classList.toggle("kb", i === idx));
        if (rows[idx]) rows[idx].scrollIntoView({ block: "nearest" });
        return;
      }
    }

    // 翻页：←/→（决策视图里由卡片自己用）
    if (S.view !== "decide" && (e.key === "ArrowLeft" || e.key === "ArrowRight")) {
      e.preventDefault();
      const i = ORDER.indexOf(S.view) + (e.key === "ArrowRight" ? 1 : -1);
      if (i >= 0 && i < ORDER.length) go(ORDER[i], e.key === "ArrowRight" ? 1 : -1);
    }
  });

  /* ---------------- 绑定 ---------------- */
  $$(".rail-item[data-view]").forEach((b) => (b.onclick = () => go(b.dataset.view)));
  $("#prevView").onclick = () => { const i = ORDER.indexOf(S.view) - 1; if (i >= 0) go(ORDER[i], -1); };
  $("#nextView").onclick = () => { const i = ORDER.indexOf(S.view) + 1; if (i < ORDER.length) go(ORDER[i], 1); };
  $("#cmdkBtn").onclick = openCmdk;
  $("#settingsBtn").onclick = openSettings;
  const planBtn = $("#planBtn");
  if (planBtn) planBtn.onclick = openPlan;
  // 主题三态：system → light → dark。system 时跟随系统变化实时切换。
  const THEME_MODES = ["system", "light", "dark"];
  const themeDark = window.matchMedia("(prefers-color-scheme: dark)");
  function currentThemeMode() {
    const m = document.documentElement.getAttribute("data-theme-mode") || "system";
    return THEME_MODES.includes(m) ? m : "system";
  }
  function applyTheme(mode, persist) {
    const dark = mode === "dark" || (mode === "system" && themeDark.matches);
    document.documentElement.setAttribute("data-theme", dark ? "dark" : "light");
    document.documentElement.setAttribute("data-theme-mode", mode);
    // ?theme= 是排障/截图参数：只影响本次渲染，不能改写用户偏好。
    if (persist !== false) { try { localStorage.setItem("sis.theme", mode); } catch (_) {} }
    const btn = $("#themeBtn");
    if (btn) {
      const label = t("theme." + mode);
      btn.title = label;
      btn.setAttribute("aria-label", label);
      const icons = {
        light: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M19.1 4.9l-1.4 1.4M6.3 17.7l-1.4 1.4"/>',
        dark: '<path d="M20 14.5A8 8 0 1 1 9.5 4a8 8 0 0 0 10.5 10.5z"/>',
        system: '<circle cx="12" cy="12" r="8"/><path d="M12 4a8 8 0 0 1 0 16z" fill="currentColor" stroke="none"/>',
      };
      const svg = btn.querySelector("svg");
      if (svg) svg.innerHTML = icons[mode] || icons.system;
    }
  }
  function cycleTheme() {
    const next = THEME_MODES[(THEME_MODES.indexOf(currentThemeMode()) + 1) % THEME_MODES.length];
    applyTheme(next);
    toast(t("toast.theme", { mode: t("theme." + next) }));
  }
  themeDark.addEventListener("change", () => {
    if (currentThemeMode() === "system") applyTheme("system");
  });
  const queryTheme = new URLSearchParams(location.search).get("theme");
  applyTheme(currentThemeMode(), !queryTheme);
  $("#themeBtn").onclick = cycleTheme;

  const libSearch = $("#libSearch");
  if (libSearch) {
    let t = null;
    libSearch.addEventListener("input", (e) => {
      S.query = e.target.value;
      clearTimeout(t);
      t = setTimeout(renderLibrary, 120);
    });
  }
  $$("#libFilter button").forEach((b) => (b.onclick = () => {
    S.filter = b.dataset.f;
    $$("#libFilter button").forEach((x) => x.setAttribute("aria-pressed", String(x === b)));
    renderLibrary();
  }));

  const refreshBtn = $("#refreshBtn");
  if (refreshBtn) refreshBtn.onclick = () => loadStatus();
  const outdatedBtn = $("#outdatedBtn");
  if (outdatedBtn) outdatedBtn.onclick = checkOutdated;
  const clearSel = $("#clearSel");
  if (clearSel) clearSel.onclick = () => { S.selected.clear(); renderLibrary(); };
  const installBtn = $("#installBtn");
  if (installBtn) installBtn.onclick = () => run("install", Array.from(S.selected));
  const uninstallBtn = $("#uninstallBtn");
  if (uninstallBtn) uninstallBtn.onclick = () => {
    const ids = Array.from(S.selected).filter((id) => S.installed[id]);
    if (!ids.length) { toast(t("toast.noInstalledSelected")); return; }
    if (!confirm(t("confirm.uninstall", { n: ids.length }))) return;
    run("uninstall", ids);
  };

  window.addEventListener("resize", moveIndicator);
  window.addEventListener("hashchange", () => {
    const v = ((location.hash || "").replace(/^#\/?/, "").split("/")[0]) || "";
    if (ORDER.includes(v) && v !== S.view) go(v);
  });

  /* ---------------- 启动 ---------------- */
  // 宿主：同一份 UI 跑在 桌面窗口 / 本地网页 / 云端网页。
  // 服务端注入 __SIS_HOST__；Wails 里若没有则按 window.runtime 兜底。
  const HOST = window.__SIS_HOST__ ||
    (typeof window.runtime !== "undefined" || location.protocol.indexOf("wails") === 0 ? "native" : "web");
  const VERSION = window.__SIS_VERSION__ || "";
  document.documentElement.dataset.host = HOST;

  const HOST_LABEL = { native: t("host.native"), web: t("host.web"), cloud: t("host.cloud") };
  const hostEl = $("#stHost"), verEl = $("#stVersion"), planEl = $("#planLabel");
  if (hostEl) hostEl.textContent = HOST_LABEL[HOST] || t("host.web");
  if (verEl) verEl.textContent = VERSION ? "v" + VERSION : "";
  if (planEl) planEl.textContent = HOST === "cloud" ? t("nav.login") : t("plan.title");

  if (window.sisI18n) window.sisI18n.apply(document);
  document.addEventListener("sis:lang", () => {
    applyTheme(currentThemeMode());
    go(S.view);
  });

  const hashBody = (location.hash || "").replace(/^#\/?/, "");
  const hashParts = hashBody.split("/");
  const hashView = hashParts[0] || "";
  const hashDetail = hashParts[1] ? decodeURIComponent(hashParts[1]) : "";
  const initial = ORDER.includes(hashView) ? hashView : viewFromPath();
  go(initial);
  Promise.all([loadState(), loadStatus()]).then(() => { if (hashDetail) openDetail(hashDetail); });
  loadStatus();
  loadCatalogs();
  requestAnimationFrame(moveIndicator);

  function viewFromPath() {
    const p = location.pathname.replace(/\/+$/, "");
    const map = { "/audit": "scan", "/toollists": "discover", "/swap": "decide", "/health": "health", "/share": "share" };
    return map[p] || "library";
  }

  // 暴露给调试 / 兼容
  window.__si = { go, S, toast, openDetail, openCmdk, render };
  window.__cmdkOpen = openCmdk;
  if (new URLSearchParams(location.search).get("demo") === "plan") setTimeout(openPlan, 900);


})();
