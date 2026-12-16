// SwiftInstall 标志 · 齿轮方向
//
// 用户选定的元素：两个非常简约的齿轮（批量安装 / 自动化）。
// 三个变体用来回答一个冲突：齿轮天生是「多个几何拼」+「尖角」，
// 与「单一封闭图形 / 高阶曲线无尖角」两条硬约束相抵。三条路线各解一处。
//
// 齿形做法：极坐标下 r(θ) = 齿根 + (齿顶-齿根) * (0.5+0.5cos(Nθ))^p
// 这是 C∞ 连续的周期函数——齿顶圆滑、齿腹陡峭、接点没有尖角，
// 相当于把每个齿都做了圆角倒角，且天然满足「高阶曲线」。
//
// 生成：node docs/logo/v3/gears.mjs

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const SIZE = 1024;
const INK = "#1C1B17";
const PAPER = "#F4EFE6";

/* ---------- 基元 ---------- */

// 齿轮轮廓点列。sharpness 越大齿顶越平、齿腹越陡；teeth 为齿数。
function gearPoints(cx, cy, rRoot, rTip, teeth, sharpness, steps = 1440) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const th = (i / steps) * Math.PI * 2;
    const bump = Math.pow(0.5 + 0.5 * Math.cos(teeth * th), sharpness);
    const r = rRoot + (rTip - rRoot) * bump;
    pts.push([cx + r * Math.cos(th), cy + r * Math.sin(th)]);
  }
  return pts;
}

// 正圆（轴孔）：超级椭圆 n=2
function circlePoints(cx, cy, r, steps = 360) {
  const pts = [];
  for (let i = 0; i < steps; i++) {
    const th = (i / steps) * Math.PI * 2;
    pts.push([cx + r * Math.cos(th), cy + r * Math.sin(th)]);
  }
  return pts;
}

// 闭合点列 → 三次贝塞尔（Catmull-Rom 转 Bezier）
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

// 齿轮（外形正绕 + 轴孔反绕）。nonzero 填充下，反绕的子路径才挖得动孔；
// 两个齿轮的外形重叠时，nonzero 会自然并成一个连通轮廓——这就是「单封闭形」的解法。
function gear(cx, cy, rRoot, rTip, teeth, sharpness, holeR) {
  const body = closedPath(gearPoints(cx, cy, rRoot, rTip, teeth, sharpness));
  const hole = closedPath(circlePoints(cx, cy, holeR).slice().reverse());
  return body + hole;
}

/* ---------- 三个变体 ---------- */

const VARIANTS = [
  {
    id: "G1",
    name: "咬合",
    tagline: "大小两轮咬在一起，轮廓连成一片",
    note:
      "用 nonzero 填充让两个齿轮的轮廓并成一个连通外形：整体仍是单一封闭图形，内孔两个（各一根闭合曲线）。大小不同 = 一个带动一批。齿数取少、齿深取够，为 16px 让路。",
    satisfied: "单一封闭形 ✓ · 闭合曲线 3 根 ✓ · 无尖角 ✓",
    build() {
      return gear(392, 512, 268, 316, 8, 3.2, 104) + gear(742, 512, 140, 178, 7, 3.2, 56);
    },
  },
  {
    id: "G2",
    name: "双轮",
    tagline: "两轮分开，各站一边",
    note:
      "最像「两个齿轮」，也最容易被读成机械/设置图标。代价是它放弃了你定的第一条约束：这是两个独立封闭形，不是一个。若你接受这一条，它的识别度最高。",
    satisfied: "闭合曲线 4 根 ✓ · 无尖角 ✓ · 单一封闭形 ✗（这是两个）",
    build() {
      return gear(330, 512, 246, 296, 8, 3.2, 96) + gear(744, 512, 148, 186, 7, 3.2, 58);
    },
  },
  {
    id: "G4",
    name: "等大咬合",
    tagline: "两个一样大的齿轮深咬，16px 变成一团两孔",
    note:
      "救「两个齿轮」的方案：两轮等大、咬合很深，并成一个横长的团块，里面留两个轴孔。16px 下读作「一团里有两个洞」——「双」的信息靠两个孔撑住，不靠牙齿。代价是它看起来像一颗横着的「8」或无穷符号。",
    satisfied: "单一封闭形 ✓ · 闭合曲线 3 根 ✓ · 无尖角 ✓",
    build() {
      return gear(432, 512, 232, 286, 8, 3.2, 86) + gear(596, 512, 232, 286, 8, 3.2, 86);
    },
  },
  {
    id: "G3",
    name: "单轮",
    tagline: "只留一个轮，批量感靠齿数说",
    note:
      "回到单一封闭形的最干净解：一个齿轮 + 一个轴孔，两根闭合曲线。它不再说「批量」，只说「自动 / 机械」。如果 16px 清晰度优先，这个最稳。",
    satisfied: "单一封闭形 ✓ · 闭合曲线 2 根 ✓ · 无尖角 ✓",
    build() {
      return gear(512, 512, 336, 412, 9, 3.2, 132);
    },
  },
];

/* ---------- 输出 ---------- */

for (const v of VARIANTS) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${SIZE} ${SIZE}" width="${SIZE}" height="${SIZE}">
<path d="${v.build()}" fill="${INK}" fill-rule="nonzero"/></svg>`;
  writeFileSync(join(HERE, `gear-${v.id}.svg`), svg, "utf8");
}

const icon = (v, px) =>
  `<svg viewBox="0 0 ${SIZE} ${SIZE}" width="${px}" height="${px}"><path d="${v.build()}" fill="${INK}" fill-rule="nonzero"/></svg>`;

const cards = VARIANTS.map(
  (v) => `<section class="card">
    <div class="head"><span class="tag">变体 ${v.id}</span><h2>${v.name}</h2><p class="tagline">${v.tagline}</p></div>
    <div class="hero">${icon(v, 256)}</div>
    <div class="sizes">${icon(v, 64)}${icon(v, 32)}${icon(v, 16)}<span class="szlab">64 · 32 · 16</span></div>
    <p class="ok">${v.satisfied}</p>
    <p class="why">${v.note}</p>
  </section>`
).join("\n");

const sheet = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:32px; background:${PAPER}; font-family:-apple-system,"PingFang SC",sans-serif; color:${INK}; }
  .grid { display:flex; gap:28px; align-items:flex-start; }
  .card { flex:1; background:#FBF8F1; border:1px solid #DDD6C7; border-radius:14px; padding:22px; }
  .head { display:flex; align-items:baseline; gap:10px; flex-wrap:wrap; }
  .tag { font-size:12px; letter-spacing:.08em; color:#7C7468; border:1px solid #DDD6C7; border-radius:999px; padding:2px 9px; }
  h2 { font-size:20px; margin:0; font-weight:600; }
  .tagline { font-size:13px; color:#6E6B60; margin:4px 0 0; }
  .hero { display:flex; justify-content:center; padding:26px 0 20px; }
  .sizes { display:flex; align-items:flex-end; gap:18px; justify-content:center; border-top:1px solid #E8E2D5; padding-top:16px; }
  .szlab { font-size:11px; color:#7C7468; align-self:flex-end; }
  .ok { font-size:12px; color:#2F5D46; margin:14px 0 0; font-weight:600; }
  .why { font-size:13px; line-height:1.75; color:#4A4740; margin:8px 0 0; }
</style></head><body><div class="grid">${cards}</div></body></html>`;
writeFileSync(join(HERE, "gears.html"), sheet, "utf8");

const zoomCards = VARIANTS.map((v) => {
  const cell = (px) => `<div class="cell">
      <div class="frame" style="width:${px * 8}px;height:${px * 8}px">
        <img src="gear-${v.id}.svg" width="${px}" height="${px}" alt="" style="transform:scale(8);transform-origin:top left">
      </div><span class="px">${px}px</span></div>`;
  return `<section class="zcard"><h3>${v.id} · ${v.name}</h3><div class="zrow">${cell(16)}${cell(32)}</div></section>`;
}).join("\n");

const zoom = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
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
writeFileSync(join(HERE, "gears-zoom.html"), zoom, "utf8");

console.log("已生成 gear-G1/G2/G3.svg、gears.html、gears-zoom.html");
