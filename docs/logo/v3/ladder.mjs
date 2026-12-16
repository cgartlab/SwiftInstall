// 苔底白齿 · 全尺寸阶梯（16/24/32/48/64/128/256，即 .ico 的七档）
// 生成：node docs/logo/v3/ladder.mjs

import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const S = 1024;

// 直接复用 polish3 生成好的 C2（苔底白齿）SVG，避免几何再算一遍
const inner = readFileSync(join(HERE, "c-C2.svg"), "utf8")
  .replace(/^[\s\S]*?<svg[^>]*>/, "")
  .replace(/<\/svg>\s*$/, "");

const sizes = [16, 24, 32, 48, 64, 128, 256];

const cells = sizes
  .map((px) => {
    const svg = `<svg viewBox="0 0 ${S} ${S}" width="${px}" height="${px}">${inner}</svg>`;
    return `<div class="lc"><div class="frame">${svg}</div><span class="px">${px}</span></div>`;
  })
  .join("");

const html = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><style>
  body { margin:0; padding:26px; background:#F4EFE6; font-family:-apple-system,"PingFang SC",sans-serif; color:#1C1B17; }
  h1 { font-size:15px; margin:0 0 4px; font-weight:600; }
  p.s { font-size:12px; color:#6E6B60; margin:0 0 20px; }
  .row { display:flex; align-items:flex-end; gap:22px; }
  .lc { display:flex; flex-direction:column; align-items:center; gap:8px; }
  .frame { display:flex; }
  .px { font-size:10.5px; color:#7C7468; }
</style></head><body>
<h1>苔底白齿 · 全尺寸阶梯</h1>
<p class="s">16 / 24 / 32 / 48 / 64 / 128 / 256 —— 即 .ico 的七档</p>
<div class="row">${cells}</div>
</body></html>`;

writeFileSync(join(HERE, "ladder.html"), html, "utf8");
console.log("已生成 ladder.html（7 档尺寸）");
