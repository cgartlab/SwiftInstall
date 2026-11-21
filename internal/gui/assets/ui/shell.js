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

  const LIC = { oss: "开源", free: "免费", freemium: "免费版", paid: "付费" };

  // 许可徽标：唯一出口。"够不够用"是产品判断，不能只在一个界面显示。
  function licenseChip(it) {
    if (it.license === "freemium") {
      if (it.free_tier_enough === true) return '<span class="chip">免费版够用</span>';
      if (it.free_tier_enough === false) return '<span class="chip chip-warn">免费版受限</span>';
      return '<span class="chip chip-accent">免费版</span>';
    }
    const l = LIC[it.license];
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

  const KIND = { cask: "应用", formula: "命令行", winget: "应用" };

  async function api(path, opts) {
    const r = await fetch(path, opts);
    const ct = r.headers.get("content-type") || "";
    const body = ct.includes("json") ? await r.json() : await r.text();
    if (!r.ok) {
      const err = new Error((body && body.error) || `请求失败（${r.status}）`);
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
    $$(".rail-item[data-view]").forEach((b) => b.setAttribute("aria-selected", String(b.dataset.view === view)));
    $("#viewTitle").textContent = t(META[view].k);
    $("#viewSub").textContent = META[view].s();
    if (location.hash !== "#/" + view) history.replaceState(null, "", "#/" + view);
    moveIndicator();
    render(view);
  }

  function moveIndicator() {
    const active = $('.rail-item[aria-selected="true"]');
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
      $("#stSource").textContent = st.source || "";
      S.stateLoaded = true;
      renderLibrary();
      updateSub();
    } catch (e) {
      $("#libList").innerHTML = `<div class="empty"><strong>读不到清单</strong><p>${esc(e.message)}</p></div>`;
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
      toast("读取安装状态失败：" + e.message);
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
      toast("读取清单失败：" + e.message);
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
      const c = p.category || "未分类";
      if (!groups.has(c)) groups.set(c, []);
      groups.get(c).push(p);
    });

    let html = "";
    groups.forEach((items, cat) => {
      html += `<div class="group-head">${esc(cat)}<span class="count num">${items.length}</span></div><div class="rows stagger">`;
      items.forEach((p) => {
        const on = !!S.installed[p.id];
        html += `<div class="row" data-id="${esc(p.id)}" role="button" tabindex="0" aria-selected="${String(p.id === S.detailId)}">
          <input type="checkbox" ${S.selected.has(p.id) ? "checked" : ""} aria-label="选择 ${esc(p.id)}">
          ${icon(ICONS[p.id], p.id)}
          <span class="row-main">
            <span class="row-name">${esc(p.id)}</span>
            ${p.kind === "cask" || p.kind === "winget" ? `<span class="chip row-kind">${esc(KIND[p.kind])}</span>` : ""}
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
      row.onclick = () => openDetail(id);
      row.onkeydown = (e) => {
        if (e.key === "Enter" || e.key === " ") { e.preventDefault(); openDetail(id); }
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
  function closeDrawer() {
    if (drawerEl) { drawerEl.remove(); drawerEl = null; }
  }

  function closeDetail() {
    const col = $("#detailCol");
    if (!col) return;
    S.detailId = "";
    col.hidden = true;
    col.innerHTML = "";
    const main = $(".main");
    if (main) main.classList.remove("detail-open");
    const sel = $('.row[aria-selected="true"]');
    if (sel) sel.removeAttribute("aria-selected");
    if (location.hash.indexOf("#/library/") === 0) history.replaceState(null, "", "#/library");
  }

  async function openDetail(id) {
    const col = $("#detailCol");
    if (!col) return;
    const p = S.packages.find((x) => x.id === id) || { id };
    const on = !!S.installed[id];

    S.detailId = id;
    col.hidden = false;
    col.setAttribute("aria-label", id + " 详情");
    $(".main").classList.add("detail-open");
    $$("#libList .row").forEach((r) => r.setAttribute("aria-selected", String(r.dataset.id === id)));

    col.innerHTML = `
      <div class="drawer-head">
        ${icon(ICONS[id], id)}
        <div style="flex:1;min-width:0">
          <div class="drawer-title">${esc(id)}</div>
          <div class="view-sub">${esc(p.category || "未分类")}</div>
        </div>
        <button class="btn btn-ghost btn-icon" data-close aria-label="关闭详情">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </button>
      </div>
      <div class="drawer-body">
        <dl class="kv">
          <dt>安装方式</dt><dd>${esc(KIND[p.kind] || "自动")}</dd>
          <dt>状态</dt><dd>${on ? t("status.installed") : t("status.missing")}</dd>
        </dl>
        <div id="detailInfo" class="view-sub">正在读取详情…</div>
      </div>
      <div class="drawer-foot">
        <button class="btn" data-close>关闭</button>
        <span class="toolbar-spacer"></span>
        <button class="btn btn-primary" id="detailAct">${on ? "卸载" : "安装"}</button>
      </div>`;

    $$("[data-close]", col).forEach((b) => (b.onclick = closeDetail));
    const act = $("#detailAct", col);
    act.onclick = () => { closeDetail(); run(S.installed[id] ? "uninstall" : "install", [id]); };
    if (location.hash !== "#/library/" + id) history.replaceState(null, "", "#/library/" + id);

    try {
      const info = await api("/api/info?name=" + encodeURIComponent(id));
      const box = $("#detailInfo");
      if (!box) return;
      const rows = [];
      if (info.desc) rows.push(`<p>${esc(info.desc)}</p>`);
      if (info.version) rows.push(`<dl class="kv"><dt>版本</dt><dd class="mono">${esc(info.version)}</dd></dl>`);
      if (info.homepage) rows.push(`<a href="${esc(info.homepage)}" target="_blank" rel="noopener">项目主页</a>`);
      box.innerHTML = rows.join("") || `<span class="view-sub">这个包没有更多信息。</span>`;
    } catch (e) {
      const box = $("#detailInfo");
      if (box) box.innerHTML = `<span class="view-sub">详情暂时取不到（${esc(e.message)}）。不影响安装。</span>`;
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
      <div class="pd-head"><span id="pdTitle">${action === "install" ? "正在安装" : "正在卸载"}</span>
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
        $("#pdTitle", dock).textContent = "执行失败";
        toast("执行失败：" + d.error);
      } else {
        const failN = d.failed != null ? d.failed : failed;
        $("#pdTitle", dock).textContent = failN > 0
          ? `完成，${failN} 个失败`
          : (action === "install" ? "安装完成" : "卸载完成");
      }
      const close = document.createElement("button");
      close.className = "btn btn-sm";
      close.textContent = "收起";
      close.style.marginTop = "var(--s-2)";
      close.onclick = () => dock.remove();
      dock.appendChild(close);
      S.selected.clear();
      updateSelBar();
      loadStatus();
      toast(action === "install" ? `已处理 ${done} 个软件` : `已卸载 ${done} 个软件`);
      setTimeout(() => { if (dock.parentNode) dock.remove(); }, 6000);
    });
    es.onerror = () => {
      es.close();
      S.running = false;
      updateSelBar();
      $("#pdTitle", dock).textContent = "执行中断";
      toast("执行中断，请检查日志");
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
    card.textContent = `${(c.items || []).length} 款，平替 ${(c.equivalences || []).length} 组` +
      (stale ? `，${stale} 项待复核` : "");
  }

  async function renderDiscover() {
    const grid = $("#catGrid");
    if (!grid) return;
    if (!S.catalogs.length) {
      if (S.catalogsError) {
        grid.innerHTML = `<div class="empty">
          <strong>${t("empty.catalogsFailed.title")}</strong><p>${esc(S.catalogsError)}</p>
          <button class="btn" id="catRetry">重试</button></div>`;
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
      <button class="cat-card" data-cat="${esc(c.id)}" aria-selected="${String(c.id === S.catalogId)}">
        <span class="cat-title">${esc(c.title)}</span>
        <span class="cat-meta num">${c.items} 款，平替 ${c.equivalences} 组${c.stale ? `，${c.stale} 项待复核` : ""}</span>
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
      const k = it.category || "其他";
      if (!byCat.has(k)) byCat.set(k, []);
      byCat.get(k).push(it);
    });
    let items = "";
    byCat.forEach((arr, cat) => {
      items += `<div class="group-head">${esc(cat)}<span class="count num">${arr.length}</span></div><div class="stagger">`;
      arr.forEach((it) => {
        const meta = [];
        if (it.alternative_to) meta.push(`平替 ${esc(it.alternative_to)}`);
        if (it.maintenance === "slow" || it.maintenance === "dormant") {
          meta.push(it.maintenance === "dormant" ? "已停更" : "更新放缓");
        }
        if (it.privacy === "local-only") meta.push("仅本地");
        else if (it.privacy === "cloud-required") meta.push("依赖云端");
        if (it.verified_at) meta.push(`核验 ${esc(String(it.verified_at).slice(0, 7))}`);

        const stale = verifiedDays(it.verified_at) > 365;

        items += `<div class="item">
          ${icon(ICONS[it.name], it.name)}
          <div>
            <div class="item-name">${esc(it.name)}
              ${licenseChip(it)}
              ${stale ? '<span class="chip chip-warn">待复核</span>' : ""}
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
        <a class="btn" href="/api/toollist/export?toollist=${encodeURIComponent(c.id)}" download>导出</a>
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
      const packages = (c.items || []).map((it) => ({
        id: it.install_id || it.brew || it.winget || it.name,
        category: it.category || "",
        kind: it.brew ? "" : "",
      })).filter((p) => p.id);
      const r = await api("/api/preset?action=save", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: c.id, packages }),
      });
      toast(`已设为安装清单（${r.total} 个）`);
      await loadState();
      go("library", 0);
    } catch (e) {
      toast("保存失败：" + e.message);
    }
  }

  async function importCatalog(ev) {
    const file = ev.target.files && ev.target.files[0];
    if (!file) return;
    try {
      const text = await file.text();
      const r = await api("/api/toollist/import", { method: "POST", headers: { "Content-Type": "application/x-yaml" }, body: text });
      toast(`已导入 ${r.title || r.id}（${r.items} 款）`);
      await loadCatalogs();
      await loadCatalog(r.id);
    } catch (e) {
      const ps = (e.body && e.body.problems) || [];
      if (ps.length) {
        const head = ps.slice(0, 3).map((p) => `${p.where}: ${p.msg}`).join("；");
        toast(`导入被拒绝：${head}${ps.length > 3 ? ` 等 ${ps.length} 处` : ""}`);
      } else {
        toast("导入失败：" + e.message);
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
          <h2>先看看这台机器装了什么。</h2>
          <p>扫描已安装的软件，按授权、免费版范围、维护情况这些可核验的维度给出评价，并指出能换成哪个免费平替。全程本地完成。</p>
          <button class="btn btn-lg btn-primary" id="scanStart">开始体检</button>
          <span class="view-sub">约几秒钟，不改动、不卸载任何东西。</span>
        </div>
        <div class="scan-checks">
          <div class="scan-check"><i aria-hidden="true"></i><div>已安装应用<span><br>扫一遍 /Applications 与包管理器</span></div></div>
          <div class="scan-check"><i aria-hidden="true"></i><div>可换的平替<span><br>付费软件有没有更好的免费替代</span></div></div>
          <div class="scan-check"><i aria-hidden="true"></i><div>还缺什么<span><br>清单推荐但还没装的工具</span></div></div>
          <div class="scan-check"><i aria-hidden="true"></i><div>资料新鲜度<span><br>推荐依据是否超过一年未复核</span></div></div>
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
      <div class="hint" id="ringHint">读取已安装的软件…</div>
    </div>`;
  }

  function startScan(catalogId) {
    if (S._scanning) return;
    S._scanning = true;
    S.audit = null;
    renderScan();
    const steps = ["读取已安装的软件", "与清单比对", "评估可核验维度", "生成报告"];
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
      $("#scanBody").innerHTML = `<div class="empty"><strong>体检失败</strong><p>${esc(e.message)}</p>
        <button class="btn" id="scanRetry">重试</button></div>`;
      const b = $("#scanRetry");
      if (b) b.onclick = () => renderScan();
    });
  }

  function renderReport(host) {
    const r = S.audit;
    host.innerHTML = `
      <div class="stats stagger">
        <div class="stat"><div class="stat-v num" data-count="${r.installed_count || 0}">0</div><div class="stat-l">已安装软件</div></div>
        <div class="stat"><div class="stat-v num" data-count="${(r.replaces || []).length}">0</div><div class="stat-l">可换免费平替</div></div>
        <div class="stat"><div class="stat-v num" data-count="${(r.adds || []).length}">0</div><div class="stat-l">建议补充</div></div>
        <div class="stat"><div class="stat-v num" data-count="${(r.keeps || []).length}">0</div><div class="stat-l">已装且够用</div></div>
      </div>
      <div class="listbar">
        <span class="view-sub">${esc(r.catalog_title || "")}</span>
        <span class="toolbar-spacer"></span>
        <button class="btn" id="scanAgain">重新体检</button>
        ${(r.replaces || []).length ? `<button class="btn btn-primary" id="scanDecide">逐条决定要不要换</button>` : ""}
      </div>
      <div id="scanSections"></div>`;
    countUp($$("[data-count]", host));

    const secs = [];
    if ((r.replaces || []).length) {
      secs.push(`<div class="group-head">可以换成免费平替<span class="count num">${r.replaces.length}</span></div>` +
        r.replaces.map((x) => `<div class="item">
          ${icon(ICONS[x.from], x.from)}
          <div>
            <div class="item-name">${esc(x.from)} → <span style="color:var(--accent)">${esc(x.name)}</span>
              ${licenseChip(x)}${x.stale === "stale" ? ' <span class="chip chip-warn">待复核</span>' : ""}</div>
            <div class="item-why">${esc(x.why || "")}</div>
          </div>
          <span class="row-meta">${esc(x.from_role || "")}</span>
        </div>`).join(""));
    }
    if ((r.adds || []).length) {
      secs.push(`<div class="group-head">建议补充<span class="count num">${r.adds.length}</span></div>` +
        r.adds.map((x) => `<div class="item">
          ${icon(ICONS[x.name], x.name)}
          <div><div class="item-name">${esc(x.name)} <span class="chip chip-accent">${esc(LIC[x.license] || "")}</span></div>
          <div class="item-why">${esc(x.why || "")}</div></div>
          <span class="row-meta">${esc(x.role || "")}</span>
        </div>`).join(""));
    }
    if ((r.keeps || []).length) {
      secs.push(`<div class="group-head">已装且够用<span class="count num">${r.keeps.length}</span></div>
        <div class="item"><div class="item-why">${r.keeps.map((k) => esc(k)).join("、")}</div></div>`);
    }
    if (!secs.length) secs.push(`<div class="empty"><p>这份清单里的东西，你这台机器都已经就绪。</p></div>`);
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
      license: eq.to.license,
      why: eq.why,
      playbook: eq.playbook || null,
    }));
    S.deckIndex = 0;
    S.decidedSwap = [];
    S.decidedKeep = [];
  }
  function buildDeckFromReport(r) {
    S.deck = (r.replaces || []).map((x) => ({
      from: x.from, fromRole: x.from_role || "", name: x.name, license: x.license,
      why: x.why, playbook: x.playbook || null,
    }));
    S.deckIndex = 0; S.decidedSwap = []; S.decidedKeep = [];
  }

  async function renderDecide() {
    const host = $("#decideBody");
    if (!host) return;
    if (!S.catalogId && S.catalogs.length) S.catalogId = S.catalogs[0].id;
    if (!S.catalog && S.catalogId) {
      host.innerHTML = `<div class="empty"><p>正在读取平替…</p></div>`;
      await loadCatalog(S.catalogId);
      if (!host.isConnected) return;
    }
    if (!S.deck.length && S.catalog) buildDeck(S.catalog);
    const rest = S.deck.length - S.deckIndex;
    if (!S.deck.length) {
      host.innerHTML = `<div class="empty"><strong>还没有可决策的平替</strong>
        <p>先去「发现」挑一份清单，或做一次「体检」。</p>
        <button class="btn btn-primary" id="decideGo">去发现</button></div>`;
      const b = $("#decideGo"); if (b) b.onclick = () => go("discover", 1);
      return;
    }
    if (!rest) {
      host.innerHTML = `<div class="empty"><strong>这一轮决定完了</strong>
        <p>换了 ${S.decidedSwap.length} 个，保留 ${S.decidedKeep.length} 个。</p>
        ${S.decidedSwap.length ? '<button class="btn btn-primary" id="decideSave">把要换的存成安装清单</button>' : ""}
        <button class="btn" id="decideReset">再来一轮</button></div>`;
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
            <div class="deck-who">你现在在用${it.fromRole ? "（" + esc(it.fromRole) + "）" : ""}</div>
            <div class="deck-names">
              <span class="deck-from">${esc(it.from)}</span>
              <span style="color:var(--faint)">→</span>
              <span class="deck-to">${esc(it.name)}</span>
            </div>
            <div class="deck-why">${esc(it.why || "")}</div>
            <div class="deck-foot">
              <span class="view-sub">拖动或按 ←/→ 决定，点卡片看迁移说明</span>
            </div>
          </div>
          <div class="deck-face deck-back">
            <div class="deck-who">迁移要说清楚的</div>
            <div class="deck-why">${it.playbook && it.playbook.data_fidelity ? esc(it.playbook.data_fidelity) : "这项还没有整理出数据迁移说明。"}</div>
            ${it.playbook && it.playbook.steps ? `<ol class="kv" style="grid-template-columns:1fr;margin-top:var(--s-3)">${it.playbook.steps.slice(0, 3).map((s) => `<li>${esc(s.title)}</li>`).join("")}</ol>` : ""}
            <div class="deck-foot"><span class="view-sub">按 Enter 或点「详情」翻回</span></div>
          </div>
        </div>
      </div>`);
    }

    host.innerHTML = `
      <div style="text-align:center;margin-top:var(--s-3)">
        <h2 class="view-title">这些平替，值得换吗？</h2>
        <p class="view-sub" style="margin-top:var(--s-1)">左边保留，右边换掉。也可以用键盘。</p>
      </div>
      <div class="deck-stage" id="deckStage">${cards.join("")}</div>
      <div class="deck-controls">
        <button class="btn" id="dKeep">← 保留</button>
        <button class="btn btn-primary" id="dSwap">换掉 →</button>
        <button class="btn" id="dDetail">详情</button>
        <button class="btn btn-ghost" id="dUndo">撤销</button>
      </div>
      <div class="tally"><span>已换 <b class="num">${S.decidedSwap.length}</b></span><span>已留 <b class="num">${S.decidedKeep.length}</b></span><span>剩余 <b class="num">${rest}</b></span></div>`;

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
    const packages = S.decidedSwap.map((it) => ({ id: it.name, kind: "", category: "平替" }));
    try {
      const r = await api("/api/preset?action=save", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: "换用的平替", packages }),
      });
      toast(`已存为安装清单（${r.total} 个）`);
      await loadState();
      go("library", 1);
    } catch (e) { toast("保存失败：" + e.message); }
  }

  /* ---------------- 自检视图 ---------------- */
  async function renderHealth() {
    const host = $("#healthBody");
    if (!host) return;
    if (!S.health) host.innerHTML = `<div class="empty"><p>正在检查…</p></div>`;
    try {
      const h = await api("/api/health");
      S.health = h;
      const pm = h.package_manager || {};
      const ins = h.installed || {};
      const tt = h.toollists_total || {};
      const llm = h.llm || {};
      const rows = [
        chk(true, "系统", `${h.goos}/${h.goarch}`, ""),
        chk(pm.ok === true, "包管理器" + (pm.name ? "：" + pm.name : ""), pm.ok ? "可用" : (pm.error || "不可用"), ""),
        chk(ins.ok === true, "已装扫描", ins.ok ? `识别到 ${ins.count} 个` : (ins.error || "失败"), ""),
        chk((tt.stale || 0) === 0, "软件清单", `${tt.lists} 份，${tt.items} 项`, (tt.stale ? `${tt.stale} 项待复核` : "全部新鲜")),
        chk(true, "AI 补全", llm.configured ? (llm.model || "已配置") : "未配置（可选）", llm.configured ? "" : "在设置里填写"),
      ];
      host.innerHTML = `
        <div class="checks stagger">${rows.join("")}</div>
        <div class="listbar"><span class="view-sub">只读检查，不改动任何东西。</span>
          <span class="toolbar-spacer"></span>
          <button class="btn" id="healthAgain">重新检查</button>
          <button class="btn" id="healthCopy">复制诊断信息</button></div>`;
      $$(".checks > *", host).forEach((n, i) => (n.style.animationDelay = i * 24 + "ms"));
      $("#healthAgain").onclick = () => { S.health = null; renderHealth(); };
      $("#healthCopy").onclick = () => {
        navigator.clipboard.writeText(JSON.stringify(h, null, 2)).then(() => toast("诊断信息已复制"));
      };
    } catch (e) {
      host.innerHTML = `<div class="empty"><strong>自检失败</strong><p>${esc(e.message)}</p></div>`;
    }
  }
  function chk(ok, label, detail, value) {
    return `<div class="check">
      <span class="check-ic ${ok ? "check-ok" : "check-no"}">${ok ? "✓" : "!"}</span>
      <span><span class="check-l">${esc(label)}</span><br><span class="check-d">${esc(detail)}</span></span>
      <span class="check-v">${esc(value)}</span></div>`;
  }

  /* ---------------- 分享视图 ---------------- */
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
          <div class="poster-sub num">${(c.items || []).length} 款</div>
        </div>
        <div class="poster-sub" style="margin-top:var(--s-1)">${esc(c.audience || "")}</div>
        <div class="poster-grid">
          ${items.map((it) => `<div class="poster-item"><span class="poster-name">${esc(it.name)}</span>${licenseChip(it)}</div>`).join("")}
        </div>
        ${(c.items || []).length > items.length ? `<div class="poster-sub" style="margin-top:var(--s-2)">还有 ${(c.items || []).length - items.length} 款…</div>` : ""}
        <div class="poster-foot">
          <div><div class="poster-brand">SwiftInstall</div><div class="poster-tag">只收免费或开源，免费版就够用</div></div>
        </div>
      </div>
      <div class="listbar" style="justify-content:center">
        <select class="select" id="shareCat">${S.catalogs.map((x) => `<option value="${esc(x.id)}" ${x.id === c.id ? "selected" : ""}>${esc(x.title)}</option>`).join("")}</select>
        <button class="btn btn-primary" id="sharePng">下载图片</button>
        <button class="btn" id="shareCopy">复制文案</button>
      </div>`;
    $("#shareCat").onchange = (e) => loadCatalog(e.target.value);
    $("#sharePng").onclick = () => downloadPoster(c);
    $("#shareCopy").onclick = () => {
      const names = (c.items || []).slice(0, 10).map((i) => i.name).join("、");
      const txt = `【${c.title}】${(c.items || []).length} 款只收免费或开源、免费版够用的工具，比如：${names} 等。完整清单见 SwiftInstall。`;
      navigator.clipboard.writeText(txt).then(() => toast("文案已复制"));
    };
  }

  function downloadPoster(c) {
    const W = 1080, pad = 72, rows = Math.ceil(Math.min(14, (c.items || []).length) / 2);
    const H = 560 + rows * 46;
    const cv = document.createElement("canvas");
    cv.width = W; cv.height = H;
    const g = cv.getContext("2d");
    const css = getComputedStyle(document.documentElement);
    const v = (n, fb) => (css.getPropertyValue(n) || "").trim() || fb;

    g.fillStyle = v("--surface", "#fff"); g.fillRect(0, 0, W, H);
    g.fillStyle = v("--ink", "#1a1917");
    g.font = '600 44px -apple-system,"PingFang SC",sans-serif';
    g.fillText(c.title || "", pad, pad + 32);
    g.fillStyle = v("--muted", "#6e6a62");
    g.font = '400 22px -apple-system,"PingFang SC",sans-serif';
    g.fillText(`${(c.items || []).length} 款，${c.audience || ""}`, pad, pad + 72);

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
    g.fillText("只收免费或开源，免费版就够用", pad, H - pad);

    cv.toBlob((b) => {
      const a = document.createElement("a");
      a.href = URL.createObjectURL(b);
      a.download = `swiftinstall-${c.id}.png`;
      a.click();
      URL.revokeObjectURL(a.href);
      toast("图片已下载");
    }, "image/png");
  }

  /* ---------------- 命令面板（唯一实现） ---------------- */
  const CMDS = [
    { t: "去清单", d: "查看与管理当前安装清单", k: "1", run: () => go("library") },
    { t: "去发现", d: "浏览精选免费/开源清单", k: "2", run: () => go("discover") },
    { t: "去体检", d: "扫描这台机器，看该装什么", k: "3", run: () => go("scan") },
    { t: "去决策", d: "逐条决定要不要换", k: "4", run: () => go("decide") },
    { t: "去自检", d: "环境是否就绪", k: "5", run: () => go("health") },
    { t: "去分享", d: "把清单变成一张图", k: "6", run: () => go("share") },
    { t: "刷新状态", d: "重新读取安装状态", run: () => loadStatus() },
    { t: "检查更新", d: "看哪些已装软件有新版本", run: () => checkOutdated() },
    { t: "检查应用更新", d: "看当前版本有没有新版", run: () => openUpdate() },
    { t: "设置", d: "AI 补全与偏好", run: () => openSettings() },
  ];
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
    cmdkEl.innerHTML = `<div class="cmdk" role="dialog" aria-modal="true" aria-label="命令">
      <input id="cmdInput" placeholder="搜索命令" autocomplete="off" spellcheck="false">
      <div class="cmdk-list" id="cmdList"></div>
      <div class="cmdk-foot">↑↓ 选择　↵ 执行　esc 关闭</div></div>`;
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
        const st = fuzzy(c.t, q), sd = fuzzy(c.d, q);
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
    if (!cmdShown.length) { list.innerHTML = `<div class="cmdk-grp">没有匹配的命令</div>`; return; }
    list.innerHTML = cmdShown.map((c, i) =>
      `<button class="cmdk-item ${i === cmdSel ? "on" : ""}" data-i="${i}">
        <span class="cmdk-main"><span>${esc(c.t)}</span><span class="cmdk-desc">${esc(c.d || "")}</span></span>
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
      <aside class="drawer" role="dialog" aria-modal="true" aria-label="设置">
        <div class="drawer-head"><div style="flex:1"><div class="drawer-title">设置</div>
          <div class="view-sub">AI 补全为可选能力</div></div>
          <button class="btn btn-ghost btn-icon" data-close aria-label="关闭">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg></button></div>
        <div class="drawer-body">
          <form class="form" id="llmForm">
            <label>接口地址<input class="input" id="llmBase" placeholder="https://api.openai.com/v1" value="${esc(cfg.base_url || "")}"></label>
            <label>API Key<input class="input" id="llmKey" type="password" placeholder="${cfg.configured ? "已配置，留空保持不变" : "sk-…"}" value=""></label>
            <label>模型<input class="input" id="llmModel" placeholder="gpt-4o-mini" value="${esc(cfg.model || "")}"></label>
          </form>
          <p class="view-sub">用于给缺少简介的软件生成说明。不填也能正常安装、体检。</p>
        </div>
        <div class="drawer-foot"><button class="btn" data-close>取消</button><span class="toolbar-spacer"></span>
          <button class="btn btn-primary" id="llmSave">保存</button></div></aside>`;
    document.body.appendChild(drawerEl);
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
        toast(r.configured ? "已保存" : "已保存（配置还不完整）");
      } catch (e) { toast("保存失败：" + e.message); }
    };
  }

  // 应用更新：本地只做"检查 + 指路"，不擅自下载替换。
  async function openUpdate() {
    closeDrawer();
    drawerEl = document.createElement("div");
    drawerEl.innerHTML = `<div class="drawer-scrim" data-close></div>
      <aside class="drawer" role="dialog" aria-modal="true" aria-label="应用更新">
        <div class="drawer-head">
          <div style="flex:1"><div class="drawer-title">${t("update.title")}</div>
            <div class="view-sub">${t("update.current", { v: esc(VERSION || "dev") })}</div></div>
          <button class="btn btn-ghost btn-icon" data-close aria-label="关闭">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
          </button>
        </div>
        <div class="drawer-body" id="updateBody">
          <div class="view-sub">${t("update.checking")}</div>
        </div>
        <div class="drawer-foot">
          <button class="btn" data-close>关闭</button>
          <span class="toolbar-spacer"></span>
          <button class="btn btn-primary" id="updateCheck">${t("update.check")}</button>
        </div></aside>`;
    document.body.appendChild(drawerEl);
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
                <div class="plan-desc">发布 ${esc((u.published || "").slice(0, 10))}</div></div></div>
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
      <aside class="drawer" role="dialog" aria-modal="true" aria-label="版本与云端服务">
        <div class="drawer-head">
          <div style="flex:1">
            <div class="drawer-title">${cloud ? t("nav.login") : t("plan.title")}</div>
            <div class="view-sub">${cloud ? t("plan.cloud.body") : t("plan.sub")}</div>
          </div>
          <button class="btn btn-ghost btn-icon" data-close aria-label="关闭">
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
          <button class="btn" data-close>关闭</button>
          <span class="toolbar-spacer"></span>
          <button class="btn btn-primary" id="planCta" ${cloud ? "" : "disabled"}>${cloud ? t("nav.login") : t("plan.cta.wait")}</button>
        </div></aside>`;
    document.body.appendChild(drawerEl);
    $$("[data-close]", drawerEl).forEach((b) => (b.onclick = closeDrawer));
    const cta = $("#planCta", drawerEl);
    cta.onclick = () => toast("云端服务还在部署，当前版本以本地功能为准");
  }

  async function checkOutdated() {
    try {
      const r = await api("/api/outdated");
      const list = (r.outdated || []).map((x) => (typeof x === "string" ? x : x.name)).filter(Boolean);
      toast(list.length ? `${list.length} 个软件有新版本：${list.slice(0, 4).join("、")}` : "已安装的都是最新");
    } catch (e) { toast("检查更新失败：" + e.message); }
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
    if (typing || cmdOpen) return;

    if (e.key === "?") { e.preventDefault(); toast("1–6 切换视图，←/→ 翻页，j/k 移动，空格勾选，⌘K 命令"); return; }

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
        } else if (e.key === "Enter" && idx >= 0) { e.preventDefault(); rows[idx].click(); return; }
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
  $("#themeBtn").onclick = () => toast("主题跟随系统设置");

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
    if (!ids.length) { toast("所选的软件里没有已安装项"); return; }
    if (!confirm(`卸载 ${ids.length} 个软件？`)) return;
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
  if (planEl) planEl.textContent = HOST === "cloud" ? "登录" : "免费版";

  if (window.sisI18n) window.sisI18n.apply(document);
  document.addEventListener("sis:lang", () => render());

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
