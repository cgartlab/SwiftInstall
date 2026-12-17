// 逐页点击可交互元素，捕获运行期异常。
//
// 为什么需要它：静态检查能证明「按钮存在于 DOM 里」，但证明不了「点了会执行」。
// share 页曾经有一个真 bug——`LIC_KEY` 未定义，「下载图片」的处理函数整行抛
// ReferenceError，按钮毫无反应；而当时的所有检查都通过了：元素在、disabled 是
// false、文案也对。只有真的点一下才看得见。
//
// 安全：注入的护栏把 fetch / EventSource 包住，打到 /api/run、/api/uninstall、
// /api/install、/api/update 的请求一律 reject，另外按 id/类名/文案跳过会写用户
// 配置（save / import / reset / delete / clear）和装卸软件的控件。这两层同时
// 生效才点——第 75 轮误跑 `sis uninstall --yes` 删掉用户 6 个软件，这条护栏
// 就是那次教训的产物。
//
// 用法（需要先起一个 `sis web` 和带远程调试端口的浏览器）：
//   $env:PAGE_URL="http://127.0.0.1:18080/"; $env:CDP_PORT="9333"
//   node test/browser/click-check.mjs
//
// 退出码：0 全部页面零异常；1 有页面抛异常。
import process from "node:process";

const BASE = (process.env.PAGE_URL || "http://127.0.0.1:18080/").replace(/\/+$/, "");
const CDP_PORT = process.env.CDP_PORT || "9333";
const SETTLE_MS = Number(process.env.CLICK_SETTLE_MS || 6500);

const PAGES = [
  "/",
  "/store",
  "/audit",
  "/toollists",
  "/swap",
  "/health",
  "/share?id=windows-essentials",
  "/settings",
];
const LANGS = ["zh-CN", "en"];

const list = await (await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`)).json();
const target = list.find((x) => x.type === "page");
if (!target) {
  console.error("找不到可用的 CDP page target");
  process.exit(1);
}

const ws = await new Promise((res, rej) => {
  const w = new WebSocket(target.webSocketDebuggerUrl);
  w.onopen = () => res(w);
  w.onerror = () => rej(new Error("WebSocket 连接失败"));
});

let seq = 0;
const errors = [];
const send = (method, params = {}) => {
  const id = ++seq;
  return new Promise((res, rej) => {
    const h = (e) => {
      const m = JSON.parse(e.data);
      if (m.id !== id) return;
      ws.removeEventListener("message", h);
      m.error ? rej(new Error(JSON.stringify(m.error))) : res(m.result);
    };
    ws.addEventListener("message", h);
    ws.send(JSON.stringify({ id, method, params }));
  });
};

ws.addEventListener("message", (e) => {
  const m = JSON.parse(e.data);
  if (m.method !== "Runtime.exceptionThrown") return;
  const d = m.params.exceptionDetails;
  const desc = ((d.exception || {}).description || d.text || "").split("\n")[0];
  errors.push(desc);
});

await send("Page.enable");
await send("Runtime.enable");
await send("Network.enable");
await send("Network.setCacheDisabled", { cacheDisabled: true });

const GUARD = `(() => {
  const DANGER = /\\/api\\/(run|uninstall|install|update|remove)/;
  const of = window.fetch;
  window.fetch = function (u) {
    const url = typeof u === "string" ? u : (u && u.url) || "";
    if (DANGER.test(url)) return Promise.reject(new Error("PROBE_GUARD: 拦截危险请求 " + url));
    return of.apply(this, arguments);
  };
  const OE = window.EventSource;
  window.EventSource = function (url, cfg) {
    if (DANGER.test(String(url))) throw new Error("PROBE_GUARD: 拦截危险 SSE " + url);
    return new OE(url, cfg);
  };
  window.EventSource.prototype = OE.prototype;
})()`;

const CLICK_ALL = `(() => {
  // 会写用户配置、装卸软件、弹文件选择框的一律不点。
  // 下载 / 复制 / 导出是纯前端或只读下载，放开。
  const DENY = /install|uninstall|remove|reset|clear|delete|save|import/i;
  const out = { clicked: [], skipped: [] };
  for (const el of document.querySelectorAll("button, a[href], [role=button], summary")) {
    const st = getComputedStyle(el);
    if (st.display === "none" || st.visibility === "hidden") continue;
    if (!el.getClientRects().length) continue;
    let hidden = false;
    for (let a = el; a && a !== document.body; a = a.parentElement) {
      if (getComputedStyle(a).display === "none") { hidden = true; break; }
    }
    if (hidden) continue;
    const sig = (el.id || "") + " " + (el.className || "") + " " + (el.textContent || "");
    const label = el.id ? "#" + el.id : el.tagName.toLowerCase() + "." + String(el.className || "").split(/\\s+/)[0];
    if (DENY.test(sig)) { out.skipped.push(label); continue; }
    if (el.tagName === "A" && el.getAttribute("href") && !el.getAttribute("href").startsWith("#")) {
      out.skipped.push(label + "(外链)");
      continue;
    }
    try { el.click(); out.clicked.push(label); } catch { out.skipped.push(label + "(抛错)"); }
  }
  return JSON.stringify(out);
})()`;

let bad = 0;
for (const page of PAGES) {
  for (const lang of LANGS) {
    errors.length = 0;
    const url = `${BASE}${page}${page.includes("?") ? "&" : "?"}lang=${lang}`;
    await send("Page.navigate", { url });
    await new Promise((r) => setTimeout(r, SETTLE_MS));

    const guard = await send("Runtime.evaluate", { expression: GUARD, returnByValue: true });
    if (guard.exceptionDetails) {
      console.log(`! ${page} ${lang}  护栏注入失败，跳过`);
      continue;
    }
    const r = await send("Runtime.evaluate", { expression: CLICK_ALL, returnByValue: true });
    await new Promise((res) => setTimeout(res, 1200));

    let info = { clicked: [], skipped: [] };
    try {
      info = JSON.parse(r.result.value);
    } catch {
      // 拿不到统计不影响异常判定
    }
    const real = errors.filter((e) => !/PROBE_GUARD/.test(e));
    bad += real.length;
    const mark = real.length ? "✗" : "✓";
    console.log(
      `${mark} ${page.padEnd(30)} ${lang.padEnd(6)} 点了 ${String(info.clicked.length).padStart(2)} 个，` +
        `跳过 ${String(info.skipped.length).padStart(2)} 个，异常 ${real.length}`,
    );
    for (const e of real.slice(0, 3)) console.log("      → " + e.slice(0, 130));
  }
}

ws.close();
console.log(`\n点击触发的异常总数: ${bad}`);
process.exit(bad === 0 ? 0 : 1);
