// 全站统一导航栏。
//
// 以前每个页面各有一套入口：主界面靠左侧栏的几个链接，子页面各自在顶部写
// 「← 返回」，还有的页面什么都没有——用户得记住"从哪儿进来的"，还得猜哪些
// 字能点。这里把四个一级区域固定成一条导航，所有页面共用，当前页高亮。
//
// 样式做成一个「分段切换」：四个入口在同一块浅底里成组出现，当前项浮起成卡片。
// 比一排裸文字更像可点的控件，也让「我在哪」一眼可见。
//
// 用固定定位 + 给 body 加内边距，避免改动各页面自己的布局（主界面是 grid，
// 子页面各有各的容器），一处注入、全站一致。
(() => {
  const items = [
    { href: "/", label: "安装清单", match: ["/"] },
    { href: "/store", label: "软件库", match: ["/store", "/toollists", "/swap", "/share"] },
    { href: "/audit", label: "环境体检", match: ["/audit"] },
    { href: "/health", label: "系统自检", match: ["/health"] },
    { href: "/settings", label: "设置", match: ["/settings"] },
  ];
  const NAV_H = 56;

  const path = (location.pathname || "/").replace(/\/+$/, "") || "/";
  const isActive = (it) =>
    it.match.some((m) => (m === "/" ? path === "/" : path === m || path.startsWith(m + "/")));

  const style = document.createElement("style");
  style.textContent = `
    body.appnav-on { padding-top: ${NAV_H}px !important; --nav-h: ${NAV_H}px; }
    /* 导航是唯一真正「玻璃」的表面：内容从它下面滚过，才有东西可折射。
       其余面板保持实心——玻璃用多了文字会糊，那是可读性问题，不是风格问题。 */
    .appnav {
      position: fixed; inset: 0 0 auto 0; height: ${NAV_H}px; z-index: 60;
      display: flex; align-items: center; gap: 20px;
      padding: 0 22px;
      background: color-mix(in srgb, var(--paper, #f4efe6) 72%, transparent);
      backdrop-filter: blur(18px) saturate(1.6);
      box-shadow: inset 0 1px 0 var(--glass-rim, rgba(255,255,255,.6));
      border-bottom: 1px solid color-mix(in srgb, var(--line, #ddd6c7) 72%, transparent);
      font-family: inherit;
    }
    /* Chromium（含 WebView2）才支持 backdrop-filter 里的 url()：叠加真正的折射。
       其它引擎会静默忽略这条，保留上面的纯模糊。 */
    @supports (-webkit-app-region: inherit) {
      .appnav { backdrop-filter: url(#sis-liquid) blur(2px) saturate(1.6); }
    }
    @media (prefers-color-scheme: dark) {
      .appnav { box-shadow: inset 0 1px 0 var(--glass-rim, rgba(255,255,255,.14)); }
    }
    .appnav .brand {
      display: flex; align-items: center; gap: 9px;
      font-weight: 600; font-size: 14px; letter-spacing: .012em;
      color: var(--ink, #1c1b17); text-decoration: none;
      white-space: nowrap; flex: none;
    }
    .appnav .brand img {
      width: 20px; height: 20px; display: block; border-radius: 5px;
    }

    /* 四个入口是一组控件，不是四段裸文字：同一块浅底 + 均匀间距 + 当前项浮起。 */
    .navseg {
      display: inline-flex; align-items: center; gap: 3px;
      padding: 3px;
      border-radius: 12px;
      background: color-mix(in srgb, var(--ink, #1c1b17) 4.5%, transparent);
      border: 1px solid color-mix(in srgb, var(--ink, #1c1b17) 7%, transparent);
    }
    .navseg a {
      display: inline-flex; align-items: center; justify-content: center;
      height: 30px; padding: 0 15px;
      border-radius: 9px;
      border: 1px solid transparent;
      text-decoration: none;
      font-size: 13px; letter-spacing: .012em;
      color: var(--faint, #6b6659);
      transition: background-color .16s ease, color .16s ease, box-shadow .16s ease, border-color .16s ease;
    }
    .navseg a:hover {
      color: var(--ink, #1c1b17);
      background: color-mix(in srgb, var(--ink, #1c1b17) 6%, transparent);
    }
    .navseg a:active { transform: translateY(0.5px); }
    .navseg a:focus-visible {
      outline: 2px solid var(--moss, #2f5d46);
      outline-offset: 2px;
    }
    .navseg a.on {
      color: var(--moss, #2f5d46);
      font-weight: 600;
      background: var(--paper, #f4efe6);
      border-color: color-mix(in srgb, var(--moss, #2f5d46) 20%, transparent);
      box-shadow: 0 1px 2.5px color-mix(in srgb, var(--ink, #1c1b17) 14%, transparent);
    }
    .navseg a.on:hover { color: var(--moss, #2f5d46); }

    .appnav .slot { display: flex; align-items: center; gap: 8px; margin-left: auto; }

    @media (prefers-color-scheme: dark) {
      .appnav { background: color-mix(in srgb, var(--paper, #16140f) 92%, transparent); }
      .navseg { background: color-mix(in srgb, #fff 6%, transparent); border-color: color-mix(in srgb, #fff 9%, transparent); }
      .navseg a:hover { background: color-mix(in srgb, #fff 8%, transparent); }
      .navseg a.on {
        background: color-mix(in srgb, #fff 15%, var(--paper, #16140f));
        border-color: color-mix(in srgb, var(--moss, #7fb08f) 35%, transparent);
        box-shadow: 0 1px 3px rgba(0, 0, 0, .55);
      }
    }
    @media (max-width: 720px) {
      .appnav { gap: 12px; padding: 0 12px; }
      .appnav .brand span { display: none; }
      .navseg a { padding: 0 10px; font-size: 12.5px; }
    }
  `;
  document.head.appendChild(style);

  // 液态玻璃的折射滤镜：噪声 → 柔化 → 位移（与 iOS 26 的 Liquid Glass 同一套思路）。
  // 参数刻意压得很轻（scale 10）：导航条上的折射要「几乎察觉不到」，
  // 一旦强到能看见，就从材质变成了特效。
  const svgNS = "http://www.w3.org/2000/svg";
  const defs = document.createElementNS(svgNS, "svg");
  defs.setAttribute("width", "0");
  defs.setAttribute("height", "0");
  defs.setAttribute("aria-hidden", "true");
  defs.style.cssText = "position:absolute;width:0;height:0;overflow:hidden";
  defs.innerHTML =
    '<filter id="sis-liquid" x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">' +
    '<feTurbulence type="fractalNoise" baseFrequency=".008 .016" numOctaves="2" seed="7" result="noise"/>' +
    '<feGaussianBlur in="noise" stdDeviation="2" result="soft"/>' +
    '<feDisplacementMap in="SourceGraphic" in2="soft" scale="10" xChannelSelector="R" yChannelSelector="G"/>' +
    "</filter>";
  document.body.appendChild(defs);

  const header = document.createElement("header");
  header.className = "appnav";
  header.setAttribute("role", "navigation");
  header.setAttribute("aria-label", "主导航");

  const brand = document.createElement("a");
  brand.className = "brand";
  brand.href = "/";
  const mark = document.createElement("img");
  mark.src = "/favicon.ico";
  mark.alt = "";
  const word = document.createElement("span");
  word.textContent = "SwiftInstall";
  brand.append(mark, word);

  const nav = document.createElement("nav");
  nav.className = "navseg";
  for (const it of items) {
    const a = document.createElement("a");
    a.href = it.href;
    a.textContent = it.label;
    if (isActive(it)) {
      a.className = "on";
      a.setAttribute("aria-current", "page");
    }
    nav.appendChild(a);
  }
  const slot = document.createElement("div");
  slot.className = "slot";
  slot.id = "navSlot";

  header.append(brand, nav, slot);
  document.body.insertBefore(header, document.body.firstChild);
  document.body.classList.add("appnav-on");

  // 迁移：各页面旧的「← 返回」条已被导航取代，隐藏掉避免出现两套入口。
  document.querySelectorAll(".top").forEach((el) => el.remove());
})();
