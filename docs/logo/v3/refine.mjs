// SwiftInstall 标志 · G3 单齿轮的细化
//
// 方向已定（单齿轮）。这一步只调三个参数，找出「读起来像齿轮、16px 还不糊」的那一组：
//   teeth     齿数（少 = 小尺寸更清楚；多 = 更像齿轮）
//   sharpness 齿顶平坦度 p（越大齿顶越平、齿腹越陡，越像工业齿轮；越小越像花/星）
//   depth     齿深（齿顶与齿根之比）
//
// 齿形仍是 C∞ 连续：r(θ) = rRoot + (rTip-rRoot)·(0.5+0.5cos(Nθ))^p
//
// 生成：node docs/logo/v3/refine.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const SIZE = 1024;
const C = SIZE / 2;
const INK = "#1C1B17";
const PAPER = "#F4EFE6";

function gearPoints(rRoot, rTip, teeth, sharpness, steps = 1440) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const th = (i / steps) * Math.PI * 2;
    const bump = Math.pow(0.5 + 0.5 * Math.cos(teeth * th), sharpness);
    const r = rRoot + (rTip - rRoot) * bump;
    pts.push([C + r * Math.cos(th), C + r * Math.sin(th)]);
  }
  return pts;
}

// 梯形齿：齿顶与齿根都是平的，转角用 smootherstep 过渡。
// smootherstep(x) = x³(6x²−15x+10) 在两端一二阶导都为零 → 仍是 C² 连续，
// 没有尖角，但形体读起来是「机械齿轮」而不是「星形」。
function smootherstep(x) {
  return x * x * x * (x * (x * 6 - 15) + 10);
}

function gearPointsTrapezoid(rRoot, rTip, teeth, tipDuty, transition, steps = 1440) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const th = (i / steps) * Math.PI * 2;
    let p = ((teeth * th) / (Math.PI * 2)) % 1; // 每齿的相位
    if (p < 0) p += 1;
    const half = tipDuty / 2;
    let s; // 0 = 齿根, 1 = 齿顶
    if (p <= half || p >= 1 - half) {
      s = 1;
    } else if (p <= half + transition) {
      s = 1 - smootherstep((p - half) / transition);
    } else if (p >= 1 - half - transition) {
      s = smootherstep((p - (1 - half - transition)) / transition);
    } else {
      s = 0;
    }
    const r = rRoot + (rTip - rRoot) * s;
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

// 齿深 = 1 - depth；depth 0.74 表示齿根半径是齿顶的 74%
const CANDIDATES = [
  { id: "R1", kind: "cos", teeth: 7, p: 4, depth: 0.74, label: "7 齿 · 凸齿 p4" },
  { id: "R2", kind: "cos", teeth: 8, p: 4, depth: 0.74, label: "8 齿 · 凸齿 p4" },
  { id: "R3", kind: "cos", teeth: 9, p: 6, depth: 0.76, label: "9 齿 · 凸齿 p6" },
  { id: "R4", kind: "cos", teeth: 8, p: 6, depth: 0.76, label: "8 齿 · 凸齿 p6" },
  { id: "R7", kind: "trap", teeth: 8, tipDuty: 0.5, transition: 0.19, depth: 0.76, label: "8 齿 · 梯形齿" },
  { id: "R8", kind: "trap", teeth: 9, tipDuty: 0.46, transition: 0.17, depth: 0.77, label: "9 齿 · 梯形齿" },
];

const R_TIP = 420;
const R_HOLE = 132;

function build(c) {
  const rRoot = R_TIP * c.depth;
  const pts =
    c.kind === "trap"
      ? gearPointsTrapezoid(rRoot, R_TIP, c.teeth, c.tipDuty, c.transition)
      : gearPoints(rRoot, R_TIP, c.teeth, c.p);
  return closedPath(pts) + closedPath(circlePoints(R_HOLE).reverse());
}

for (const c of CANDIDATES) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${SIZE} ${SIZE}" width="${SIZE}" height="${SIZE}">
<path d="${build(c)}" fill="${INK}" fill-rule="nonzero"/></svg>`;
  writeFileSync(join(HERE, `refine-${c.id}.svg`), svg, "utf8");
}

const icon = (c, px) =>
  `<svg viewBox="0 0 ${SIZE} ${SIZE}" width="${px}" height="${px}"><path d="${build(c)}" fill="${INK}" fill-rule="nonzero"/></svg>`;

const cards = CANDIDATES.map(
  (c) => `<div class="cell">
    <div class="big">${icon(c, 190)}</div>
    <div class="row">${icon(c, 64)}${icon(c, 32)}${icon(c, 16)}</div>
    <div class="cap"><b>${c.id}</b> ${c.label}</div>
  </div>`
).join("\n");

const html = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:28px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:grid; grid-template-columns:repeat(3, 1fr); gap:22px; }
  .cell { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:16px; text-align:center; }
  .big { display:flex; justify-content:center; padding:6px 0 10px; }
  .row { display:flex; justify-content:center; align-items:flex-end; gap:14px; padding-bottom:12px; border-bottom:1px solid #E8E2D5; }
  .cap { font-size:12px; color:#4A4740; margin-top:10px; }
  .cap b { color:#7C7468; letter-spacing:.06em; margin-right:6px; }
</style></head><body><div class="grid">${cards}</div></body></html>`;
writeFileSync(join(HERE, "refine.html"), html, "utf8");

const zoomCards = CANDIDATES.map((c) => {
  const cell = (px) => `<div class="zc"><div class="frame" style="width:${px * 7}px;height:${px * 7}px">
    <img src="refine-${c.id}.svg" width="${px}" height="${px}" alt="" style="transform:scale(7);transform-origin:top left">
  </div><span class="px">${px}px</span></div>`;
  return `<section class="zcard"><h3>${c.id} · ${c.label}</h3><div class="zrow">${cell(16)}${cell(32)}</div></section>`;
}).join("\n");

const zoom = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:grid; grid-template-columns:repeat(3, 1fr); gap:20px; }
  .zcard { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:16px 18px 18px; }
  h3 { font-size:13.5px; margin:0 0 12px; font-weight:600; }
  .zrow { display:flex; gap:22px; align-items:flex-end; }
  .zc { display:flex; flex-direction:column; align-items:center; gap:7px; }
  .frame { display:flex; overflow:hidden; background:${PAPER}; }
  .frame img { image-rendering: pixelated; }
  .px { font-size:10.5px; color:#7C7468; }
</style></head><body><div class="grid">${zoomCards}</div></body></html>`;
writeFileSync(join(HERE, "refine-zoom.html"), zoom, "utf8");

console.log("已生成 6 个细化候选 + refine.html + refine-zoom.html");
