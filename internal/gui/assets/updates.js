// 更新软件：列出「哪个软件、从什么版本到什么版本」，并且真的能更新。
//
// 批量选择按 PatternFly 的 bulk selection 与常见的批量操作实践做：
//  · 表头勾选框三态（空 / 半选 / 全选），**半选时点击变全选**而不是清空；
//  · 选项里把数字说出来（「全选 37」），不隐藏真正的作用范围；
//  · 有筛选时，全选只作用于当前筛选，计数与按钮文案跟着实时变；
//  · 支持 Shift+点击选区间；
//  · 选择存在应用状态里，不依赖 DOM。
(() => {
  if (typeof window.__siUpdatesLoaded !== "undefined") return;
  window.__siUpdatesLoaded = true;

  const $u = (id) => document.getElementById(id);

  let entries = [];        // 全部可更新项
  let selected = new Set(); // 选中的 id（应用状态，不是 DOM）
  let filter = "all";      // all | in | out
  let anchor = -1;         // Shift+点击的锚点（在当前可见列表里的下标）
  let running = false;

  // realVersion 判断一个字符串是不是真的版本号。
  // 「至少含数字」是最省事也最准的门槛：Unknown、2.55.0.3 都没有数字。
  function realVersion(v) {
    const s = String(v || "").trim();
    if (!s) return "";
    if (/^unknown$/i.test(s)) return "";
    if (!/\d/.test(s)) return "";
    return s;
  }
  const visible = () =>
    entries.filter((e) => (filter === "all" ? true : filter === "in" ? e.inManifest : !e.inManifest));

  async function openUpdates() {
    const btn = $u("checkUpdates");
    const orig = btn ? btn.innerHTML : "";
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = "正在检查…";
    }
    try {
      const r = await jsonOK(await fetch("/api/outdated"));
      if (r.error) {
        toast("更新检查失败：" + r.error + "。下一步：重试一次；仍然失败就打开「系统自检」，看包管理器是否可用。");
        return;
      }
      const list = (r.entries || []).map((e) => ({
        id: e.id,
        name: e.name || "",
        version: e.version || "",
        available: e.available || "",
        inManifest: !!e.inManifest,
      }));
      // 老后端只回一串 ID：没有版本也照实显示，不编造版本号。
      entries = list.length
        ? list
        : (r.outdated || []).map((id) => ({ id, name: "", version: "", available: "", inManifest: true }));

      // 默认只选清单内的（那才是这个产品该管的范围）；清单外默认不勾。
      selected = new Set(entries.filter((e) => e.inManifest).map((e) => e.id));
      filter = "all";
      anchor = -1;

      render();
      $u("updOverlay").hidden = false;
      // 模态：背景整体 inert，Tab 不会跑到后面的清单里；关闭时恢复。
      document.querySelectorAll("body > *:not(#updOverlay)").forEach((el) => el.setAttribute("inert", ""));
      $u("updClose").focus();
      bindOnce();
    } catch (e) {
      toast("更新检查出错：" + errText(e) + "。下一步：检查网络后重试。");
    } finally {
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = orig;
      }
    }
  }

  function render() {
    const list = $u("updList");
    const prog = $u("updProgress");
    list.innerHTML = "";
    prog.hidden = true;
    prog.innerHTML = "";

    const inCount = entries.filter((e) => e.inManifest).length;
    const outCount = entries.length - inCount;
    const chips = $u("updFilters").querySelectorAll("button");
    chips[0].querySelector("b").textContent = entries.length;
    chips[1].querySelector("b").textContent = inCount;
    chips[2].querySelector("b").textContent = outCount;
    chips.forEach((b) => b.classList.toggle("on", b.dataset.f === filter));
    // 清单外为 0 时那个筛选点了也没内容，直接禁用。
    chips[2].disabled = outCount === 0;
    // 禁用必须说原因，否则用户只看到一个灰掉的筛选，不知道是为什么。
    chips[0].title = `全部 ${entries.length} 项可更新`;
    chips[1].title = `只看在安装清单里的 ${inCount} 项`;
    chips[2].title = outCount ? `只看不在安装清单里的 ${outCount} 项` : "没有安装清单外的可更新项";

    if (!entries.length) {
      $u("updToolbar").hidden = true;
      list.innerHTML = `<div class="upd-empty">所有已装软件都是最新版本，没有要更新的项。下一步：关闭这个面板即可。</div>`;
      $u("updSub").textContent = "没有发现可更新的软件";
      $u("updRun").hidden = true;
      syncSummary();
      return;
    }
    $u("updToolbar").hidden = false;
    $u("updRun").hidden = false;

    $u("updSub").textContent = `共 ${entries.length} 项可更新，其中 ${inCount} 项在当前安装清单里`;

    const items = visible();
    if (!items.length) {
      const hint = filter === "in" && outCount ? `切到「安装清单外」可看到 ${outCount} 项。`
        : filter === "out" && inCount ? `切到「安装清单内」可看到 ${inCount} 项。`
          : "切到「全部」看看。";
      list.innerHTML = `<div class="upd-empty">这个筛选下没有可更新项。${hint}</div>`;
      syncSummary();
      return;
    }

    items.forEach((e, idx) => {
      const row = document.createElement("label");
      row.className = "upd-row";
      row.dataset.id = e.id;

      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = selected.has(e.id);
      cb.addEventListener("click", (ev) => {
        // Shift+点击：选中从锚点到这里的区间（批量列表的基本期待）。
        if (ev.shiftKey && anchor >= 0) {
          // 这里不能 preventDefault：浏览器已经把这一行的复选框切到目标状态，
          // 阻止默认行为会把它回滚，导致计数与可见勾选对不上。
          const [a, b] = anchor < idx ? [anchor, idx] : [idx, anchor];
          const want = !selected.has(e.id);
          for (let i = a; i <= b; i++) {
            if (want) selected.add(items[i].id);
            else selected.delete(items[i].id);
          }
        } else {
          if (cb.checked) selected.add(e.id);
          else selected.delete(e.id);
        }
        anchor = idx;
        refreshRows();
      });

      const icon = document.createElement("span");
      icon.className = "pkg-icon";
      const img = document.createElement("img");
      img.alt = "";
      img.loading = "lazy";
      // 走 app.js 的 iconURL：它带图标缓存版本号，设置页清缓存后这里也能换新图。
      img.src = iconURL(e.id, e.name);
      const fallback = () => {
        img.remove();
        icon.classList.add("mono");
        icon.textContent = (e.id.replace(/[^a-z0-9]/gi, "")[0] || "?").toUpperCase();
      };
      img.addEventListener("error", fallback);
      img.addEventListener("load", () => {
        if (img.naturalWidth <= 1 || img.naturalHeight <= 1) fallback();
      });
      icon.appendChild(img);

      const name = document.createElement("span");
      name.className = "upd-name";
      name.textContent = e.name || displayNameOf(e.id);
      name.title = e.id;

      const ver = document.createElement("span");
      ver.className = "upd-ver";
      // winget 有时给不出真版本：`Unknown`，或者干脆把内部标识当版本
      // （2.55.0.3 → 5.3.5.0）。照原样显示等于给用户看乱码。
      const from = realVersion(e.version);
      const to = realVersion(e.available);
      if (from && to) ver.textContent = `${from} → ${to}`;
      else if (to) ver.textContent = `可更新到 ${to}`;
      else if (from) ver.textContent = `当前 ${from}`;
      else ver.textContent = "有可用更新";

      const tag = document.createElement("span");
      tag.className = "upd-tag" + (e.inManifest ? "" : " out");
      tag.textContent = e.inManifest ? "安装清单内" : "安装清单外";

      row.append(cb, icon, name, ver, tag);
      list.appendChild(row);
    });

    // 用 refreshRows 收尾：它会同步表头勾选框的三态（半选也是状态之一）。
    refreshRows();
  }

  // refreshRows 只改勾选状态与计数，不重建 DOM（避免闪一下、也保住滚动位置）。
  function refreshRows() {
    const items = visible();
    $u("updList").querySelectorAll(".upd-row").forEach((row) => {
      const cb = row.querySelector('input[type="checkbox"]');
      if (cb) cb.checked = selected.has(row.dataset.id);
    });
    const m = $u("updMaster");
    const sel = items.filter((e) => selected.has(e.id)).length;
    m.checked = items.length > 0 && sel === items.length;
    m.indeterminate = sel > 0 && sel < items.length;
    syncSummary();
  }

  function syncSummary() {
    const items = visible();
    const selVisible = items.filter((e) => selected.has(e.id)).length;
    const selAll = entries.filter((e) => selected.has(e.id)).length;

    // 数字说清楚：选了当前筛选里的几个、总共几个。
    $u("updCount").textContent =
      `已选 ${selAll} / 共 ${entries.length} 项` +
      (selAll !== selVisible ? `（当前筛选 ${selVisible}）` : "");

    const allBtn = $u("updAll");
    allBtn.textContent = items.length ? `全选 ${items.length} 项` : "全选";
    allBtn.disabled = running || items.length === 0 || selVisible === items.length;
    allBtn.title = items.length
      ? `选中当前筛选下的 ${items.length} 项`
      : "当前筛选下没有可选的项";

    const none = $u("updNone");
    none.disabled = running || selAll === 0;
    none.title = selAll ? `取消已勾选的 ${selAll} 项（不会动已装的软件）` : "当前没有勾选任何项";
    const inv = $u("updInvert");
    inv.disabled = running || items.length === 0;
    inv.title = items.length ? `反转当前筛选下 ${items.length} 项的勾选` : "当前筛选下没有可反选的项";

    const run = $u("updRun");
    run.disabled = running || selAll === 0;
    run.textContent = selAll ? `更新 ${selAll} 项` : "更新所选";
    run.title = selAll ? `更新已勾选的 ${selAll} 项软件` : "先勾选要更新的软件";
    $u("updSum").textContent = selAll ? `已选 ${selAll} / 共 ${entries.length} 项` : "还没勾选要更新的软件";
  }

  function closeUpdates() {
    $u("updOverlay").hidden = true;
    document.querySelectorAll("[inert]").forEach((el) => el.removeAttribute("inert"));
  }

  let bound = false;
  function bindOnce() {
    if (bound) return;
    bound = true;

    $u("updMaster").addEventListener("click", (ev) => {
      const items = visible();
      const selVisible = items.filter((e) => selected.has(e.id)).length;
      // 半选时点击：按规范是「全选」，而不是清空。
      const wantSelect = !(selVisible === items.length && items.length > 0);
      items.forEach((e) => (wantSelect ? selected.add(e.id) : selected.delete(e.id)));
      if (ev.shiftKey) anchor = items.length - 1;
      refreshRows();
    });

    $u("updAll").addEventListener("click", () => {
      visible().forEach((e) => selected.add(e.id));
      refreshRows();
    });
    $u("updNone").addEventListener("click", () => {
      selected.clear();
      refreshRows();
    });
    $u("updInvert").addEventListener("click", () => {
      visible().forEach((e) => {
        if (selected.has(e.id)) selected.delete(e.id);
        else selected.add(e.id);
      });
      refreshRows();
    });

    $u("updFilters").addEventListener("click", (ev) => {
      const b = ev.target.closest("button[data-f]");
      if (!b || b.disabled) return;
      filter = b.dataset.f;
      anchor = -1;
      render();
    });

    $u("updClose").addEventListener("click", () => {
      if (running) return; // 更新中不许关，关掉会断掉进度流
      closeUpdates();
    });
    $u("updOverlay").addEventListener("click", (e) => {
      if (e.target === $u("updOverlay") && !running) closeUpdates();
    });
    $u("updRun").addEventListener("click", runUpdates);

    // 键盘：A 全选当前筛选、I 反选、Esc 关闭。
    document.addEventListener("keydown", (e) => {
      if ($u("updOverlay").hidden || running) return;
      const tag = (e.target && e.target.tagName || "").toLowerCase();
      if (tag === "input" && e.target.type === "text") return;
      if (e.key === "Escape") {
        closeUpdates();
        return;
      }
      if (e.key === "Tab") {
        // 焦点陷阱：在「关闭」和「更新所选」之间循环。
        const first = $u("updClose");
        const last = $u("updRun");
        const active = document.activeElement;
        if (e.shiftKey && active === first) { e.preventDefault(); last.focus(); }
        else if (!e.shiftKey && active === last) { e.preventDefault(); first.focus(); }
      }
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const k = e.key.toLowerCase();
      if (k === "a") {
        e.preventDefault();
        visible().forEach((x) => selected.add(x.id));
        refreshRows();
      } else if (k === "i") {
        e.preventDefault();
        visible().forEach((x) => {
          if (selected.has(x.id)) selected.delete(x.id);
          else selected.add(x.id);
        });
        refreshRows();
      }
    });
  }

  async function runUpdates() {
    const ids = entries.filter((e) => selected.has(e.id)).map((e) => e.id);
    if (!ids.length) {
      toast("先勾选要更新的软件");
      return;
    }
    const outside = entries.filter((e) => selected.has(e.id) && !e.inManifest).length;
    const ok = await askConfirm({
      title: `更新 ${ids.length} 项软件`,
      sub: outside ? `其中 ${outside} 项不在当前安装清单里` : "全部在当前安装清单内",
      body:
        "更新会依次执行，单个软件通常 10–60 秒，期间请不要关闭窗口。" +
        (ids.length > 12 ? `（列表只显示前 12 项，共 ${ids.length} 项）` : ""),
      items: ids.slice(0, 12).map(displayNameOf),
      ok: `开始更新 ${ids.length} 项`,
    });
    if (!ok) return;

    running = true;
    let aborted = false;
    // 「停止」：中断当前操作，已完成的不回滚。
    const stopBtn = document.createElement("button");
    stopBtn.className = "mini";
    stopBtn.textContent = "停止";
    stopBtn.title = "中断当前操作，已完成的不回滚";
    stopBtn.addEventListener("click", () => {
      aborted = true;
      stopBtn.disabled = true;
      stopBtn.textContent = "已停止";
      // 主动断开：服务端不会为一次被放弃的流再回 done，面板不能停在「运行中」。
      try { es.close(); } catch (_) {}
      running = false;
      $u("updRun").disabled = false;
      $u("updClose").disabled = false;
      $u("updClose").title = "";
      $u("updSub").textContent = "已停止：已完成的项不会回滚。下一步：重新打开面板，看还有哪些没更新。";
    });
    // 挂在标题行右侧，而不是 updSub 里：updSub 的文案在下面每一行都会被重写，
    // 一写 textContent 就把追加进去的子元素一起清掉——「停止」以前就是这样消失的。
    const head = $u("updTitle").parentElement;
    if (head) head.appendChild(stopBtn);
    const prog = $u("updProgress");
    prog.hidden = false;
    prog.innerHTML = "";
    $u("updRun").disabled = true;
    $u("updClose").disabled = true;
    // 禁用态的文字提示在 Chromium 里不会弹出（禁用的元素不派发鼠标事件），
    // 所以原因写在 updSub 上：下面几行会把「正在更新…」写在同一个位置。
    $u("updClose").title = "更新进行中，完成或中断后才能关闭";
    $u("updSub").textContent = "正在更新…";
    syncSummary();

    const es = new EventSource(`/api/run?action=upgrade&ids=${encodeURIComponent(ids.join(","))}`);
    let total = ids.length;

    es.addEventListener("start", (ev) => {
      const d = JSON.parse(ev.data);
      total = d.total || total;
      $u("updSub").textContent = `正在更新… 0 / ${total}`;
    });

    es.addEventListener("progress", (ev) => {
      if (aborted) { es.close(); return; }
      const d = JSON.parse(ev.data);
      $u("updSub").textContent = `正在更新… ${d.index} / ${total}`;
      const row = document.createElement("div");
      row.className = "upd-prow " + (d.status || "");
      const label = d.name || displayNameOf(d.id);
      const mark =
        d.status === "success" ? "✓" : d.status === "failed" ? "✕" : d.status === "needs_reboot" ? "⟳" : "…";
      row.innerHTML = `<span class="upd-pmark">${mark}</span><span class="upd-pname"></span><span class="upd-pmsg"></span>`;
      row.querySelector(".upd-pname").textContent = label;
      row.querySelector(".upd-pmsg").textContent =
        d.status === "failed" ? d.error || "更新失败" : d.status === "needs_reboot" ? "需要重启" : "";
      prog.appendChild(row);
      prog.scrollTop = prog.scrollHeight;
    });

    es.addEventListener("done", (ev) => {
      const d = JSON.parse(ev.data);
      es.close();
      running = false;
      stopBtn.remove();
      $u("updRun").disabled = false;
      $u("updClose").disabled = false;
      $u("updClose").title = "";
      const parts = [];
      if (d.succeeded) parts.push(`${d.succeeded} 项成功`);
      if (d.failed) parts.push(`${d.failed} 项失败`);
      if (d.needsReboot) parts.push(`${d.needsReboot} 项需重启`);
      const text = parts.join(" · ") || "没有执行任何更新";
      $u("updSub").textContent = `更新完成：${text}`;
      if (d.failed && d.failedIds && d.failedIds.length) {
        const note = document.createElement("div");
        note.className = "upd-note";
        note.textContent = "失败的：" + d.failedIds.map(displayNameOf).join("、");
        prog.appendChild(note);
      }
      toast(`更新完成：${text}`);
      // 更新后重新检查一遍：面板里的数据必须反映真实状态。
      setTimeout(() => openUpdates(), 900);
    });

    es.onerror = () => {
      es.close();
      running = false;
      stopBtn.remove();
      $u("updRun").disabled = false;
      $u("updClose").disabled = false;
      $u("updClose").title = "";
      $u("updSub").textContent = "更新中断：进度流断开了，已完成的项不会回滚。下一步：关闭面板后重新打开，看还有哪些没更新。";
    };
  }

  // 侧栏的「检查程序更新」是查 SwiftInstall 本体（不是已装软件）。
  // 之前这个按钮只出现在 HTML 里，没有绑定任何处理——点了完全没反应。
  async function checkAppUpdate() {
    const btn = $u("checkAppUpdate");
    const orig = btn ? btn.textContent : "";
    if (btn) {
      btn.disabled = true;
      btn.textContent = "检查中…";
    }
    try {
      const r = await jsonOK(await fetch("/api/update-check"));
      if (r.error) toast("更新检查失败：" + r.error + "。下一步：确认网络或代理可用后重试。");
      else if (r.hasUpdate) toast(`有新版本 ${r.latest}，到「设置 → 更新」里下载`);
      else if (r.warning) toast(r.warning);
      else toast("SwiftInstall 已是最新版本");
    } catch (e) {
      toast("更新检查失败：" + errText(e) + "。下一步：确认网络或代理可用后重试。");
    } finally {
      if (btn) {
        btn.disabled = false;
        btn.textContent = orig;
      }
    }
  }

  // 「启动时检查程序更新」这个开关以前是死的：值存进了 gui.json，没有任何代码读它。
  // 现在页面加载后按设置决定要不要静默查一次，只有真的更新才提示。
  async function maybeAutoCheck() {
    try {
      const cfg = await fetch("/api/settings").then((r) => { if (!r.ok) throw new Error("服务返回 HTTP " + r.status); return r.json(); });
      if (!cfg || !cfg.settings || !cfg.settings.autoCheckUpdate) return;
      const r = await jsonOK(await fetch("/api/update-check"));
      if (r && r.hasUpdate) {
        toast(`SwiftInstall 有新版本 ${r.latest}，可在「设置 → 更新」里下载`);
      }
    } catch (_) {
      /* 自动检查失败不打扰用户 */
    }
  }

  function bind() {
    const btn = $u("checkUpdates");
    if (btn) btn.addEventListener("click", openUpdates);
    const app = $u("checkAppUpdate");
    if (app) app.addEventListener("click", checkAppUpdate);
    setTimeout(maybeAutoCheck, 1500);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", bind);
  } else {
    bind();
  }
})();
