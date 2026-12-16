// 生成液态金属要用的遮罩图（透明背景，供 toProcessedLiquidMetal 用）
//   mask-gear.png —— 只有齿轮（用它做「液态金属齿轮」）
//   mask-tile.png —— 方圆底 + 齿轮镂空（用它做「液态金属方块」）
// 几何与 polish3 / flat 完全同源，一个参数都不改。

import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024, C = S / 2;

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

const wrap = (inner) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${S} ${S}" width="${S}" height="${S}">${inner}</svg>`;

// 遮罩 1：齿轮实心（透明底）
writeFileSync(join(HERE, "mask-gear.svg"), wrap(`<path d="${GEAR}" fill="#FFFFFF" fill-rule="nonzero"/>`), "utf8");

// 遮罩 2：方块实心 + 齿轮镂空（nonzero：tile 正绕，gear 反绕）
writeFileSync(
  join(HERE, "mask-tile.svg"),
  wrap(`<path d="${TILE}${GEAR}" fill="#FFFFFF" fill-rule="evenodd"/>`),
  "utf8"
);

// 遮罩 3：只有方圆底（合成液态金属齿轮时的底图）
writeFileSync(join(HERE, "tile-only.svg"), wrap(`<path d="${TILE}" fill="#2F5D46"/>`), "utf8");

console.log("已生成 mask-gear.svg、mask-tile.svg、tile-only.svg");
