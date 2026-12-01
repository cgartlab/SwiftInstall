// 生成 SwiftInstall 的 10 个 logo 方向（纯矢量，64×64 网格）。
//
// 为什么是手写 SVG 而不是文生图：logo 要能在 16px 下认出、要能做成 .ico/.icns、
// 要能在亮/暗两套底色上成立。生成式图片在这些条件下都不可控。
//
// 调色板取自 docs/DESIGN-SYSTEM.md：骨纸、铁墨、氧化绿、焦琥珀。
// 几何统一在 64×64 画布、10px 安全边距、4px 主描边、圆头端点。

import { writeFileSync, mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

// 两套调色板取 docs/DESIGN-SYSTEM.md：亮色与暗色。图形用占位符写，渲染时替换，
// 否则「铁墨色图形放在深色纸上」会直接消失——第一版就犯了这个错。
const LIGHT = { paper: "#F4EFE6", ink: "#1C1B17", moss: "#2F5D46", copper: "#A9762A" };
const DARK = { paper: "#16140F", ink: "#ECE7DC", moss: "#8FB89B", copper: "#D6A45E" };
const PAPER = "{paper}", INK = "{ink}", MOSS = "{moss}", COPPER = "{copper}";

// 每个概念返回 SVG 内部内容（不含外层 <svg>），坐标基于 64×64。
const concepts = [
  {
    id: "01-drawer",
    name: "抽屉",
    note: "标本柜的一层抽屉被填满：安装=归位。半实心在 16px 仍然清楚。",
    body: `
      <rect x="10" y="13" width="44" height="38" rx="7" fill="none" stroke="${INK}" stroke-width="4"/>
      <path d="M12 34 H52 V43 A5 5 0 0 1 47 48 H17 A5 5 0 0 1 12 43 Z" fill="${MOSS}"/>
      <path d="M26 41 H38" stroke="${PAPER}" stroke-width="3.4" stroke-linecap="round"/>
    `,
  },
  {
    id: "02-shelf",
    name: "书格",
    note: "三层格架，最底一层落位。结构即信息，最接近「标本图鉴」的气口。",
    body: `
      <rect x="10" y="10" width="44" height="44" rx="4" fill="none" stroke="${INK}" stroke-width="4"/>
      <path d="M10 25 H54" stroke="${INK}" stroke-width="4"/>
      <path d="M10 40 H54" stroke="${INK}" stroke-width="4"/>
      <rect x="12" y="41.5" width="40" height="10.5" fill="${MOSS}"/>
    `,
  },
  {
    id: "03-spines",
    name: "书脊",
    note: "四本书脊并排，一本已入库。最像出版社/书店标记，横向收缩时也稳。",
    body: `
      <rect x="11" y="22" width="8" height="30" rx="2.5" fill="${INK}"/>
      <rect x="22" y="14" width="8" height="38" rx="2.5" fill="${MOSS}"/>
      <rect x="33" y="27" width="8" height="25" rx="2.5" fill="${INK}"/>
      <rect x="44" y="18" width="8" height="34" rx="2.5" fill="${INK}"/>
    `,
  },
  {
    id: "04-tray",
    name: "托盘",
    note: "一个方块正落进敞口托盘。动作感最强，暗示「正在装入」。",
    body: `
      <path d="M12 28 V46 A7 7 0 0 0 19 53 H45 A7 7 0 0 0 52 46 V28"
            fill="none" stroke="${INK}" stroke-width="4" stroke-linecap="round"/>
      <rect x="24" y="12" width="16" height="16" rx="3.5" fill="${MOSS}"/>
    `,
  },
  {
    id: "05-tag",
    name: "标签",
    note: "标本标签：一端穿孔、一端盖章。最「档案感」，适合做应用图标。",
    body: `
      <path d="M10 32 L26 14 H47 A7 7 0 0 1 54 21 V43 A7 7 0 0 1 47 50 H26 Z"
            fill="none" stroke="${INK}" stroke-width="4" stroke-linejoin="round"/>
      <circle cx="25" cy="32" r="3.6" fill="none" stroke="${INK}" stroke-width="3.4"/>
      <rect x="36" y="25" width="12" height="14" rx="2.5" fill="${MOSS}"/>
    `,
  },
  {
    id: "06-monogram",
    name: "连字 si",
    note: "s 与 i 的连字，i 的点用氧化绿。最保守、最适合当成正式字标。",
    body: `
      <path d="M33 21 C33 14.5 15 14 15 23.5 C15 32 33 32 33 40.5 C33 50 15 49.5 15 43"
            fill="none" stroke="${INK}" stroke-width="5" stroke-linecap="round"/>
      <path d="M44 22 V49" stroke="${INK}" stroke-width="5" stroke-linecap="round"/>
      <circle cx="44" cy="13.5" r="3.6" fill="${MOSS}"/>
    `,
  },
  {
    id: "07-feather",
    name: "羽毛",
    note: "燕子与羽：快（swift）+ 标本。曲线最讲究，缩到 24px 以下会先失去细节。",
    body: `
      <path d="M17 53 C17 31 34 13 55 10 C56 32 39 50 17 53 Z" fill="${INK}"/>
      <path d="M17 53 L48 20" stroke="${PAPER}" stroke-width="3.6" stroke-linecap="round"/>
      <path d="M31 39 L43 34" stroke="${PAPER}" stroke-width="3" stroke-linecap="round"/>
    `,
  },
  {
    id: "08-slot",
    name: "插槽",
    note: "卡入槽口。最直白地表达「装进去」，横条在任何尺寸都稳。",
    body: `
      <rect x="10" y="27" width="44" height="17" rx="8.5" fill="${INK}"/>
      <rect x="23" y="31" width="18" height="9" rx="4.5" fill="${PAPER}"/>
      <path d="M32 6 V20" stroke="${MOSS}" stroke-width="4" stroke-linecap="round"/>
      <path d="M25 14 L32 21 L39 14" fill="none" stroke="${MOSS}" stroke-width="4"
            stroke-linecap="round" stroke-linejoin="round"/>
    `,
  },
  {
    id: "09-seal",
    name: "印章",
    note: "开环加方芯，像藏书印。最「机构感」，适合做发行版/官方标记。",
    body: `
      <circle cx="32" cy="32" r="19" fill="none" stroke="${INK}" stroke-width="4"/>
      <rect x="23.5" y="23.5" width="17" height="17" rx="2.5" fill="${MOSS}"/>
    `,
  },
  {
    id: "10-openring",
    name: "开环",
    note: "开口环 + 落点：一个缺口代表入口。最抽象、最轻，像索引符号。",
    body: `
      <path d="M22 43 A16 16 0 1 1 42 43" fill="none" stroke="${INK}" stroke-width="5.5"
            stroke-linecap="round"/>
      <circle cx="32" cy="44" r="5.5" fill="${COPPER}"/>
    `,
  },
];

// 把占位符换成具体调色板。
function paint(body, p) {
  return body
    .replaceAll("{paper}", p.paper)
    .replaceAll("{ink}", p.ink)
    .replaceAll("{moss}", p.moss)
    .replaceAll("{copper}", p.copper);
}

function svg(c, palette, size = 64) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="${size}" height="${size}" role="img" aria-label="${c.name}">${paint(c.body, palette)}</svg>`;
}

// 输出位置跟随脚本自身，而不是调用者的工作目录。
const outDir = dirname(fileURLToPath(import.meta.url));
mkdirSync(join(outDir, "concepts"), { recursive: true });

for (const c of concepts) {
  writeFileSync(join(outDir, "concepts", `${c.id}.svg`), svg(c, LIGHT) + "\n", "utf8");
  writeFileSync(join(outDir, "concepts", `${c.id}-dark.svg`), svg(c, DARK) + "\n", "utf8");
}

const num = (c) => c.id.slice(0, 2);

const tile = (c, palette, artBg) => `
  <figure class="tile">
    <div class="art" style="background:${artBg}">
      <img src="concepts/${c.id}${artBg === DARK.paper ? "-dark" : ""}.svg" width="120" height="120" alt="${c.name}">
    </div>
    <figcaption><span class="num">${num(c)}</span><span class="nm">${c.name}</span></figcaption>
    <p class="note">${c.note}</p>
  </figure>`;

const mini = (c, palette, size, bg) => `
  <div class="mini" style="background:${bg}">
    <img src="concepts/${c.id}${bg === DARK.paper ? "-dark" : ""}.svg" width="${size}" height="${size}" alt="">
    <span>${num(c)}</span>
  </div>`;

const html = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<title>SwiftInstall · Logo 方案</title>
<style>
  :root { --paper:${LIGHT.paper}; --ink:${LIGHT.ink}; --moss:${LIGHT.moss}; --copper:${LIGHT.copper}; --line:#DDD6C7; }
  * { box-sizing: border-box; }
  body { margin:0; padding:56px 64px 64px; background:var(--paper); color:var(--ink);
         font-family:"Iowan Old Style","New York",Palatino,"Songti SC",Georgia,serif; }
  header { display:flex; align-items:baseline; justify-content:space-between;
           border-bottom:1px solid var(--ink); padding-bottom:14px; margin-bottom:36px; }
  h1 { font-size:30px; margin:0; font-weight:600; }
  header .meta { font-family:ui-monospace,"SF Mono",Menlo,monospace; font-size:11.5px;
                 color:#6E6B60; letter-spacing:.06em; text-transform:uppercase; }
  .grid { display:grid; grid-template-columns:repeat(5, 1fr); gap:44px 34px; }
  .tile { margin:0; }
  .art { height:168px; display:grid; place-items:center; border:1px solid var(--line); border-radius:3px; }
  figcaption { display:flex; align-items:baseline; gap:9px; margin-top:11px; }
  .num { font-family:ui-monospace,"SF Mono",Menlo,monospace; font-size:11px; color:var(--copper); }
  .nm { font-size:15px; font-weight:600; }
  .note { margin:6px 0 0; font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif;
          font-size:11.5px; line-height:1.62; color:#6E6B60; }
  h2 { font-size:12.5px; font-family:ui-monospace,"SF Mono",Menlo,monospace; font-weight:500;
       letter-spacing:.14em; text-transform:uppercase; color:#6E6B60;
       margin:56px 0 18px; border-top:1px solid var(--line); padding-top:22px; }
  .minis { display:flex; gap:22px; flex-wrap:wrap; }
  .mini { display:flex; flex-direction:column; align-items:center; gap:7px; padding:12px 14px;
          border-radius:3px; border:1px solid var(--line); }
  .mini span { font-family:ui-monospace,"SF Mono",Menlo,monospace; font-size:10px; color:#9A9384; }
  .grid.dark .art { border-color:#2E2A20; }
  .grid.dark .note, .grid.dark .nm { color:#A39B89; }
  .grid.dark figcaption .num { color:${DARK.copper}; }
  .minis.dark .mini { border-color:#2E2A20; }
  .minis.dark .mini span { color:#6F6858; }
  footer { margin-top:48px; font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif;
           font-size:11.5px; color:#9A9384; line-height:1.8; }
  code { font-family:ui-monospace,"SF Mono",Menlo,monospace; font-size:11px; }
</style></head>
<body>
  <header>
    <h1>SwiftInstall · 标志方案</h1>
    <div class="meta">10 concepts · 64×64 grid · light / dark</div>
  </header>

  <div class="grid">
    ${concepts.map((c) => tile(c, LIGHT, "#FBF8F1")).join("")}
  </div>

  <h2>小尺寸（32px / 16px）</h2>
  <div class="minis">
    ${concepts.map((c) => mini(c, LIGHT, 32, "#FBF8F1")).join("")}
  </div>
  <div class="minis" style="margin-top:14px">
    ${concepts.map((c) => mini(c, LIGHT, 16, "#FBF8F1")).join("")}
  </div>

  <h2>暗色底（同一枚标记的反白版本）</h2>
  <div class="grid dark">
    ${concepts.map((c) => tile(c, DARK, DARK.paper)).join("")}
  </div>

  <footer>
    亮色 骨纸 ${LIGHT.paper} · 铁墨 ${LIGHT.ink} · 氧化绿 ${LIGHT.moss} · 焦琥珀 ${LIGHT.copper}<br>
    暗色 底 ${DARK.paper} · 铁墨 ${DARK.ink} · 氧化绿 ${DARK.moss} · 焦琥珀 ${DARK.copper}<br>
    几何基于 64×64 网格、10px 安全边距、4px 主描边、圆头端点。矢量源文件在 <code>docs/logo/concepts/</code>。
  </footer>
</body></html>`;

writeFileSync(join(outDir, "sheet.html"), html, "utf8");
console.log("wrote", concepts.length, "concepts (light + dark) and sheet.html to", outDir);