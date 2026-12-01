import { directions, INK, MOSS } from "./brand.mjs";
import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const out = dirname(fileURLToPath(import.meta.url));
const PAPER = "#F4EFE6";
const PANEL = "#FBF8F1";
const DARK = "#16140F";
const DARK_INK = "#ECE7DC";

const svg = (body, label = "") =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128" role="img" aria-label="${label}">${body}</svg>`;

const byId = (id) => directions.find((d) => d.id === id);

// 暗底必须把铁墨换成亮色：深色块放在深色底上等于隐形（这个错已经犯过一次）。
const recolor = (body, dark) =>
  dark ? body.replace(/fill="#1C1B17"/g, `fill="${DARK_INK}"`) : body;

const cell = (d, dark = false) => `
  <figure>
    <div class="big${dark ? " dark" : ""}">${svg(recolor(d.body, dark), d.name)}</div>
    <figcaption><span class="n">${d.name}</span></figcaption>
    <p class="note">${d.note}</p>
    <div class="ladder">
      <div class="sm">${svg(d.body, d.name)}</div>
      <div class="sm" style="width:34px;height:34px">${svg(d.body, d.name)}</div>
      <div class="sm" style="width:22px;height:22px">${svg(d.body, d.name)}</div>
      <div class="sm" style="width:16px;height:16px">${svg(d.body, d.name)}</div>
    </div>
  </figure>`;

// 字标锁定：标记高度 ≈ 字标 x 高度的 1.2 倍
const lockup = (d, dark = false) => {
  const fg = dark ? DARK_INK : INK;
  return `
  <div class="lock${dark ? " dark" : ""}">
    <div class="mk">${svg(d.body.replace(/fill="#1C1B17"/g, `fill="${fg}"`), d.name)}</div>
    <div class="wm">Swift<span>Install</span></div>
  </div>`;
};

const chosen = byId("c5-bookmark-cut");
const brush = byId("c4-brush");

const html = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<title>SwiftInstall · 品牌标志</title><style>
  :root{--paper:${PAPER};--ink:${INK};--moss:${MOSS};--line:#DDD6C7;--panel:${PANEL}}
  *{box-sizing:border-box}
  body{margin:0;padding:52px 56px 44px;background:var(--paper);color:var(--ink);
       font-family:"Iowan Old Style","New York",Palatino,"Songti SC",Georgia,serif}
  header{display:flex;align-items:flex-end;justify-content:space-between;
         border-bottom:1px solid var(--ink);padding-bottom:14px;margin-bottom:34px}
  h1{margin:0;font-size:30px;font-weight:600}
  header .meta{font-family:ui-monospace,Menlo,monospace;font-size:10.5px;color:#6E6B60;
               letter-spacing:.06em;text-transform:uppercase;text-align:right;line-height:1.7}
  h2{font-size:11.5px;font-family:ui-monospace,Menlo,monospace;font-weight:500;letter-spacing:.15em;
     text-transform:uppercase;color:#6E6B60;margin:44px 0 18px;
     border-top:1px solid var(--line);padding-top:20px}
  .grid{display:grid;grid-template-columns:repeat(5,1fr);gap:26px}
  figure{margin:0}
  .big{border:1px solid var(--line);border-radius:3px;background:var(--panel);
       display:grid;place-items:center;height:210px}
  .big.dark{background:${DARK};border-color:#2E2A20}
  .big svg{width:150px;height:150px}
  figcaption{margin-top:9px}
  .n{font-size:14px;font-weight:600}
  .note{margin:5px 0 10px;font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif;
        font-size:11px;line-height:1.7;color:#6E6B60}
  .ladder{display:flex;gap:8px;align-items:flex-end}
  .sm{display:grid;place-items:center;background:var(--panel);border:1px solid var(--line);
      border-radius:2px;padding:4px;width:48px;height:48px}
  .sm svg{width:100%;height:100%}
  .lockups{display:grid;grid-template-columns:1.35fr 1fr;gap:22px}
  .lock{display:flex;align-items:center;gap:18px;padding:26px 30px;border:1px solid var(--line);
        border-radius:3px;background:var(--panel)}
  .lock.dark{background:${DARK};border-color:#2E2A20;color:${DARK_INK}}
  .lock .mk{width:52px;height:52px;flex:0 0 auto}
  .lock .mk svg{width:100%;height:100%}
  .lock .wm{font-size:30px;letter-spacing:-.012em;line-height:1}
  .lock .wm span{font-style:italic;color:${MOSS}}
  .lock.dark .wm span{color:#8FB89B}
</style></head><body>
  <header>
    <h1>SwiftInstall</h1>
    <div class="meta">品牌标志 · 四个完整对象<br>概念：安装 + 推荐 · 省去麻烦</div>
  </header>

  <h2>候选（单色 · 全尺寸梯度）</h2>
  <div class="grid">
    ${cell(chosen)}
    ${cell(chosen, true)}
    ${cell(byId("c1-bookmark"))}
    ${cell(byId("c3-dogear"))}
    ${cell(brush)}
  </div>

  <h2>与字标的锁定</h2>
  <div class="lockups">
    ${lockup(chosen)}
    ${lockup(chosen, true)}
  </div>

  <h2>为什么是"保留一枚"，不是"画一个动作"</h2>
  <p class="note" style="font-size:12px;max-width:900px">
    安装这件事画出来就俗了（箭头入槽、方块落托盘）。推荐这件事的真实含义是：<b>我们替你看过一堆，只留这一处</b>。
    书签正是这个意思的实物——它不解释动作，它是动作之后留下的结果。
    手工切口（左上切方、缺口两爪不等长）是它不属于任何图标库的那一点。
  </p>
</body></html>`;

writeFileSync(join(out, "_brand.html"), html, "utf8");
console.log("final sheet with", directions.length, "candidates");
