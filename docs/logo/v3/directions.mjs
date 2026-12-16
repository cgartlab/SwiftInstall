// SwiftInstall 标志 · 第三轮方向草图
//
// 用途：只为定方向，不做落地产物。三个方向都满足同一组硬约束：
//   · 单一轮廓（不是多个几何图形拼贴）
//   · 至少两条闭合曲线：一条外轮廓 + 一条内孔，合成一个 fill-rule=evenodd 的路径
//   · 全部曲线高阶连续：超级椭圆公式或曲率连续的三次贝塞尔，无直线段、无尖角
//
// 生成：node docs/logo/v3/directions.mjs  →  同目录 *.svg + sheet.html

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const SIZE = 1024; // 画布
const CX = SIZE / 2;
const CY = SIZE / 2;
const INK = "#1C1B17";
const PAPER = "#F4EFE6";

/* ---------- 曲线基元 ---------- */

// 超级椭圆（Lamé 曲线）：n=2 是椭圆，n=5 接近 iOS 的 squircle，n 越大越方。
// 这是「高阶曲线」的来源——曲率沿周长连续变化，没有直边也没有尖角。
function superellipse(cx, cy, a, b, n, steps = 720) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const t = (i / steps) * Math.PI * 2;
    const c = Math.cos(t);
    const s = Math.sin(t);
    pts.push([
      cx + a * Math.sign(c) * Math.pow(Math.abs(c), 2 / n),
      cy + b * Math.sign(s) * Math.pow(Math.abs(s), 2 / n),
    ]);
  }
  return pts;
}

// 闭合点列 → 三次贝塞尔路径（Catmull-Rom 转 Bezier，接点切线连续）
function closedPath(pts, scale = 1) {
  const n = pts.length;
  const P = (i) => pts[((i % n) + n) % n];
  let d = "";
  for (let i = 0; i < n; i++) {
    const p0 = P(i - 1), p1 = P(i), p2 = P(i + 1), p3 = P(i + 2);
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    if (i === 0) d += `M ${p1[0].toFixed(2)} ${p1[1].toFixed(2)} `;
    d += `C ${c1[0].toFixed(2)} ${c1[1].toFixed(2)} ${c2[0].toFixed(2)} ${c2[1].toFixed(2)} ${p2[0].toFixed(2)} ${p2[1].toFixed(2)} `;
  }
  return d + "Z";
}

/* ---------- 三个方向 ---------- */

// 沿 y 方向渐变的横向缩放：上宽下窄 = 水滴/流线的方向感。
// 仍是同一个高阶轮廓，只是横向比例随高度连续变化，不产生尖角。
function taper(pts, cy, ry, from = 1.0, to = 0.62) {
  return pts.map(([x, y]) => {
    const t = Math.max(-1, Math.min(1, (y - cy) / ry));
    const k = from + (to - from) * ((t + 1) / 2);
    return [CX + (x - CX) * k, y];
  });
}

const DIRECTIONS = [
  {
    id: "A",
    name: "落点",
    tagline: "方圆的容器，中间落下一点",
    why: "对应「安装完成」：东西落进它该在的位置。外轮廓 n=5 超级椭圆，最接近 iOS 的方圆形；内孔一枚居中软椭圆。三者里最稳、16px 最清楚，代价是最「系统感」、品牌辨识最弱。",
    build() {
      const outer = superellipse(CX, CY, 420, 420, 5);
      const inner = superellipse(CX, CY - 16, 150, 168, 2.1);
      return closedPath(outer) + closedPath(inner);
    },
  },
  {
    id: "B",
    name: "回环",
    tagline: "环的孔偏得很狠，带子一侧厚一侧薄",
    why: "对应「自动化」：环是循环，孔偏到一侧后，带子从薄到厚连续变化，读作正在扫过的轨迹而不是静止圆环。偏心量加大到带子最厚处约为最薄处两倍。",
    build() {
      const outer = superellipse(CX, CY, 424, 424, 2.6);
      const inner = superellipse(CX - 72, CY - 72, 176, 176, 2.2);
      return closedPath(outer) + closedPath(inner);
    },
  },
  {
    id: "C",
    name: "滑落",
    tagline: "一枚竖着的水滴，中间开一道渐宽竖缝",
    why: "对应「丝滑」：上宽下窄 = 正在落下，竖缝上细下粗，把形体劈成两条流线，读作滑过而不是停留。轮廓是竖的，和 A 的方、B 的圆拉开距离。",
    build() {
      const outer = taper(superellipse(CX, CY, 360, 430, 2.5), CY, 430, 1.0, 0.55);
      const inner = taper(superellipse(CX, CY - 30, 78, 250, 2.3), CY - 30, 250, 1.0, 0.35);
      return closedPath(outer) + closedPath(inner);
    },
  },
];

/* ---------- 输出 ---------- */

function svgFor(dir) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${SIZE} ${SIZE}" width="${SIZE}" height="${SIZE}">
<path d="${dir.build()}" fill="${INK}" fill-rule="evenodd"/></svg>`;
}

for (const dir of DIRECTIONS) {
  writeFileSync(join(HERE, `dir-${dir.id}.svg`), svgFor(dir), "utf8");
}

const cards = DIRECTIONS.map((dir) => {
  const d = dir.build();
  const icon = (px, bgStyle = "") =>
    `<div class="slot" style="width:${px}px;height:${px}px;${bgStyle}"><svg viewBox="0 0 1024 1024" width="${px}" height="${px}"><path d="${d}" fill="${INK}" fill-rule="evenodd"/></svg></div>`;
  return `<section class="card">
    <div class="head"><span class="tag">方向 ${dir.id}</span><h2>${dir.name}</h2><p class="tagline">${dir.tagline}</p></div>
    <div class="hero">${icon(256)}</div>
    <div class="sizes">${icon(64)}${icon(32)}${icon(16)}<span class="szlab">64 · 32 · 16</span></div>
    <p class="why">${dir.why}</p>
  </section>`;
}).join("\n");

const html = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:32px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:flex; gap:28px; align-items:flex-start; }
  .card { flex:1; background:#FBF8F1; border:1px solid #DDD6C7; border-radius:14px; padding:22px; }
  .head { display:flex; align-items:baseline; gap:10px; flex-wrap:wrap; }
  .tag { font-size:12px; letter-spacing:.08em; color:#7C7468; border:1px solid #DDD6C7; border-radius:999px; padding:2px 9px; }
  h2 { font-size:20px; margin:0; font-weight:600; }
  .tagline { font-size:13px; color:#6E6B60; margin:4px 0 0; }
  .hero { display:flex; justify-content:center; padding:26px 0 20px; }
  .slot { display:flex; align-items:center; justify-content:center; }
  .sizes { display:flex; align-items:flex-end; gap:18px; justify-content:center; border-top:1px solid #E8E2D5; padding-top:16px; }
  .szlab { font-size:11px; color:#7C7468; align-self:flex-end; }
  .why { font-size:13px; line-height:1.75; color:#4A4740; margin:16px 0 0; }
</style></head><body><div class="grid">${cards}</div></body></html>`;

writeFileSync(join(HERE, "sheet.html"), html, "utf8");

/* ---------- 小尺寸像素检验：16 / 32px 放大 8 倍 ---------- */

const zoomCards = DIRECTIONS.map((dir) => {
  const cell = (px) => `<div class="cell">
      <div class="frame" style="width:${px * 8}px;height:${px * 8}px">
        <img src="dir-${dir.id}.svg" width="${px}" height="${px}" alt="" style="transform:scale(8);transform-origin:top left">
      </div>
      <span class="px">${px}px</span>
    </div>`;
  return `<section class="zcard">
    <h3>方向 ${dir.id} · ${dir.name}</h3>
    <div class="zrow">${cell(16)}${cell(32)}</div>
  </section>`;
}).join("\n");

const zoomHtml = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:30px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:flex; gap:26px; }
  .zcard { flex:1; background:#FBF8F1; border:1px solid #DDD6C7; border-radius:14px; padding:18px 20px 20px; }
  h3 { font-size:15px; margin:0 0 14px; font-weight:600; }
  .zrow { display:flex; gap:26px; align-items:flex-end; }
  .cell { display:flex; flex-direction:column; align-items:center; gap:8px; }
  .frame { display:flex; overflow:hidden; background:${PAPER}; }
  .frame img { image-rendering: pixelated; }
  .px { font-size:11px; color:#7C7468; }
</style></head><body><div class="grid">${zoomCards}</div></body></html>`;

writeFileSync(join(HERE, "zoom.html"), zoomHtml, "utf8");

console.log("已生成：" + DIRECTIONS.map((d) => `dir-${d.id}.svg`).join("、") + "、sheet.html、zoom.html");
