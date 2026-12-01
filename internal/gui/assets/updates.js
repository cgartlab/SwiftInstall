// 检查更新：列出「哪个软件、从什么版本到什么版本」，并且真的能更新。
//
// 以前点一下只弹一句「36 个软件有更新：7-Zip、Android Platform Tools…」：
// 既没有版本号，也不能更新，用户看不出这个功能有什么用。这里把它做成一个
// 面板：逐条显示当前版本 → 可用版本，勾选后直接升级，复用与安装同一套 SSE。
(() => {
  if (typeof window.__siUpdatesLoaded !== "undefined") return;
  window.__siUpdatesLoaded = true;

  const $u = (id) => document.getElementById(id);
  let entries = [];

  async function openUpdates() {
    const appUpd = $u("checkAppUpdate");
    if (appUpd) appUpd.addEventListener("click", checkAppUpdate);
    const btn = $u("checkUpdates");
    const orig = btn ? btn.innerHTML : "";
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = "检查中…";
    }
    try {
      const r = await fetch("/api/outdated").then((r) => r.json());
      if (r.error) {
        toast("检查更新失败：" + r.error);
        return;
      }
      entries = (r.entries || []).map((e) => ({
        id: e.id,
        name: e.name || "",
        version: e.version || "",
        available: e.available || "",
        inManifest: !!e.inManifest,
        selected: !!e.inManifest,
      }));
      // 老后端只回一串 ID：没有版本也照实显示，不编造版本号。
      if (!entries.length && (r.outdated || []).length) {
        entries = r.outdated.map((id) => ({
          id,
          name: "",
          version: "",
          available: "",
          inManifest: true,
          selected: true,
        }));
      }
      render();
      $u("updOverlay").hidden = false;
      $u("updClose").focus();
    } catch (e) {
      toast("检查更新出错：" + errText(e));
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

    if (!entries.length) {
      list.innerHTML = `<div class="upd-empty">这台机器上的软件都已是最新版本。</div>`;
      $u("updSub").textContent = "没有发现可更新的软件";
      $u("updRun").hidden = true;
      syncSummary();
      return;
    }
    $u("updRun").hidden = false;

    const inManifest = entries.filter((e) => e.inManifest).length;
    $u("updSub").textContent =
      `共 ${entries.length} 项可更新` +
      (inManifest ? `，其中 ${inManifest} 项在你当前清单里` : "（均不在当前清单里）");

    for (const e of entries) {
      const row = document.createElement("label");
      row.className = "upd-row";

      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = e.selected;
      cb.addEventListener("change", () => {
        e.selected = cb.checked;
        syncSummary();
      });

      const icon = document.createElement("span");
      icon.className = "pkg-icon";
      const img = document.createElement("img");
      img.alt = "";
      img.loading = "lazy";
      img.src = `/api/icon?id=${encodeURIComponent(e.id)}&name=${encodeURIComponent(e.name || "")}`;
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
      if (e.version && e.available) {
        ver.textContent = `${e.version} → ${e.available}`;
      } else if (e.available) {
        ver.textContent = `→ ${e.available}`;
      } else {
        ver.textContent = "";
        ver.hidden = true;
      }

      const tag = document.createElement("span");
      tag.className = "upd-tag";
      tag.textContent = e.inManifest ? "清单内" : "清单外";
      if (!e.inManifest) tag.classList.add("out");

      row.append(cb, icon, name, ver, tag);
      list.appendChild(row);
    }
    syncSummary();
  }

  function syncSummary() {
    const n = entries.filter((e) => e.selected).length;
    $u("updSum").textContent = n ? `已选 ${n} 项` : "未选择";
    $u("updRun").disabled = n === 0;
  }

  async function runUpdates() {
    const ids = entries.filter((e) => e.selected).map((e) => e.id);
    if (!ids.length) {
      toast("先勾选要更新的软件");
      return;
    }
    const ok = await askConfirm({
      title: `更新 ${ids.length} 项软件`,
      sub: "逐个升级到最新版本",
      body:
        "更新会依次执行，单个软件通常 10–60 秒，期间请不要关闭窗口。" +
        (ids.length > 12 ? `（列表只显示前 12 项，共 ${ids.length} 项）` : ""),
      items: ids.slice(0, 12).map(displayNameOf),
      ok: "开始更新",
    });
    if (!ok) return;

    const prog = $u("updProgress");
    prog.hidden = false;
    prog.innerHTML = "";
    $u("updRun").disabled = true;
    $u("updClose").disabled = true;
    $u("updSub").textContent = "正在更新…";

    const es = new EventSource(
      `/api/run?action=upgrade&ids=${encodeURIComponent(ids.join(","))}`
    );
    let done = 0;
    let total = ids.length;

    es.addEventListener("start", (ev) => {
      const d = JSON.parse(ev.data);
      total = d.total || total;
      $u("updSub").textContent = `正在更新… 0 / ${total}`;
    });

    es.addEventListener("progress", (ev) => {
      const d = JSON.parse(ev.data);
      done = d.index || done + 1;
      $u("updSub").textContent = `正在更新… ${done} / ${total}`;
      const row = document.createElement("div");
      row.className = "upd-prow " + (d.status || "");
      const label = d.name || displayNameOf(d.id);
      const mark =
        d.status === "success" ? "✓" : d.status === "failed" ? "✕" : d.status === "needs_reboot" ? "⟳" : "…";
      row.innerHTML =
        `<span class="upd-pmark">${mark}</span>` +
        `<span class="upd-pname"></span>` +
        `<span class="upd-pmsg"></span>`;
      row.querySelector(".upd-pname").textContent = label;
      row.querySelector(".upd-pmsg").textContent =
        d.status === "failed" ? d.error || "更新失败" : d.status === "needs_reboot" ? "需要重启" : "";
      prog.appendChild(row);
      prog.scrollTop = prog.scrollHeight;
    });

    es.addEventListener("done", (ev) => {
      const d = JSON.parse(ev.data);
      es.close();
      $u("updRun").disabled = false;
      $u("updClose").disabled = false;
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
      $u("updRun").disabled = false;
      $u("updClose").disabled = false;
      $u("updSub").textContent = "更新中断：连接已断开";
    };
  }

  // 检查程序自身的更新：与「检查更新」（装软件的版本）是两件事，
  // 分开命名，避免用户以为是在检查已装软件的更新。
  async function checkAppUpdate() {
    const btn = $u("checkAppUpdate");
    const orig = btn ? btn.textContent : "";
    if (btn) {
      btn.disabled = true;
      btn.textContent = "检查中…";
    }
    try {
      const res = await fetch("/api/update-check").then((r) => r.json());
      if (res.error) {
        toast("检查失败：" + res.error);
        return;
      }
      if (!res.hasUpdate) {
        toast(`已是最新版本（${res.current}）。`);
        return;
      }
      const ok = await askConfirm({
        title: `发现新版本 ${res.latest}`,
        sub: `当前 ${res.current}`,
        body: (res.notes ? res.notes + "\n\n" : "") + "下载并替换程序后需要重新打开 SwiftInstall。",
        ok: "下载并更新",
      });
      if (!ok) return;
      toast("正在下载更新…");
      const apply = await fetch("/api/update/apply", { method: "POST" }).then((r) => r.json());
      if (!apply.ok) {
        toast((apply.error || "更新失败") + (apply.hint ? " " + apply.hint : ""));
        return;
      }
      toast(`已更新到 ${apply.latest}，请重新打开 SwiftInstall。`);
    } catch (e) {
      toast("检查失败：" + (e && e.message ? e.message : e));
    } finally {
      if (btn) {
        btn.disabled = false;
        btn.textContent = orig;
      }
    }
  }

  function bind() {
    const btn = $u("checkUpdates");
    if (btn) btn.addEventListener("click", openUpdates);
    const close = $u("updClose");
    if (close) close.addEventListener("click", () => ($u("updOverlay").hidden = true));
    const run = $u("updRun");
    if (run) run.addEventListener("click", runUpdates);
    const ov = $u("updOverlay");
    if (ov) {
      ov.addEventListener("click", (e) => {
        if (e.target === ov) ov.hidden = true;
      });
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", bind);
  } else {
    bind();
  }
})();
