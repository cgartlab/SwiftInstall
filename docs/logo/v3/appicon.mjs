// SwiftInstall 应用图标 · 定稿方向产出
//
// 已定：单一齿轮（梯形齿）+ 深色方块底 + 白色齿轮。
// 这一步产出两种形态，供对比与落地产物：
//   tile  —— 深色方圆底 + 白色齿轮（用于 .ico / 快捷方式 / 任务栏）
//   bare  —— 透明底 + 墨色齿轮（用于需要纯标记的场合）
//
// 生成：node docs/logo/v3/appicon.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024;
const C = S / 2;
const INK = "#1C1B17";
const PAPER = "#F4EFE6";

/* ---------- 基元 ---------- */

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

// 梯形齿齿轮：齿顶平、齿根平、转角 C² 平滑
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

/* ---------- 两种形态 ---------- */

// 齿轮本体路径（白色用、墨色用同一份）
function gearPath(teeth) {
  const rTip = 292;           // 齿顶半径：约方块内切圆的 62%，留出呼吸
  const rRoot = rTip * 0.76;
  const hole = 88;
  return (
    closedPath(gearPoints(rRoot, rTip, teeth, teeth === 8 ? 0.5 : 0.46, teeth === 8 ? 0.19 : 0.17)) +
    closedPath(circlePoints(hole).reverse())
  );
}

function svgTile(teeth, bg = INK, fg = PAPER) {
  const tile = closedPath(superellipse(470, 5));
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">
<path d="${tile}" fill="${bg}"/>
<path d="${gearPath(teeth)}" fill="${fg}" fill-rule="nonzero"/></svg>`;
}

function svgBare(teeth, fg = INK) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">
<path d="${gearPath(teeth)}" fill="${fg}" fill-rule="nonzero"/></svg>`;
}

for (const teeth of [8, 9]) {
  writeFileSync(join(HERE, `icon-tile-${teeth}.svg`), svgTile(teeth), "utf8");
  writeFileSync(join(HERE, `icon-bare-${teeth}.svg`), svgBare(teeth), "utf8");
}

/* ---------- 对比图：真实背景 + 各尺寸 ---------- */

const teethList = [8, 9];

const row = (teeth) => {
  const tileImg = (px) => `<img src="icon-tile-${teeth}.svg" width="${px}" height="${px}" alt="">`;
  const bareImg = (px) => `<img src="icon-bare-${teeth}.svg" width="${px}" height="${px}" alt="">`;
  return `<tr>
    <th>${teeth} 齿 · 方块底</th>
    <td class="sizes">${tileImg(16)}${tileImg(32)}${tileImg(48)}${tileImg(128)}<span class="px">16 32 48 128</span></td>
    <td class="light">${tileImg(64)}</td>
    <td class="dark">${tileImg(64)}</td>
  </tr>
  <tr>
    <th>${teeth} 齿 · 透明底</th>
    <td class="sizes">${bareImg(16)}${bareImg(32)}${bareImg(48)}${bareImg(128)}<span class="px">16 32 48 128</span></td>
    <td class="light">${bareImg(64)}</td>
    <td class="dark">${bareImg(64)}</td>
  </tr>`;
};

const sheet = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px 30px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  table { border-collapse:separate; border-spacing:0 10px; width:100%; }
  th { text-align:left; font-size:12.5px; font-weight:600; color:#4A4740; white-space:nowrap; padding-right:18px; width:130px; }
  td { background:#FBF8F1; border-top:1px solid #E8E2D5; border-bottom:1px solid #E8E2D5; padding:12px 16px; vertical-align:middle; }
  td:first-of-type { border-left:1px solid #E8E2D5; border-radius:10px 0 0 10px; }
  td:last-child { border-right:1px solid #E8E2D5; border-radius:0 10px 10px 0; }
  .sizes { display:flex; align-items:flex-end; gap:16px; }
  .sizes img { display:block; }
  .px { font-size:10.5px; color:#7C7468; align-self:flex-end; }
  .light { background:#FFFFFF; text-align:center; }
  .dark { background:#202020; text-align:center; }
  .dark img { filter:none; }
  h1 { font-size:16px; margin:0 0 4px; font-weight:600; }
  p.sub { font-size:12.5px; color:#6E6B60; margin:0 0 18px; }
</style></head><body>
<h1>SwiftInstall 应用图标 · 定稿方向</h1>
<p class="sub">上：深色方圆底 + 白色齿轮（已选）。下：透明底墨色齿轮（对照，深色背景会隐形）。右两列是 64px 在浅底/深底上的样子。</p>
<table>${teethList.map(row).join("\n")}</table>
</body></html>`;
writeFileSync(join(HERE, "appicon.html"), sheet, "utf8");

/* ---------- 16px 像素检验 ---------- */

const zoomCards = teethList.map((teeth) => {
  const cell = (file, px) => `<div class="zc">
      <div class="frame" style="width:${px * 7}px;height:${px * 7}px;background:${file.includes("bare") ? "#FFFFFF" : "transparent"}">
        <img src="${file}" width="${px}" height="${px}" alt="" style="transform:scale(7);transform-origin:top left">
      </div><span class="px">${px}px</span></div>`;
  return `<section class="zcard"><h3>${teeth} 齿 · 方块底</h3>
    <div class="zrow">${cell(`icon-tile-${teeth}.svg`, 16)}${cell(`icon-tile-${teeth}.svg`, 32)}${cell(`icon-tile-${teeth}.svg`, 48)}</div>
  </section>`;
}).join("\n");

const zoom = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:flex; gap:24px; }
  .zcard { flex:1; background:#FBF8F1; border:1px solid #DDD6C7; border-radius:12px; padding:16px 18px 18px; }
  h3 { font-size:14px; margin:0 0 12px; font-weight:600; }
  .zrow { display:flex; gap:24px; align-items:flex-end; }
  .zc { display:flex; flex-direction:column; align-items:center; gap:7px; }
  .frame { display:flex; overflow:hidden; }
  .frame img { image-rendering: pixelated; }
  .px { font-size:10.5px; color:#7C7468; }
</style></head><body><div class="grid">${zoomCards}</div></body></html>`;
writeFileSync(join(HERE, "appicon-zoom.html"), zoom, "utf8");

console.log("已生成 icon-tile-8/9.svg、icon-bare-8/9.svg、appicon.html、appicon-zoom.html");
