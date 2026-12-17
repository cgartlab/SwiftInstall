// SwiftInstall 应用图标 · 液态玻璃材质（几何不动）
//
// 硬纪律：tile 与齿轮的轮廓一律沿用 polish3 的 Q1 参数，一个像素不改。
// 只换「材质」——即在 tile 的 clip 内部叠层，并在齿轮上做轻微的高光/投影。
//
// 参考实现（Apple Liquid Glass 的 Web 复刻）：
//   玻璃层 = backdrop-filter 模糊 + SVG feDisplacementMap 位移（折射）
//   feTurbulence(fractalNoise) → feGaussianBlur → feDisplacementMap
//   specular = inset 1px 1px 0 高光 + inset 0 0 5px 高光
// 图标是栅格（.ico），没有背景可折射，所以把上面三层「烘焙」进图里：
//   ① 竖向明暗渐变（玻璃厚度）② 位移滤镜扭曲的斜向高光（液态）
//   ③ 内描边高光 + 底部内阴影（specular / 体积）
//
// 生成：node docs/logo/v3/material.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024, C = S / 2;
const MOSS = "#2F5D46", PAPER = "#F4EFE6";
const MOSS_HI = "#4A8563", MOSS_LO = "#1E3F2E";

/* ---------- 几何：与 polish3 完全一致，勿改 ---------- */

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

/* ---------- 液态玻璃滤镜（位移折射） ---------- */

// 与 purecss.com / cssscript 的实现同构：噪声 → 柔化 → 位移
const LIQUID_FILTER = (id, scale, freq, seed) => `
  <filter id="${id}" x="-20%" y="-20%" width="140%" height="140%" color-interpolation-filters="sRGB">
    <feTurbulence type="fractalNoise" baseFrequency="${freq}" numOctaves="2" seed="${seed}" result="noise"/>
    <feGaussianBlur in="noise" stdDeviation="2" result="soft"/>
    <feDisplacementMap in="SourceGraphic" in2="soft" scale="${scale}"
                       xChannelSelector="R" yChannelSelector="G"/>
  </filter>`;

/* ---------- 四个材质 ---------- */

const VARIANTS = [
  {
    id: "M1",
    name: "渐变玻璃",
    note: "竖向明暗 + 顶部内高光 + 底部内阴影。最克制，32px 仍干净。",
    body: () => `
      <rect width="${S}" height="${S}" fill="url(#gDepth)"/>
      <rect width="${S}" height="${S}" fill="url(#gTop)"/>
      <rect y="${S * 0.82}" width="${S}" height="${S * 0.18}" fill="url(#gBottom)"/>
      <path d="${TILE}" fill="none" stroke="rgba(255,255,255,.28)" stroke-width="10"/>`,
  },
  {
    id: "M2",
    name: "球面玻璃",
    note: "左上径向高光 + 全周内高光描边 + 底部反射光。体积感最强。",
    body: () => `
      <rect width="${S}" height="${S}" fill="url(#gDepth)"/>
      <rect width="${S}" height="${S}" fill="url(#gBall)"/>
      <rect y="${S * 0.84}" width="${S}" height="${S * 0.16}" fill="url(#gBounce)"/>
      <path d="${TILE}" fill="none" stroke="rgba(255,255,255,.34)" stroke-width="12"/>`,
  },
  {
    id: "M3",
    name: "液态玻璃",
    note: "斜向高光层经 feDisplacementMap 扭曲 = 真的在「流」。最接近 iOS 26。",
    body: () => `
      <rect width="${S}" height="${S}" fill="url(#gDepth)"/>
      <g filter="url(#liq)">
        <rect width="${S}" height="${S}" fill="url(#gSheen)"/>
      </g>
      <rect y="${S * 0.82}" width="${S}" height="${S * 0.18}" fill="url(#gBottom)"/>
      <path d="${TILE}" fill="none" stroke="rgba(255,255,255,.30)" stroke-width="10"/>`,
  },
  {
    id: "M4",
    name: "液态 + 折射边",
    note: "M3 再叠一圈内侧亮边模拟折射，边缘更像玻璃断面。",
    body: () => `
      <rect width="${S}" height="${S}" fill="url(#gDepth)"/>
      <g filter="url(#liq)">
        <rect width="${S}" height="${S}" fill="url(#gSheen)"/>
      </g>
      <rect y="${S * 0.82}" width="${S}" height="${S * 0.18}" fill="url(#gBottom)"/>
      <path d="${TILE}" fill="none" stroke="rgba(255,255,255,.16)" stroke-width="26"/>
      <path d="${TILE}" fill="none" stroke="rgba(255,255,255,.42)" stroke-width="9"/>`,
  },
];

const DEFS = `
  <defs>
    <clipPath id="clipTile"><path d="${TILE}"/></clipPath>
    <linearGradient id="gDepth" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="${MOSS_HI}"/>
      <stop offset="0.55" stop-color="${MOSS}"/>
      <stop offset="1" stop-color="${MOSS_LO}"/>
    </linearGradient>
    <linearGradient id="gTop" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="#FFFFFF" stop-opacity="0.22"/>
      <stop offset="0.42" stop-color="#FFFFFF" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="gBottom" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="#000000" stop-opacity="0"/>
      <stop offset="1" stop-color="#000000" stop-opacity="0.22"/>
    </linearGradient>
    <radialGradient id="gBall" cx="0.28" cy="0.18" r="0.85">
      <stop offset="0" stop-color="#FFFFFF" stop-opacity="0.30"/>
      <stop offset="0.45" stop-color="#FFFFFF" stop-opacity="0.06"/>
      <stop offset="1" stop-color="#FFFFFF" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="gBounce" x1="0" y1="1" x2="0" y2="0">
      <stop offset="0" stop-color="#BFE3C9" stop-opacity="0.18"/>
      <stop offset="1" stop-color="#BFE3C9" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="gSheen" x1="0" y1="0" x2="0.55" y2="1">
      <stop offset="0" stop-color="#FFFFFF" stop-opacity="0"/>
      <stop offset="0.34" stop-color="#FFFFFF" stop-opacity="0.34"/>
      <stop offset="0.46" stop-color="#FFFFFF" stop-opacity="0.10"/>
      <stop offset="0.60" stop-color="#FFFFFF" stop-opacity="0"/>
    </linearGradient>
    ${LIQUID_FILTER("liq", 46, "0.012 0.018", 4)}
  </defs>`;

function icon(v) {
  return `${DEFS}
  <g clip-path="url(#clipTile)">${v.body()}</g>
  <path d="${GEAR}" fill="${PAPER}" fill-rule="nonzero" opacity="0.97"/>`;
}

function svg(v) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">${icon(v)}</svg>`;
}

for (const v of VARIANTS) writeFileSync(join(HERE, `mat-${v.id}.svg`), svg(v), "utf8");

/* ---------- 对比图 ---------- */

const cards = VARIANTS.map((v) => {
  const mini = (px) =>
    `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${icon(v)}</svg>`;
  return `<div class="cell">
    <div class="big">${mini(232)}</div>
    <div class="row">${mini(64)}${mini(32)}${mini(16)}</div>
    <div class="cap"><b>${v.id}</b> ${v.name}</div>
    <div class="note">${v.note}</div>
  </div>`;
}).join("");

writeFileSync(join(HERE, "material.html"), `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:#F4EFE6; font-family:-apple-system,"PingFang SC",sans-serif; color:#1C1B17; }
  h1 { font-size:16px; margin:0 0 4px; font-weight:600; }
  p.sub { font-size:12.5px; color:#6E6B60; margin:0 0 18px; }
  .grid { display:grid; grid-template-columns:repeat(4, 1fr); gap:18px; }
  .cell { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:14px; text-align:center; }
  .big { display:flex; justify-content:center; padding:4px 0 10px; }
  .row { display:flex; justify-content:center; align-items:flex-end; gap:13px; padding-bottom:10px; border-bottom:1px solid #E8E2D5; }
  .cap { font-size:12.5px; margin-top:9px; }
  .cap b { color:#7C7468; letter-spacing:.06em; margin-right:6px; }
  .note { font-size:11.5px; color:#6E6B60; margin-top:3px; line-height:1.5; }
</style></head><body>
<h1>液态玻璃材质 · 四个版本（几何完全未动）</h1>
<p class="sub">同一套 tile + 齿轮，只换材质层。下排 64 / 32 / 16px。</p>
<div class="grid">${cards}</div>
</body></html>`, "utf8");

/* ---------- 深色底对照（玻璃最关键的场景） ---------- */

const darkRows = VARIANTS.map((v) => {
  const mini = (px) => `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${icon(v)}</svg>`;
  return `<div class="drow">
    <span class="nm">${v.id} ${v.name}</span>
    <div class="onDark">${mini(64)}${mini(48)}${mini(32)}</div>
    <div class="onLight">${mini(64)}${mini(48)}${mini(32)}</div>
  </div>`;
}).join("");

writeFileSync(join(HERE, "material-dark.html"), `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:24px; background:#F4EFE6; font-family:-apple-system,"PingFang SC",sans-serif; color:#1C1B17; }
  h1 { font-size:15px; margin:0 0 16px; font-weight:600; }
  .drow { display:flex; align-items:center; gap:20px; margin-bottom:12px; }
  .nm { width:120px; font-size:12.5px; }
  .onDark, .onLight { display:flex; align-items:flex-end; gap:12px; padding:12px 16px; border-radius:8px; }
  .onDark { background:#202020; }
  .onLight { background:#FFFFFF; border:1px solid #E8E2D5; }
</style></head><body>
<h1>深色任务栏 / 浅色桌面 对照</h1>
${darkRows}
</body></html>`, "utf8");

console.log("已生成 mat-M1..M4.svg、material.html、material-dark.html");
