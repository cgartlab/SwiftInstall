// SwiftInstall 应用图标 · 方块底色定夺
//
// 上一轮发现：深墨 #1C1B17 的方块在 Windows 深色任务栏（#202020）上几乎隐形，
// 只剩白齿轮在飘，方块的形丢了。这一轮只换方块底色，其余几何全部不变（Q1 参数）。
//
// 三个候选都取自产品自身的「纸与墨」色板：
//   墨   #1C1B17（现状）
//   苔   #2F5D46（品牌主色）
//   纸   #F4EFE6（反白，深色底上最跳）
//
// 生成：node docs/logo/v3/polish3.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024, C = S / 2;
const INK = "#1C1B17", PAPER = "#F4EFE6", MOSS = "#2F5D46";

/* ---------- 基元（与 polish2 同一份几何） ---------- */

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
    pts.push([C + (rRoot + (rTip - rRoot) * k) * Math.cos(th), C + (rRoot + (rTip - rRoot) * k) * Math.sin(th)]);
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

// Q1 参数：8 齿 · 齿顶 56% · 过渡 17% · 齿顶 310 · 齿深 24% · 轴孔 94 · 方块 470
const GEO = { teeth: 8, tipDuty: 0.56, transition: 0.17, rTip: 310, depth: 0.76, hole: 94, tileR: 470 };

function buildIcon(bg, fg) {
  const rRoot = GEO.rTip * GEO.depth;
  return (
    `<path d="${closedPath(superellipse(GEO.tileR, 5))}" fill="${bg}"/>` +
    `<path d="${closedPath(gearPoints(rRoot, GEO.rTip, GEO.teeth, GEO.tipDuty, GEO.transition))}${closedPath(circlePoints(GEO.hole).slice().reverse())}" fill="${fg}" fill-rule="nonzero"/>`
  );
}

const VARIANTS = [
  { id: "C1", name: "墨底白齿", bg: INK, fg: PAPER, note: "现状。深色背景上隐形。" },
  { id: "C2", name: "苔底白齿", bg: MOSS, fg: PAPER, note: "品牌主色。深浅背景都站得住。" },
  { id: "C3", name: "纸底墨齿", bg: PAPER, fg: INK, note: "反白。深色背景上最跳，浅色背景靠描边。" },
];

for (const v of VARIANTS) {
  writeFileSync(join(HERE, `c-${v.id}.svg`),
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">${buildIcon(v.bg, v.fg)}</svg>`, "utf8");
}

/* ---------- 上下文对比图 ---------- */

const iconSvg = (v, px) =>
  `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${buildIcon(v.bg, v.fg)}</svg>`;

const blocks = VARIANTS.map((v) => `
<section class="row">
  <div class="hd"><span class="tag">${v.id}</span><b>${v.name}</b><span class="nt">${v.note}</span></div>
  <div class="cells">
    <div class="c"><div class="cap">任务栏 32</div>
      <div class="taskbar"><div class="tb on">${iconSvg(v, 32)}</div><div class="tb ghost"></div><div class="tb ghost"></div></div>
    </div>
    <div class="c"><div class="cap">桌面 48</div>
      <div class="desktop"><div class="shortcut">${iconSvg(v, 48)}<div class="nm">SwiftInstall</div></div></div>
    </div>
    <div class="c"><div class="cap">列表 24</div>
      <div class="list"><div class="item">${iconSvg(v, 24)}<div><div class="t">SwiftInstall</div><div class="s">批量安装 · 环境体检</div></div></div></div>
    </div>
    <div class="c"><div class="cap">浅底 64</div><div class="lightbox">${iconSvg(v, 64)}</div></div>
  </div>
</section>`).join("\n");

writeFileSync(join(HERE, "colors.html"), `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:22px 24px 26px; background:${PAPER}; font-family:"Segoe UI",-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  h1 { font-size:15px; margin:0 0 14px; font-weight:600; }
  .row { margin-bottom:16px; }
  .hd { display:flex; align-items:baseline; gap:9px; margin-bottom:7px; }
  .tag { font-size:11px; letter-spacing:.08em; color:#7C7468; border:1px solid #DDD6C7; border-radius:999px; padding:1px 8px; }
  .hd b { font-size:13.5px; }
  .nt { font-size:11.5px; color:#6E6B60; }
  .cells { display:flex; gap:14px; align-items:flex-start; }
  .c { }
  .cap { font-size:10.5px; color:#7C7468; margin-bottom:4px; }
  .taskbar { display:flex; align-items:center; gap:4px; height:48px; padding:0 10px; background:#202020; border-radius:6px; }
  .tb { width:32px; height:32px; display:flex; align-items:center; justify-content:center; border-radius:4px; }
  .tb.on { background:rgba(255,255,255,.10); }
  .tb.ghost { background:#3a3a3a; }
  .desktop { width:210px; height:130px; border-radius:7px; position:relative;
    background:linear-gradient(135deg,#1c2434 0%, #2d3a4d 55%, #3b3226 100%); }
  .shortcut { position:absolute; left:14px; top:12px; width:80px; text-align:center; }
  .shortcut .nm { margin-top:5px; font-size:11px; color:#fff; text-shadow:0 1px 2px rgba(0,0,0,.7); }
  .list { background:#FBF8F1; border:1px solid #DDD6C7; border-radius:7px; padding:6px; width:230px; }
  .item { display:flex; align-items:center; gap:9px; padding:4px 6px; }
  .item .t { font-size:12.5px; }
  .item .s { font-size:10.5px; color:#6E6B60; }
  .lightbox { width:96px; height:96px; background:#FFFFFF; border:1px solid #DDD6C7; border-radius:7px; display:flex; align-items:center; justify-content:center; }
</style></head><body>
<h1>方块底色：三种在真实背景下的表现</h1>
${blocks}
</body></html>`, "utf8");

console.log("已生成 c-C1/C2/C3.svg、colors.html");

/* ---------- C2 尺寸阶梯（若定苔底） ---------- */
const pick2 = VARIANTS[1];
const ladder = [16, 24, 32, 48, 64, 128, 256].map((px) =>
  <div class="lc"><div class="frame" style="width:px;height:px"></div><span class="px"></span></div>
).join('');
writeFileSync(join(HERE, 'ladder.html'), <!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:#F4EFE6; font-family:-apple-system,"PingFang SC",sans-serif; color:#1C1B17; }
  h1 { font-size:15px; margin:0 0 4px; font-weight:600; }
  p.s { font-size:12px; color:#6E6B60; margin:0 0 20px; }
  .row { display:flex; align-items:flex-end; gap:22px; }
  .lc { display:flex; flex-direction:column; align-items:center; gap:8px; }
  .frame { display:flex; }
  .px { font-size:10.5px; color:#7C7468; }
</style></head><body><h1>苔底白齿 · 全尺寸阶梯</h1><p class="s">16 / 24 / 32 / 48 / 64 / 128 / 256 —— 即 .ico 的七档</p><div class="row"></div></body></html>, 'utf8');
console.log('已生成 ladder.html');
