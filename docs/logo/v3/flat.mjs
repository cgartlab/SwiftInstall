// SwiftInstall 应用图标 · 零渐变材质
//
// 用户否掉了渐变（"太丑"）。这一轮彻底不用渐变：tile 是纯色，材质只体现在边缘。
// 几何仍然一字未动（沿用 polish3 的 Q1 参数）。
//
// 四个版本，都只动「边缘」这一件事：
//   F1 纯色      —— 什么都不加（已批准那版）
//   F2 内亮边    —— 全周 1 道白色内描边
//   F3 上亮下暗  —— 上半内亮 + 下半内暗，模拟玻璃断面
//   F4 变宽边光  —— 内亮边在右下更厚、左上更薄，靠裁切实现（无渐变）
//
// 生成：node docs/logo/v3/flat.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024, C = S / 2;
const MOSS = "#2F5D46", PAPER = "#F4EFE6";

/* ---------- 几何（与 polish3 完全一致） ---------- */

function superellipse(r, n, steps = 720) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const t = (i / steps) * Math.PI * 2;
    const c = Math.cos(t), s = Math.sin(t);
    pts.push([C + r * Math.sign(c) * Math.pow(Math.abs(c), 2 / n),
              C + r * Math.sign(s) * Math.pow(Math.abs(s), 2 / n)]);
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
  for (let i = 0; i < steps; i++) { const th = (i / steps) * Math.PI * 2; pts.push([C + r * Math.cos(th), C + r * Math.sin(th)]); }
  return pts;
}
function closedPath(pts) {
  const n = pts.length, P = (i) => pts[((i % n) + n) % n];
  let d = `M ${P(0)[0].toFixed(2)} ${P(0)[1].toFixed(2)} `;
  for (let i = 0; i < n; i++) {
    const p0 = P(i - 1), p1 = P(i), p2 = P(i + 1), p3 = P(i + 2);
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    d += `C ${c1[0].toFixed(2)} ${c1[1].toFixed(2)} ${c2[0].toFixed(2)} ${c2[1].toFixed(2)} ${p2[0].toFixed(2)} ${p2[1].toFixed(2)} `;
  }
  return d + "Z";
}

const GEO = { teeth: 8, tipDuty: 0.56, transition: 0.17, rTip: 310, depth: 0.76, hole: 94, tileR: 470 };
const TILE = closedPath(superellipse(GEO.tileR, 5));
const GEAR = (() => {
  const rRoot = GEO.rTip * GEO.depth;
  return closedPath(gearPoints(rRoot, GEO.rTip, GEO.teeth, GEO.tipDuty, GEO.transition)) +
         closedPath(circlePoints(GEO.hole).slice().reverse());
})();

/* ---------- 四个零渐变版本 ---------- */

const VARIANTS = [
  {
    id: "F1",
    name: "纯色",
    note: "什么都不加。最干净，16px 也最锐。",
    body: () => "",
  },
  {
    id: "F2",
    name: "内亮边",
    note: "全周一道 1.6% 的白色内描边，像玻璃断面。",
    body: () => `<path d="${TILE}" fill="none" stroke="#FFFFFF" stroke-opacity="0.26" stroke-width="16"/>`,
  },
  {
    id: "F3",
    name: "上亮下暗",
    note: "上半白边、下半黑边。断面感最强，仍无渐变。",
    body: () => `
      <g clip-path="url(#clipTop)"><path d="${TILE}" fill="none" stroke="#FFFFFF" stroke-opacity="0.30" stroke-width="18"/></g>
      <g clip-path="url(#clipBottom)"><path d="${TILE}" fill="none" stroke="#000000" stroke-opacity="0.18" stroke-width="18"/></g>`,
  },
  {
    id: "F4",
    name: "变宽边光",
    note: "右下边更厚、左上更薄——模拟光从一侧打在断面。靠裁切做，不用渐变。",
    body: () => `
      <path d="${TILE}" fill="none" stroke="#FFFFFF" stroke-opacity="0.20" stroke-width="12"/>
      <g clip-path="url(#clipBR)"><path d="${TILE}" fill="none" stroke="#FFFFFF" stroke-opacity="0.30" stroke-width="34"/></g>`,
  },
];

const DEFS = `
  <defs>
    <clipPath id="clipTile"><path d="${TILE}"/></clipPath>
    <clipPath id="clipTop"><rect width="${S}" height="${C}"/></clipPath>
    <clipPath id="clipBottom"><rect y="${C}" width="${S}" height="${C}"/></clipPath>
    <clipPath id="clipBR"><rect x="${C * 0.55}" y="${C * 0.55}" width="${S}" height="${S}"/></clipPath>
  </defs>`;

function icon(v) {
  return `${DEFS}
  <g clip-path="url(#clipTile)">
    <rect width="${S}" height="${S}" fill="${MOSS}"/>
    ${v.body()}
  </g>
  <path d="${GEAR}" fill="${PAPER}" fill-rule="nonzero"/>`;
}

for (const v of VARIANTS) {
  writeFileSync(join(HERE, `flat-${v.id}.svg`),
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">${icon(v)}</svg>`, "utf8");
}

/* ---------- 对比图（含深色底） ---------- */

const cards = VARIANTS.map((v) => {
  const mini = (px) => `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${icon(v)}</svg>`;
  return `<div class="cell">
    <div class="big">${mini(220)}</div>
    <div class="row">${mini(64)}${mini(32)}${mini(16)}</div>
    <div class="dark">${mini(48)}${mini(32)}</div>
    <div class="cap"><b>${v.id}</b> ${v.name}</div>
    <div class="note">${v.note}</div>
  </div>`;
}).join("");

writeFileSync(join(HERE, "flat.html"), `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:#F4EFE6; font-family:-apple-system,"PingFang SC",sans-serif; color:#1C1B17; }
  h1 { font-size:16px; margin:0 0 4px; font-weight:600; }
  p.sub { font-size:12.5px; color:#6E6B60; margin:0 0 18px; }
  .grid { display:grid; grid-template-columns:repeat(4, 1fr); gap:18px; }
  .cell { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:14px; text-align:center; }
  .big { display:flex; justify-content:center; padding:4px 0 10px; }
  .row { display:flex; justify-content:center; align-items:flex-end; gap:13px; padding-bottom:8px; }
  .dark { display:flex; justify-content:center; align-items:flex-end; gap:12px; padding:9px 0; margin:0 6px 8px; background:#202020; border-radius:7px; }
  .cap { font-size:12.5px; border-top:1px solid #E8E2D5; padding-top:9px; }
  .cap b { color:#7C7468; letter-spacing:.06em; margin-right:6px; }
  .note { font-size:11.5px; color:#6E6B60; margin-top:3px; line-height:1.5; }
</style></head><body>
<h1>零渐变材质 · 四个版本</h1>
<p class="sub">tile 是纯色，材质只体现在边缘。中排 64/32/16px，深灰块里是 48/32px。</p>
<div class="grid">${cards}</div>
</body></html>`, "utf8");

/* ---------- 16px 像素检验 ---------- */

const zoomCards = VARIANTS.map((v) => {
  const cell = (px) => `<div class="zc">
      <div class="frame" style="width:${px * 7}px;height:${px * 7}px">
        <img src="flat-${v.id}.svg" width="${px}" height="${px}" alt="" style="transform:scale(7);transform-origin:top left">
      </div><span class="px">${px}px</span></div>`;
  return `<section class="zcard"><h3>${v.id} · ${v.name}</h3><div class="zrow">${cell(16)}${cell(32)}</div></section>`;
}).join("");

writeFileSync(join(HERE, "flat-zoom.html"), `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:24px; background:#F4EFE6; font-family:-apple-system,"PingFang SC",sans-serif; color:#1C1B17; }
  .grid { display:grid; grid-template-columns:repeat(4, 1fr); gap:18px; }
  .zcard { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:14px 16px 16px; }
  h3 { font-size:13px; margin:0 0 11px; font-weight:600; }
  .zrow { display:flex; gap:20px; align-items:flex-end; }
  .zc { display:flex; flex-direction:column; align-items:center; gap:6px; }
  .frame { display:flex; overflow:hidden; }
  .frame img { image-rendering: pixelated; }
  .px { font-size:10.5px; color:#7C7468; }
</style></head><body><div class="grid">${zoomCards}</div></body></html>`, "utf8");

console.log("已生成 flat-F1..F4.svg、flat.html、flat-zoom.html");
