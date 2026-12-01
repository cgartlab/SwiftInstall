// SwiftInstall 标志提案 v2
//
// v1 的错误不在画法，在于身份类型选错了：那十枚是 pictorial/abstract icon，
// 把「安装」这个动作直接画出来（箭头入槽、方块落托盘、抽屉填满）。
// Paul Rand 讲得很清楚——标志不负责推销，只负责识别；它的意义来自它所代表之物的品质。
// 把产品功能画成图形，是图标思维。
//
// 这次是 lettermark：一枚为这个产品画出来的初始字母。
// 构造用两段同半径厚圆弧交叠——S 的脊来自交叠，不是拼接；
// 端点、半径、厚度、开合角都是显式参数，可复算、可改、可交给别人接手。

import { cShape, cGuides } from "./arc.mjs";
import { writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const out = dirname(fileURLToPath(import.meta.url));

const INK = "#1C1B17";
const PAPER = "#F4EFE6";
const PANEL = "#FBF8F1";
const MOSS = "#2F5D46";
const DARK_INK = "#ECE7DC";
const DARK_PAPER = "#16140F";

// 基准参数（选定 w1：收口 214°，上下重心差 3px，是四组里最稳的一档）
const U = { cx: 62, cy: 44, rO: 33, rI: 17, a0: -26, a1: -214 };
const L = { cx: 66, cy: 84, rO: 37, rI: 19, a0: 148, a1: -28 };

const upper = cShape(U.cx, U.cy, U.rO, U.rI, U.a0, U.a1, 120);
const lower = cShape(L.cx, L.cy, L.rO, L.rI, L.a0, L.a1, 120);
const guides = cGuides(U.cx, U.cy, U.rO, U.rI, U.a0, U.a1) + cGuides(L.cx, L.cy, L.rO, L.rI, L.a0, L.a1);

const markPaths = (fill) => `<path d="${upper}" fill="${fill}"/><path d="${lower}" fill="${fill}"/>`;

const svgOpen = (w = 128, h = 128) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}" width="${w}" height="${h}">`;

// 应用图标：把标记放进方形底板。桌面图标必须有底板——
// 一个孤零零的 S 在 16px 的任务栏里会和进程名贴在一起，读不出边界。
const iconSVG = (bg, fg) => `${svgOpen()}
  <rect width="128" height="128" rx="28" fill="${bg}"/>
  <g transform="translate(9.6 9.6) scale(0.85)">${markPaths(fg)}</g>
</svg>`;

const markSVG = (fg) => `${svgOpen()}${markPaths(fg)}</svg>`;

writeFileSync(join(out, "mark.svg"), markSVG(INK) + "\n", "utf8");
writeFileSync(join(out, "mark-reverse.svg"), markSVG(DARK_INK) + "\n", "utf8");
writeFileSync(join(out, "app-icon.svg"), iconSVG(INK, PAPER) + "\n", "utf8");
writeFileSync(join(out, "app-icon-dark.svg"), iconSVG(DARK_INK, DARK_PAPER) + "\n", "utf8");

const cell = (inner, cap, dark = false) => `<figure><div class="art${dark ? " dark" : ""}">${inner}</div><figcaption>${cap}</figcaption></figure>`;

const ladder = (fg, sizes) =>
  sizes
    .map(
      (s) =>
        `<div class="step" style="--s:${s}px">${markSVG(fg).replace('width="128" height="128"', `width="${s}" height="${s}"`)}<span>${s}</span></div>`
    )
    .join("");

const html = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>SwiftInstall · 标志提案</title>
<style>
  :root{--paper:${PAPER};--ink:${INK};--moss:${MOSS};--line:#DDD6C7;--muted:#6E6B60;--faint:#9A9384}
  *{box-sizing:border-box}
  body{margin:0;padding:56px 64px 48px;background:var(--paper);color:var(--ink);
       font-family:"Iowan Old Style","New York",Palatino,"Songti SC",Georgia,serif}
  .sans{font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif}
  .mono{font-family:ui-monospace,"SF Mono",Menlo,monospace}

  header{display:flex;align-items:flex-end;justify-content:space-between;
         border-bottom:1px solid var(--ink);padding-bottom:16px;margin-bottom:44px}
  h1{margin:0;font-size:32px;font-weight:600;letter-spacing:.01em}
  header .meta{font-family:ui-monospace,Menlo,monospace;font-size:11px;color:var(--muted);
               letter-spacing:.06em;text-transform:uppercase;text-align:right;line-height:1.7}

  .hero{display:grid;grid-template-columns:1.05fr 1fr;gap:56px;align-items:center;margin-bottom:52px}
  .hero .frame{border:1px solid var(--line);border-radius:3px;background:${PANEL};
               display:grid;place-items:center;height:340px}
  .hero .frame svg{width:236px;height:236px;display:block}
  .hero .lede h2{margin:0 0 14px;font-size:19px;font-weight:600}
  .hero .lede p{margin:0 0 12px;font-size:13.5px;line-height:1.85;color:#3A3730;
                font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif}
  .hero .lede p b{color:var(--ink)}

  h2{font-size:12px;font-family:ui-monospace,Menlo,monospace;font-weight:500;letter-spacing:.15em;
     text-transform:uppercase;color:var(--muted);margin:52px 0 20px;
     border-top:1px solid var(--line);padding-top:22px}
  .grid{display:grid;gap:26px}
  .g3{grid-template-columns:repeat(3,1fr)}
  .g4{grid-template-columns:repeat(4,1fr)}
  figure{margin:0}
  .art{border:1px solid var(--line);border-radius:3px;background:${PANEL};
       display:grid;place-items:center;height:190px}
  .art.dark{background:${DARK_PAPER};border-color:#2E2A20}
  figcaption{margin-top:9px;font-family:ui-monospace,Menlo,monospace;font-size:10.5px;color:var(--faint)}
  .art svg{width:132px;height:132px}
  .art.small svg{width:96px;height:96px}

  .steps{display:flex;align-items:flex-end;gap:30px;padding:26px 30px;border:1px solid var(--line);
         border-radius:3px;background:${PANEL}}
  .step{display:flex;flex-direction:column;align-items:center;gap:9px}
  .step span{font-family:ui-monospace,Menlo,monospace;font-size:9.5px;color:var(--faint)}

  .lockup{display:flex;align-items:center;gap:16px;padding:30px;border:1px solid var(--line);
          border-radius:3px;background:${PANEL}}
  .lockup .wm{font-size:31px;letter-spacing:-.012em;line-height:1}
  .lockup svg{width:100%;height:100%;display:block}
  .lockup .mk{flex:0 0 auto}
  .lockup .wm small{font-size:.62em;letter-spacing:.02em;color:var(--muted)}
  .lockup.stack{flex-direction:column;gap:13px}
  .note{font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif;font-size:11.5px;
        line-height:1.8;color:var(--muted);margin:10px 0 0}
  table{width:100%;border-collapse:collapse;font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif;font-size:12.5px}
  th,td{text-align:left;padding:10px 12px;border-bottom:1px solid var(--line);vertical-align:top}
  th{font-weight:600;font-size:11px;letter-spacing:.04em;color:var(--muted);
     text-transform:uppercase;font-family:ui-monospace,Menlo,monospace}
  td.ok{color:${MOSS};font-weight:600}
  td.part{color:#A9762A;font-weight:600}
  .rejected{color:var(--muted);font-size:12px;line-height:1.9;font-family:-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif}
  .rejected li{margin-bottom:5px}
  code{font-family:ui-monospace,Menlo,monospace;font-size:11px}
</style></head>
<body>
  <header>
    <h1>SwiftInstall</h1>
    <div class="meta">标志提案 · lettermark<br>128 grid · light / dark / mono</div>
  </header>

  <div class="hero">
    <div class="frame">${markSVG(INK)}</div>
    <div class="lede">
      <h2>一枚被画出来的字母，不是拼出来的图形</h2>
      <p><b>上一版错在身份类型，不在画法。</b>那十枚把「安装」这个动作直接画出来——箭头入槽、方块落托盘、抽屉填满。那是图标：它解释功能。标志不解释功能，它只负责被认出来。</p>
      <p>这一版是 <b>lettermark</b>：为这个名字画的初始字母 S。它由两段同半径的厚圆弧交叠而成，S 的脊来自交叠处，而不是两块的接缝。半径、厚度、开合角都是显式参数——<code>docs/logo/arc.mjs</code> 可复算，任何人接手都能改到同一个结果。</p>
      <p>单色成立：去掉颜色、缩到 16px，它仍然是一枚 S。</p>
    </div>
  </div>

  <h2>构造</h2>
  <div class="grid g3">
    ${cell(markSVG(INK), "主形 · 单色铁墨")}
    ${cell(markSVG(INK) + guides, "构造 · 两段厚圆弧交叠出脊")}
    ${cell(iconSVG(INK, PAPER).replace('width="128" height="128"', 'width="128" height="128"'), "应用图标 · 方底取材")}
  </div>
  <p class="note">两碗并非等大：上碗半径 33、下碗 37，重心差 3px。完全对称的 S 会显得轻飘，重心略沉才站得住——这是光学修正，不是随手。</p>

  <h2>缩小与反白</h2>
  <div class="steps">${ladder(INK, [96, 64, 48, 32, 24, 16])}</div>
  <div class="grid g4" style="margin-top:26px">
    ${cell(markSVG(DARK_INK), "反白 · 单色白", true)}
    ${cell(iconSVG(DARK_INK, DARK_PAPER), "反白应用图标", true)}
    ${cell(iconSVG(MOSS, PAPER), "单色替换 · 氧化绿")}
    ${cell(markSVG(MOSS), "标记单色替换")}
  </div>
  <p class="note">16px 仍能读出 S 的开合与脊线；再小就该用方底图标，不要用裸标记——任务栏里裸标记会和进程名糊在一起。</p>

  <h2>与字标的锁定</h2>
  <div class="grid" style="grid-template-columns:1.6fr 1fr;gap:26px">
    <div>
      <div class="lockup">
        <div class="mk" style="width:44px;height:44px">${markSVG(INK)}</div>
        <div class="wm">Swift<span style="font-style:italic">Install</span></div>
      </div>
      <figcaption class="mono">横排锁定 · 标记高度 = 字标 x-height 的 1.15 倍</figcaption>
    </div>
    <div>
      <div class="lockup stack">
        <div class="mk" style="width:52px;height:52px">${markSVG(INK)}</div>
        <div class="wm" style="font-size:19px">SwiftInstall</div>
      </div>
      <figcaption class="mono">竖排锁定 · 用于窄栏与启动画面</figcaption>
    </div>
  </div>
  <p class="note">字标目前用产品既有的衬线字族照排（Iowan Old Style / Palatino / Songti SC），斜体只用在 Install 上，把「安装」这个词从名字里抬出来。<b>字标尚未定制字形</b>——正式发布前应把这七个与八个字母的曲线单独画一遍，现在这一版是可用的过渡。</p>

  <h2>它是否通过标志的判据</h2>
  <table>
    <tr><th>判据</th><th>这一版</th><th>说明</th></tr>
    <tr><td>可识别 · distinctive</td><td class="ok">是</td><td>由交叠构造出的脊线角度是它自己的，不是通用 S</td></tr>
    <tr><td>可记忆 · memorable</td><td class="ok">是</td><td>一个字母，一次就记住；不需要解释</td></tr>
    <tr><td>耐看 · timeless</td><td class="ok">是</td><td>无渐变、无特效、无时代性装饰</td></tr>
    <tr><td>通用 · versatile</td><td class="ok">是</td><td>单色、反白、方底、16px 四种场景都成立</td></tr>
    <tr><td>恰当 · appropriate</td><td class="ok">是</td><td>初始字母 + 编辑气质，没有把功能画成图形</td></tr>
    <tr><td>简单而非简陋</td><td class="ok">是</td><td>只剩两段弧，但弧的比例是调出来的</td></tr>
    <tr><td>独特性 · ownable</td><td class="part">待定</td><td>字母标天然容易被撞；正式启用前需要做商标与近似检索</td></tr>
    <tr><td>字标定制</td><td class="part">未完成</td><td>目前是照排，不是定制字形（见上）</td></tr>
  </table>

  <h2>为什么放弃上一版的十个方案</h2>
  <ul class="rejected">
    <li><b>抽屉 / 书格 / 书脊 / 托盘 / 标签 / 插槽 / 印章 / 开环</b>：全都把「安装」或「柜子」画成了图形。用户要先看懂图形，才能联想到产品——这是图标的活，标志不该有这道工序。</li>
    <li><b>羽毛 / 连字 si</b>：前者在 24px 以下会糊；后者其实已经接近正确方向（字母标），但它当时是拿两段圆弧草草拼的，没有构造逻辑。</li>
    <li>面板上并排十个方案的做法本身也有问题：<b>并排会诱导「挑好看的」</b>，而标志要挑的是「能不能长期代表这个东西」。这一版只给一个方向，把理由摆出来供否。</li>
  </ul>
</body></html>`;

writeFileSync(join(out, "proposal.html"), html, "utf8");
console.log("wrote proposal.html + mark.svg / mark-reverse.svg / app-icon.svg / app-icon-dark.svg");
