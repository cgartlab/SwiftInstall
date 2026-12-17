// SwiftInstall 应用图标 · 8 齿打磨
//
// 已定：梯形齿 · 8 齿 · 深色方圆底 + 白色齿轮。
// 这一轮扫四个变量，看哪个组合最「正」：
//   tipDuty    齿顶占一个齿周期的比例（齿顶宽度）
//   transition 齿腹过渡长度（越长越柔和，越短越机械）
//   rTip/hole  齿轮与方块的配比、轴孔大小
//   rot        整体旋转角（8 齿时 22.5° 让「谷」正对上方）
//
// 齿形始终 C² 连续（smootherstep 过渡），无尖角。
//
// 生成：node docs/logo/v3/polish.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024;
const C = S / 2;
const INK = "#1C1B17";
const PAPER = "#F4EFE6";
const TILE_R = 470;
const TILE_N = 5;

/* ---------- 基元 ---------- */

function rotate(pts, deg) {
  const a = (deg * Math.PI) / 180;
  const cos = Math.cos(a), sin = Math.sin(a);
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

function smootherstep(x) {
  return x * x * x * (x * (x * 6 - 15) + 10);
}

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

/* ---------- 候选 ---------- */

const BASE = { teeth: 8, tipDuty: 0.5, transition: 0.19, rTip: 292, depth: 0.76, hole: 88, rot: 0 };

const CANDIDATES = [
  { id: "P1", label: "基准", note: "上一轮定下的参数", p: {} },
  { id: "P2", label: "齿顶更宽", note: "齿顶 56%，齿更敦实，16px 更抓得住", p: { tipDuty: 0.56, transition: 0.17 } },
  { id: "P3", label: "齿顶更窄", note: "齿顶 44%，更清瘦、更像工业齿轮", p: { tipDuty: 0.44, transition: 0.21 } },
  { id: "P4", label: "齿轮更大", note: "齿顶 310，占方块更多，重量更足", p: { rTip: 310, hole: 94 } },
  { id: "P5", label: "齿轮更小", note: "齿顶 272，留白更多，更轻", p: { rTip: 272, hole: 82 } },
  { id: "P6", label: "转 22.5°", note: "谷正对上方，8 齿的重心更稳", p: { rot: 22.5 } },
];

function buildIcon(c) {
  const q = { ...BASE, ...c.p };
  const rRoot = q.rTip * q.depth;
  let gear = gearPoints(rRoot, q.rTip, q.teeth, q.tipDuty, q.transition);
  if (q.rot) gear = rotate(gear, q.rot);
  let hole = circlePoints(q.hole);
  if (q.rot) hole = rotate(hole, q.rot);
  const tile = closedPath(superellipse(TILE_R, TILE_N));
  return `<path d="${tile}" fill="${INK}"/><path d="${closedPath(gear)}${closedPath(hole.slice().reverse())}" fill="${PAPER}" fill-rule="nonzero"/>`;
}

for (const c of CANDIDATES) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">${buildIcon(c)}</svg>`;
  writeFileSync(join(HERE, `polish-${c.id}.svg`), svg, "utf8");
}

/* ---------- 对比图 ---------- */

const cards = CANDIDATES.map((c) => {
  const icon = (px) => `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${buildIcon(c)}</svg>`;
  return `<div class="cell">
    <div class="big">${icon(176)}</div>
    <div class="row">${icon(64)}${icon(32)}${icon(16)}</div>
    <div class="cap"><b>${c.id}</b> ${c.label}</div>
    <div class="note">${c.note}</div>
  </div>`;
}).join("\n");

const html = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  h1 { font-size:16px; margin:0 0 4px; font-weight:600; }
  p.sub { font-size:12.5px; color:#6E6B60; margin:0 0 18px; }
  .grid { display:grid; grid-template-columns:repeat(3, 1fr); gap:20px; }
  .cell { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:14px; text-align:center; }
  .big { display:flex; justify-content:center; padding:4px 0 10px; }
  .row { display:flex; justify-content:center; align-items:flex-end; gap:14px; padding-bottom:10px; border-bottom:1px solid #E8E2D5; }
  .cap { font-size:12.5px; margin-top:9px; }
  .cap b { color:#7C7468; letter-spacing:.06em; margin-right:6px; }
  .note { font-size:11.5px; color:#6E6B60; margin-top:3px; }
</style></head><body>
<h1>8 齿 · 打磨候选</h1>
<p class="sub">六个变体只差参数：齿顶宽度、过渡长度、齿轮配比、旋转角。下面一排是 64 / 32 / 16px。</p>
<div class="grid">${cards}</div>
</body></html>`;
writeFileSync(join(HERE, "polish.html"), html, "utf8");

/* ---------- 16px 像素检验 ---------- */

const zoomCards = CANDIDATES.map((c) => {
  const cell = (px) => `<div class="zc">
      <div class="frame" style="width:${px * 7}px;height:${px * 7}px">
        <img src="polish-${c.id}.svg" width="${px}" height="${px}" alt="" style="transform:scale(7);transform-origin:top left">
      </div><span class="px">${px}px</span></div>`;
  return `<section class="zcard"><h3>${c.id} · ${c.label}</h3><div class="zrow">${cell(16)}${cell(32)}</div></section>`;
}).join("\n");

const zoom = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:24px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:grid; grid-template-columns:repeat(3, 1fr); gap:18px; }
  .zcard { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:14px 16px 16px; }
  h3 { font-size:13px; margin:0 0 11px; font-weight:600; }
  .zrow { display:flex; gap:20px; align-items:flex-end; }
  .zc { display:flex; flex-direction:column; align-items:center; gap:6px; }
  .frame { display:flex; overflow:hidden; }
  .frame img { image-rendering: pixelated; }
  .px { font-size:10.5px; color:#7C7468; }
</style></head><body><div class="grid">${zoomCards}</div></body></html>`;
writeFileSync(join(HERE, "polish-zoom.html"), zoom, "utf8");

console.log("已生成 6 个打磨候选 + polish.html + polish-zoom.html");
