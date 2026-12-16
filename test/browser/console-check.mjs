// 在真实浏览器里收集控制台错误、未捕获异常、CSP 拦截与坏图。
//
// 为什么单独一个脚本：`ui-check.mjs` 证明「点了有反应」，证明不了
// 「页面加载过程中有没有东西在后台坏掉」。改安全头（CSP）、改资源路径、
// 改 fetch 方式之后，界面常常是「看起来正常、控制台一片红」，
// 而这类失败在静态检查与 Go 单测里都看不见。

const CDP_PORT = Number(process.env.CDP_PORT || 9333);
const PAGE_URL = process.env.PAGE_URL || "http://127.0.0.1:8899/";
const SETTLE_MS = Number(process.env.SETTLE_MS || 8000);

async function cdpTargets() {
  const res = await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`);
  return res.json();
}

function connect(url) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(url);
    ws.onopen = () => resolve(ws);
    ws.onerror = () => reject(new Error("websocket error"));
  });
}

let nextId = 1;
function send(ws, method, params = {}) {
  const id = nextId++;
  return new Promise((resolve, reject) => {
    const onMessage = (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.id !== id) return;
      ws.removeEventListener("message", onMessage);
      if (msg.error) reject(new Error(JSON.stringify(msg.error)));
      else resolve(msg.result);
    };
    ws.addEventListener("message", onMessage);
    ws.send(JSON.stringify({ id, method, params }));
  });
}

async function evaluate(ws, expression) {
  const res = await send(ws, "Runtime.evaluate", {
    expression,
    awaitPromise: true,
    returnByValue: true,
  });
  if (res.exceptionDetails) {
    throw new Error("page exception: " + JSON.stringify(res.exceptionDetails.text || res.exceptionDetails));
  }
  return res.result.value;
}

const problems = [];
function problem(kind, text) {
  problems.push(`${kind}: ${text}`);
}

// 浏览器自己装的扩展也会往控制台写东西（MetaMask 那套 ObjectMultiplex /
// MaxListenersExceededWarning 尤其吵）。它们跟被测页面无关，混进来只会让人
// 以为界面坏了，所以按调用栈里的来源 URL 过滤掉。
function fromExtension(params) {
  const frames = params.stackTrace && params.stackTrace.callFrames;
  if (!frames || !frames.length) return false;
  const url = frames[0].url || "";
  return url.startsWith("chrome-extension://") || url.startsWith("moz-extension://");
}

(async () => {
  const targets = await cdpTargets();
  const page = targets.find((t) => t.type === "page" && t.url.startsWith(PAGE_URL));
  if (!page) {
    console.error("找不到页面目标:", targets.map((t) => `${t.type} ${t.url}`).join(", "));
    process.exit(2);
  }
  const ws = await connect(page.webSocketDebuggerUrl);

  ws.addEventListener("message", (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.method === "Runtime.exceptionThrown") {
      const d = msg.params.exceptionDetails;
      const top = d.stackTrace && d.stackTrace.callFrames && d.stackTrace.callFrames[0];
      if (top && (top.url || "").startsWith("chrome-extension://")) return;
      problem("未捕获异常", d.exception?.description || d.text || "unknown");
    }
    if (msg.method === "Runtime.consoleAPICalled") {
      const type = msg.params.type;
      if (type !== "error" && type !== "warning") return;
      if (fromExtension(msg.params)) return;
      const text = msg.params.args
        .map((a) => a.value ?? a.description ?? a.type)
        .join(" ");
      if (type === "warning" && /favicon/i.test(text)) return;
      problem(type === "error" ? "console.error" : "console.warn", text);
    }
    if (msg.method === "Log.entryAdded") {
      const e = msg.params.entry;
      if ((e.url || "").startsWith("chrome-extension://")) return;
      if (e.level === "error" || e.level === "warning") {
        problem(`log.${e.source}.${e.level}`, e.text + (e.url ? " <" + e.url + ">" : ""));
      }
    }
  });

  await send(ws, "Runtime.enable");
  await send(ws, "Log.enable");
  await send(ws, "Page.enable");
  await send(ws, "Page.navigate", { url: PAGE_URL });
  // 等图标批量请求回来再统计：图标是批量取的，固定等 8 秒会拍到一半的状态
  // （上一版就误报过 53 张坏图，其实只是还没开始加载）。
  await evaluate(ws, `new Promise((done) => {
    const start = Date.now();
    const tick = () => {
      if ((window.__sisIconFlush || 0) > 0) return setTimeout(done, 800);
      if (Date.now() - start > 30000) return done();
      setTimeout(tick, 200);
    };
    tick();
  })`);

  const stats = await evaluate(ws, `(() => {
    const imgs = [...document.images];
    const broken = imgs.filter((i) => i.complete && i.naturalWidth === 0).map((i) => i.alt || i.src);
    const fonts = document.fonts ? document.fonts.size : 0;
    return {
      images: imgs.length,
      broken,
      title: document.title,
      navItems: document.querySelectorAll(".nav a, nav a").length,
      fonts,
    };
  })()`);

  if (stats.title === "") problem("页面", "document.title 为空");
  if (stats.navItems === 0) problem("页面", "没有渲染出导航项");
  for (const b of stats.broken) problem("坏图", b);

  if (problems.length === 0) {
    console.log(`✓ 页面干净：${stats.images} 张图片全部加载，无控制台错误、无异常、无 CSP 拦截`);
    ws.close();
    process.exit(0);
  }
  for (const p of problems) console.log("✗ " + p);
  ws.close();
  process.exit(1);
})();
