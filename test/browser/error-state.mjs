// 接口挂掉时，界面给不给得出可读的提示。
//
// 为什么需要它：页面在 API 失败时的表现，正常路径下永远看不到。实测过三种
// 错误表现，全是真 bug：
//   - toollists 把「读失败」说成「现在还没有可用的精选清单」，还建议用户去
//     导入 YAML 文件——根因是 fetch 之后没查 r.ok，500 的 JSON 能解析成功，
//     被当成正常数据走进空状态。
//   - audit 显示成「首次启动」的样子，像从来没扫过。
//   - swap 永远停在「正在读取…」——load() 已经把错误写好了，但 apply()
//     在 DOMContentLoaded 又用 data-i18n 把它覆盖回去。
//
// 做法：在文档脚本执行前（Page.addScriptToEvaluateOnNewDocument）把所有
// /api/* 换成 500，然后逐页加载，检查页面上有没有「可读的说明」。
//
// 用法：
//   $env:PAGE_URL="http://127.0.0.1:18080/"; $env:CDP_PORT="9333"
//   node test/browser/error-state.mjs
//
// 退出码：0 全部页面都能给出可读提示；1 有页面把用户卡住。
import process from "node:process";

const BASE = (process.env.PAGE_URL || "http://127.0.0.1:18080/").replace(/\/+$/, "");
const CDP_PORT = process.env.CDP_PORT || "9333";
const SETTLE_MS = Number(process.env.ERROR_SETTLE_MS || 6000);

const PAGES = ["/", "/store", "/audit", "/toollists", "/swap", "/health", "/settings"];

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

await send("Page.enable");
await send("Runtime.enable");
await send("Network.enable");
await send("Network.setCacheDisabled", { cacheDisabled: true });

// 必须在页面脚本之前装好，否则页面自己的 fetch 已经跑完了。
const FAIL_ALL = `(() => {
  const of = window.fetch;
  window.fetch = function (u) {
    const url = typeof u === "string" ? u : (u && u.url) || "";
    if (/\\/api\\//.test(url)) {
      return Promise.resolve(new Response(
        JSON.stringify({ error: "模拟故障：后端不可用" }),
        { status: 500, headers: { "Content-Type": "application/json" } }
      ));
    }
    return of.apply(this, arguments);
  };
  const OE = window.EventSource;
  window.EventSource = function (url, cfg) {
    if (/\\/api\\//.test(String(url))) {
      const self = this;
      this.readyState = 2;
      this.close = function () {};
      this.addEventListener = function () {};
      setTimeout(function () { if (self.onerror) self.onerror(new Event("error")); }, 30);
      return;
    }
    return new OE(url, cfg);
  };
})()`;

const { identifier } = await send("Page.addScriptToEvaluateOnNewDocument", { source: FAIL_ALL });

const INSPECT = `(() => {
  const body = document.body ? document.body.innerText.replace(/\\s+/g, " ").trim() : "";
  const spinning = !!document.querySelector(".st-spin, .spin, .loading, .scan-l");
  // 「说清楚了」= 出现失败 / 重试 / 不可用 这类词，而不是把错误说成「没有」
  const readable = /失败|错误|不可用|重试|刷新|稍后|没能|无法|error|failed|unavailable|retry|try again|could not/i.test(body);
  return JSON.stringify({ len: body.length, spinning, readable, head: body.slice(0, 150) });
})()`;

console.log("接口全部返回 500 时，各页面的表现：\n");
let bad = 0;
for (const page of PAGES) {
  await send("Page.navigate", { url: BASE + page });
  await new Promise((r) => setTimeout(r, SETTLE_MS));
  const r = await send("Runtime.evaluate", { expression: INSPECT, returnByValue: true });
  let d;
  try {
    d = JSON.parse(r.result.value);
  } catch {
    console.log(`? ${page}  量测失败`);
    continue;
  }
  // 转圈且几乎没文字 = 用户被卡住，最糟的情况。
  const stuck = d.spinning && d.len < 60;
  const ok = d.readable && !stuck;
  if (!ok) bad++;
  console.log(
    `${ok ? "✓" : "✗"} ${page.padEnd(16)} 文字${String(d.len).padStart(4)} 字  ` +
      `转圈=${d.spinning ? "是" : "否"}  可读提示=${d.readable ? "是" : "否"}`,
  );
  console.log(`     "${d.head}"`);
}

await send("Page.removeScriptToEvaluateOnNewDocument", { identifier });
ws.close();
console.log(`\n表现不合格的页面: ${bad}`);
process.exit(bad === 0 ? 0 : 1);
