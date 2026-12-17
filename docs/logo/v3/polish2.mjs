// SwiftInstall 应用图标 · 8 齿第二轮打磨
//
// 上一轮结论：齿轮要更大（P4）、齿顶要更宽（P2）。这一轮把它们合并，再定三个细节：
//   轴孔大小 / 整体旋转 / 方块边距（全出血 vs 留白）
// 另外放进真实上下文（任务栏、桌面快捷方式）检验，而不是只看孤立图标。
//
// 生成：node docs/logo/v3/polish2.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024;
const C = S / 2;
const INK = "#1C1B17";
const PAPER = "#F4EFE6";

/* ---------- 基元 ---------- */

function rotate(pts, deg) {
  if (!deg) return pts;
  const a = (deg * Math.PI) / 180, cos = Math.cos(a), sin = Math.sin(a);
  return pts.map(([x, y]) => {
    const dx = x - C, dy = y - C;
    return [C + dx * cos - dy * sin, C + dx * sin + dy * cos];
  });
}

function superellipse(r, n, steps = 720) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const t = (i / steps) * Math.PI * 2;
    const c = Math.cos(t), s = Math.sin(t);
    pts.push([
      C + r * Math.sign(c) * Math.pow(Math.abs(c), 2 / n),
      C + r * Math.sign(s) * Math.pow(Math.abs(s), 2 / n),
    ]);
  }
  return pts;
}

function smootherstep(x) { return x * x * x * (x * (x * 6 - 15) + 10); }

function gearPoints(rRoot, rTip, teeth, tipDuty, transition, steps = 1440) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const th = (i / steps) * Math.PI * 2;
    let p = ((teeth * th) / (Math.PI * 2)) % 1;
    if (p < 0) p += 1;
    const half = tipDuty / 2;
    let k;
    if (p <= half || p >= 1 - half) k = 1;
    else if (p <= half + transition) k = 1 - smootherstep((p - half) / transition);
    else if (p >= 1 - half - transition) k = smootherstep((p - (1 - half - transition)) / transition);
    else k = 0;
    const r = rRoot + (rTip - rRoot) * k;
    pts.push([C + r * Math.cos(th), C + r * Math.sin(th)]);
  }
  return pts;
}

function circlePoints(r, steps = 480) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const th = (i / steps) * Math.PI * 2;
    pts.push([C + r * Math.cos(th), C + r * Math.sin(th)]);
  }
  return pts;
}

function closedPath(pts) {
  const n = pts.length;
  const P = (i) => pts[((i % n) + n) % n];
  let d = `M ${P(0)[0].toFixed(2)} ${P(0)[1].toFixed(2)} `;
  for (let i = 0; i < n; i++) {
    const p0 = P(i - 1), p1 = P(i), p2 = P(i + 1), p3 = P(i + 2);
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    d += `C ${c1[0].toFixed(2)} ${c1[1].toFixed(2)} ${c2[0].toFixed(2)} ${c2[1].toFixed(2)} ${p2[0].toFixed(2)} ${p2[1].toFixed(2)} `;
  }
  return d + "Z";
}

/* ---------- 候选（都基于「大齿轮 + 宽齿顶」） ---------- */

const BASE = {
  teeth: 8, tipDuty: 0.56, transition: 0.17, rTip: 310, depth: 0.76, hole: 94,
  rot: 0, tileR: 470,
};

const CANDIDATES = [
  { id: "Q1", label: "合并基准", note: "大齿轮 310 + 齿顶 56% + 全出血方块", p: {} },
  { id: "Q2", label: "轴孔更大", note: "轴孔 104，齿轮环更细、更像真齿轮", p: { hole: 104 } },
  { id: "Q3", label: "转 22.5°", note: "谷正对上方，重心更稳", p: { rot: 22.5 } },
  { id: "Q4", label: "方块留白", note: "方块缩到 448，四周留 6% 边", p: { tileR: 448 } },
];

function buildIcon(c) {
  const q = { ...BASE, ...c.p };
  const rRoot = q.rTip * q.depth;
  const gear = rotate(gearPoints(rRoot, q.rTip, q.teeth, q.tipDuty, q.transition), q.rot);
  const hole = rotate(circlePoints(q.hole), q.rot);
  return (
    `<path d="${closedPath(superellipse(q.tileR, 5))}" fill="${INK}"/>` +
    `<path d="${closedPath(gear)}${closedPath(hole.slice().reverse())}" fill="${PAPER}" fill-rule="nonzero"/>`
  );
}

for (const c of CANDIDATES) {
  writeFileSync(
    join(HERE, `q-${c.id}.svg`),
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">${buildIcon(c)}</svg>`,
    "utf8"
  );
}

/* ---------- 候选对比 ---------- */

const cards = CANDIDATES.map((c) => {
  const icon = (px) => `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${buildIcon(c)}</svg>`;
  return `<div class="cell">
    <div class="big">${icon(200)}</div>
    <div class="row">${icon(64)}${icon(32)}${icon(16)}</div>
    <div class="cap"><b>${c.id}</b> ${c.label}</div>
    <div class="note">${c.note}</div>
  </div>`;
}).join("\n");

writeFileSync(join(HERE, "polish2.html"), `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  h1 { font-size:16px; margin:0 0 4px; font-weight:600; }
  p.sub { font-size:12.5px; color:#6E6B60; margin:0 0 18px; }
  .grid { display:grid; grid-template-columns:repeat(4, 1fr); gap:18px; }
  .cell { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:14px; text-align:center; }
  .big { display:flex; justify-content:center; padding:4px 0 10px; }
  .row { display:flex; justify-content:center; align-items:flex-end; gap:13px; padding-bottom:10px; border-bottom:1px solid #E8E2D5; }
  .cap { font-size:12.5px; margin-top:9px; }
  .cap b { color:#7C7468; letter-spacing:.06em; margin-right:6px; }
  .note { font-size:11.5px; color:#6E6B60; margin-top:3px; }
</style></head><body>
<h1>8 齿 · 第二轮（大齿轮 + 宽齿顶）</h1>
<p class="sub">四个变体只差轴孔、旋转、方块边距。下面一排是 64 / 32 / 16px。</p>
<div class="grid">${cards}</div>
</body></html>`, "utf8");

/* ---------- 真实上下文 ---------- */

const pick = CANDIDATES[0];
const iconSvg = (px) => `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${buildIcon(pick)}</svg>`;

const ctx = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:24px 26px 30px; background:${PAPER}; font-family:"Segoe UI",-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  h1 { font-size:15px; margin:0 0 16px; font-weight:600; }
  .lbl { font-size:11.5px; color:#6E6B60; margin:0 0 6px; }
  /* 任务栏 */
  .taskbar { display:flex; align-items:center; gap:4px; height:48px; padding:0 12px;
    background:#202020; border-radius:6px; margin-bottom:22px; }
  .tb { width:32px; height:32px; display:flex; align-items:center; justify-content:center; border-radius:4px; }
  .tb.on { background:rgba(255,255,255,.10); }
  .tb.ghost { background:#3a3a3a; }
  /* 桌面 */
  .desktop { position:relative; height:200px; border-radius:8px; overflow:hidden;
    background:linear-gradient(135deg,#1c2434 0%, #2d3a4d 55%, #3b3226 100%); margin-bottom:22px; }
  .shortcut { position:absolute; left:22px; top:18px; width:88px; text-align:center; }
  .shortcut .nm { margin-top:6px; font-size:12px; color:#fff; text-shadow:0 1px 2px rgba(0,0,0,.7); line-height:1.25; }
  /* 开始菜单 / 列表 */
  .list { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:8px; padding:8px; width:340px; }
  .item { display:flex; align-items:center; gap:10px; padding:6px 8px; border-radius:6px; }
  .item + .item { margin-top:2px; }
  .item:hover { background:#EFEADE; }
  .item .t { font-size:13px; }
  .item .s { font-size:11px; color:#6E6B60; }
</style></head><body>
<h1>放进真实上下文看（${pick.id} · ${pick.label}）</h1>

<p class="lbl">Windows 任务栏（32px，左：选中态 / 右：并排两个别家图标作参照）</p>
<div class="taskbar">
  <div class="tb on">${iconSvg(32)}</div>
  <div class="tb ghost"></div>
  <div class="tb ghost"></div>
  <div class="tb ghost"></div>
</div>

<p class="lbl">桌面快捷方式（48px + 文件名，深色壁纸）</p>
<div class="desktop">
  <div class="shortcut">${iconSvg(48)}<div class="nm">SwiftInstall</div></div>
</div>

<p class="lbl">开始菜单 / 程序列表（24px 小图标）</p>
<div class="list">
  <div class="item">${iconSvg(24)}<div><div class="t">SwiftInstall</div><div class="s">批量安装 · 环境体检</div></div></div>
  <div class="item">${iconSvg(24)}<div><div class="t">SwiftInstall（快捷方式）</div><div class="s">桌面</div></div></div>
</div>
</body></html>`;
writeFileSync(join(HERE, "context.html"), ctx, "utf8");

console.log("已生成 q-Q1..Q4.svg、polish2.html、context.html");
