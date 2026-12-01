// 中文可读性校验：软件名、一句话用途、详情面板、预设默认名。
//
// 静态检查证明不了界面上到底渲染了什么——这个脚本在真实 Edge 里读 DOM 文本。
// 用法见 test/browser/README.md。
import http from "node:http";

const CDP = process.env.CDP_PORT || "9333";
const PAGE = process.env.PAGE_URL || "http://127.0.0.1:8893/";

const get = (path) =>
  new Promise((res, rej) => {
    http
      .get({ host: "127.0.0.1", port: CDP, path }, (r) => {
        let d = "";
        r.on("data", (c) => (d += c));
        r.on("end", () => res(JSON.parse(d)));
      })
      .on("error", rej);
  });

const targets = await get("/json/list");
const page = targets.find((t) => t.type === "page" && t.url.includes(PAGE.replace(/\/$/, "")));
if (!page) {
  console.error("找不到页面，现有 target:", targets.map((t) => t.url));
  process.exit(1);
}

const ws = new WebSocket(page.webSocketDebuggerUrl);
let id = 0;
const pending = new Map();
ws.addEventListener("message", (ev) => {
  const m = JSON.parse(ev.data);
  if (m.id && pending.has(m.id)) {
    pending.get(m.id)(m);
    pending.delete(m.id);
  }
});
await new Promise((r) => ws.addEventListener("open", r));

const send = (method, params = {}) =>
  new Promise((resolve) => {
    const mid = ++id;
    pending.set(mid, resolve);
    ws.send(JSON.stringify({ id: mid, method, params }));
  });

const evaluate = async (expr) => {
  const r = await send("Runtime.evaluate", {
    expression: expr,
    awaitPromise: true,
    returnByValue: true,
  });
  if (r.result?.exceptionDetails) {
    throw new Error(r.result.exceptionDetails.exception?.description || "JS 异常");
  }
  return r.result?.result?.value;
};

const results = [];
const check = (name, ok, detail = "") => results.push({ name, ok, detail });

await send("Runtime.enable");
// 等首屏数据到位
for (let i = 0; i < 40; i++) {
  const ready = await evaluate(`document.querySelectorAll(".row").length`);
  if (ready > 0) break;
  await new Promise((r) => setTimeout(r, 250));
}

// 1. 行内显示中文名 + 用途，而不是包管理器 ID
const firstRows = await evaluate(`
  Array.from(document.querySelectorAll(".row")).slice(0, 4).map((r) => ({
    name: r.querySelector(".pkg-name")?.textContent || "",
    purpose: r.querySelector(".pkg-purpose")?.textContent || "",
    id: r.dataset.id || "",
  }))
`);
check(
  "行内显示软件名而非 ID",
  firstRows.length > 0 && firstRows.every((r) => r.name && r.name !== r.id),
  JSON.stringify(firstRows[0] || {})
);
check(
  "绝大多数行带中文用途",
  firstRows.filter((r) => r.purpose).length >= Math.min(3, firstRows.length),
  firstRows.map((r) => `${r.name}:${r.purpose ? "有" : "无"}`).join(" / ")
);

// 2. 点开一行能拿到实时详情
await evaluate(`document.querySelectorAll(".row")[0].click()`);
let detail = null;
for (let i = 0; i < 40; i++) {
  detail = await evaluate(`
    (() => {
      const d = document.querySelector(".row-wrap.open .detail");
      if (!d) return null;
      return {
        loading: d.classList.contains("loading"),
        text: d.textContent || "",
        meta: Array.from(d.querySelectorAll(".dm")).map((m) => m.textContent),
        purpose: d.querySelector(".detail-purpose")?.textContent || "",
      };
    })()
  `);
  if (detail && !detail.loading) break;
  await new Promise((r) => setTimeout(r, 250));
}
check(
  "详情面板不再出现「无法获取详情」",
  !!detail && !detail.text.includes("无法获取详情"),
  (detail?.text || "").slice(0, 80)
);
check(
  "详情面板不出现 Unknown / 未知 这类占位词",
  !!detail && !/Unknown|未知|N\/A/i.test((detail.meta || []).join(" ")),
  (detail?.meta || []).join(" | ")
);

// 有真实版本的包必须把版本显示出来（git 的 winget 元数据是完整的）
await evaluate(`
  (() => {
    const rows = Array.from(document.querySelectorAll(".row"));
    const git = rows.find((r) => /^git\.git$/i.test(r.dataset.id));
    if (git) git.click();
    return !!git;
  })()
`);
let gitDetail = null;
for (let i = 0; i < 40; i++) {
  gitDetail = await evaluate(`
    (() => {
      const open = Array.from(document.querySelectorAll(".row-wrap.open"));
      const w = open[open.length - 1];
      const d = w && w.querySelector(".detail");
      if (!d || d.classList.contains("loading")) return null;
      return { meta: Array.from(d.querySelectorAll(".dm")).map((m) => m.textContent), text: d.textContent };
    })()
  `);
  if (gitDetail) break;
  await new Promise((r) => setTimeout(r, 250));
}
check(
  "有版本的软件会显示版本号",
  !!gitDetail && gitDetail.meta.some((m) => /版本/.test(m) && /\d/.test(m)),
  (gitDetail?.meta || []).join(" | ")
);

// 3. 保存预设默认给中文名
const presetDefault = await evaluate(`
  (() => {
    document.getElementById("presetSave").click();
    const v = document.getElementById("saveName").value;
    document.getElementById("saveCancel").click();
    return v;
  })()
`);
check("另存为预设默认填中文名", /[\u4e00-\u9fff]/.test(presetDefault || ""), presetDefault || "(空)");

for (const r of results) console.log(`${r.ok ? "✓" : "✗"} ${r.name}${r.detail ? " — " + r.detail : ""}`);
ws.close();
process.exit(results.every((r) => r.ok) ? 0 : 1);
