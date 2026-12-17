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
    { href: "/", label: "nav.library", match: ["/"] },
    { href: "/store", label: "nav.discover", match: ["/store", "/toollists", "/swap", "/share"] },
    { href: "/audit", label: "nav.scan", match: ["/audit"] },
    { href: "/health", label: "nav.health", match: ["/health"] },
    { href: "/settings", label: "nav.settings", match: ["/settings"] },
  ];
  const t = (window.sisI18n && window.sisI18n.t) || ((k) => k);
  const NAV_H = 56;

  const path = (location.pathname || "/").replace(/\/+$/, "") || "/";
  const isActive = (it) =>
    it.match.some((m) => (m === "/" ? path === "/" : path === m || path.startsWith(m + "/")));

  const style = document.createElement("style");
  style.textContent = `
    /* 导航是固定定位，body 必须让出它的高度。
       主界面与子页面的让位量不同：主界面的内容区就是导航正下方（.app 自己算高度），
       子页面则要额外留一点呼吸空间，否则标题会贴着导航底边（share.html 原本
       body 有 24px 内边距，被统一覆盖后会正好贴边）。 */
    body.appnav-on { --nav-h: ${NAV_H}px; }
    body.appnav-main { padding-top: ${NAV_H}px !important; }
    body.appnav-page { padding-top: calc(var(--nav-h) + 24px) !important; }
    /* 导航是唯一真正「玻璃」的表面：内容从它下面滚过，才有东西可折射。
       其余面板保持实心——玻璃用多了文字会糊，那是可读性问题，不是风格问题。 */
    .appnav {
      position: fixed; inset: 0 0 auto 0; height: ${NAV_H}px; z-index: var(--z-nav, 60);
      display: flex; align-items: center; gap: 20px;
      padding: 0 24px;
      background: color-mix(in srgb, var(--paper, #f4efe6) var(--glass-tint, 72%), transparent);
      backdrop-filter: blur(var(--glass-blur, 18px)) saturate(1.6);
      box-shadow: inset 0 1px 0 var(--glass-rim, rgba(255,255,255,.6));
      border-bottom: 1px solid color-mix(in srgb, var(--line, #ddd6c7) 72%, transparent);
      font-family: inherit;
    }
    /* Chromium（含 WebView2）才支持 backdrop-filter 里的 url()：叠加真正的折射。
       其它引擎会静默忽略这条，保留上面的纯模糊。 */
    @supports (-webkit-app-region: inherit) {
      .appnav { backdrop-filter: url(#sis-liquid) blur(2px) saturate(1.6); }
    }
    /* 用户关掉透明效果时不做玻璃：模糊在「降低透明度」下只会更糊。 */
    @media (prefers-reduced-transparency: reduce) {
      .appnav { background: var(--paper, #f4efe6); backdrop-filter: none; }
    }
    @media (prefers-color-scheme: dark) {
      .appnav { box-shadow: inset 0 1px 0 var(--glass-rim, rgba(255,255,255,.14)); }
    }
    .appnav .brand {
      display: flex; align-items: center; gap: 8px;
      font-weight: 600; font-size: 14px; letter-spacing: .012em;
      color: var(--ink, #1c1b17); text-decoration: none;
      white-space: nowrap; flex: none;
    }
    /* 品牌标用官方原图，圆角 0：favicon 本身就是圆角方块（32px 图里自带 ≈7px
       圆角，缩到 20px 显示 ≈4.4px）。再叠 5px 的 CSS 圆角会切进原图已经柔化的
       四角，边缘出现一圈被削掉的硬边——与 .pkg-icon 那条「不裁圆角」规则同源。 */
    .appnav .brand img {
      width: 20px; height: 20px; display: block; border-radius: 0;
    }

    /* 四个入口是一组控件，不是四段裸文字：同一块浅底 + 均匀间距 + 当前项浮起。 */
    .navseg {
      display: inline-flex; align-items: center; gap: 4px;
      padding: 4px;
      border-radius: var(--r-card, 12px);
      background: color-mix(in srgb, var(--ink, #1c1b17) 4.5%, transparent);
      border: 1px solid color-mix(in srgb, var(--ink, #1c1b17) 7%, transparent);
    }
    /* 导航切换是键盘可达的高频动作（Tab + Enter），按 BRIEF 第六节不加位移/缩放：
       只过渡颜色与背景。按下与悬停都用颜色反馈，动效留给指针的那一侧。 */
    .navseg a {
      display: inline-flex; align-items: center; justify-content: center;
      height: 30px; padding: 0 16px;
      border-radius: var(--r-sm, 8px);
      border: 1px solid transparent;
      text-decoration: none;
      font-size: 13px; letter-spacing: .012em;
      color: var(--faint, #6b6659);
      transition: background-color var(--dur-fast, 180ms) var(--ease-out, cubic-bezier(.23,1,.32,1)),
                  color var(--dur-fast, 180ms) var(--ease-out, cubic-bezier(.23,1,.32,1)),
                  border-color var(--dur-fast, 180ms) var(--ease-out, cubic-bezier(.23,1,.32,1));
    }
    .navseg a:active { background: color-mix(in srgb, var(--ink, #1c1b17) 9%, transparent); }
    .navseg a:focus-visible {
      outline: 2px solid var(--moss, #2f5d46);
      outline-offset: 2px;
    }
    .navseg a.on {
      color: var(--moss, #2f5d46);
      font-weight: 600;
      background: var(--paper, #f4efe6);
      border-color: color-mix(in srgb, var(--moss, #2f5d46) 20%, transparent);
      box-shadow: 0 1px 2px color-mix(in srgb, var(--ink, #1c1b17) 14%, transparent);
    }
    @media (hover: hover) and (pointer: fine) {
      .navseg a:hover {
        color: var(--ink, #1c1b17);
        background: color-mix(in srgb, var(--ink, #1c1b17) 6%, transparent);
      }
      .navseg a.on:hover { color: var(--moss, #2f5d46); }
      @media (prefers-color-scheme: dark) {
        .navseg a:hover { background: color-mix(in srgb, #fff 8%, transparent); }
      }
    }

    .appnav .slot { display: flex; align-items: center; gap: 8px; margin-left: auto; }

    @media (prefers-color-scheme: dark) {
      .appnav { background: color-mix(in srgb, var(--paper, #16140f) 92%, transparent); }
      .navseg { background: color-mix(in srgb, #fff 6%, transparent); border-color: color-mix(in srgb, #fff 9%, transparent); }
      .navseg a.on {
        background: color-mix(in srgb, #fff 15%, var(--paper, #16140f));
        border-color: color-mix(in srgb, var(--moss, #7fb08f) 35%, transparent);
        box-shadow: 0 1px 2px rgba(0, 0, 0, .55);
      }
    }
    /* 设置页手动选「深色」时也要生效：styles.css 的深色令牌有「系统深色」与
       「手动深色」两份，导航这边以前只做了前一份。 */
    :root[data-theme="dark"] .appnav { background: color-mix(in srgb, var(--paper, #16140f) 92%, transparent); }
    :root[data-theme="dark"] .navseg {
      background: color-mix(in srgb, #fff 6%, transparent);
      border-color: color-mix(in srgb, #fff 9%, transparent);
    }
    :root[data-theme="dark"] .navseg a.on {
      background: color-mix(in srgb, #fff 15%, var(--paper, #16140f));
      border-color: color-mix(in srgb, var(--moss, #7fb08f) 35%, transparent);
      box-shadow: 0 1px 2px rgba(0, 0, 0, .55);
    }
    /* 语言切换：和导航同处一条玻璃条，但视觉上更轻——它是辅助动作，不该和
       五个一级入口抢注意力。 */
    .appnav .langsw {
      margin-left: auto; flex: none;
      height: 30px; padding: 0 12px;
      border: 1px solid var(--line, #ddd6c7);
      border-radius: 999px;
      background: color-mix(in srgb, var(--panel, #fbf8f1) 70%, transparent);
      color: var(--muted, #6e6b60);
      font: inherit; font-size: 12.5px; cursor: pointer;
      transition: color .15s, border-color .15s;
    }
    .appnav .langsw:hover { color: var(--ink, #1c1b17); border-color: var(--moss, #2f5d46); }
    :root[data-theme="dark"] .appnav .langsw {
      background: color-mix(in srgb, #fff 6%, transparent);
      border-color: color-mix(in srgb, #fff 12%, transparent);
    }
    @media (max-width: 720px) {
      .appnav { gap: 12px; padding: 0 12px; }
      .appnav .brand span { display: none; }
      /* 五个入口在 375px 宽的手机上放不下：让分段控件自己横向滚，
         而不是把整页顶出一条横向滚动条。 */
      .navseg { flex: 0 1 auto; min-width: 0; overflow-x: auto; }
      .navseg::-webkit-scrollbar { display: none; }
      .navseg a { padding: 0 12px; font-size: 12.5px; flex: none; }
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
  // header 保持 banner 地标：给它加 role=navigation 会和里面那个 <nav> 撞成两个导航地标。
  header.setAttribute("aria-label", "SwiftInstall");

  const brand = document.createElement("a");
  brand.className = "brand";
  brand.href = "/";
  // 牌子上的文字被 CSS 隐藏了（.appnav .brand span { display: none }），
  // 图片又是装饰性的 alt=""，于是这个链接的可访问名称是空的——读屏器只念
  // 「链接」。补一个显式名称。
  brand.setAttribute("aria-label", "SwiftInstall 首页");
  const mark = document.createElement("img");
  mark.src = "/favicon.ico";
  mark.alt = "";
  const word = document.createElement("span");
  word.textContent = "SwiftInstall";
  brand.append(mark, word);

  const nav = document.createElement("nav");
  nav.className = "navseg";
  nav.setAttribute("aria-label", t("nav.rail"));
  for (const it of items) {
    const a = document.createElement("a");
    a.href = it.href;
    a.textContent = t(it.label);
    if (isActive(it)) {
      a.className = "on";
      a.setAttribute("aria-current", "page");
    }
    nav.appendChild(a);
  }
  const slot = document.createElement("div");
  slot.className = "slot";
  slot.id = "navSlot";

  // 语言切换：按钮上显示**另一种**语言的名字（当前是中文就显示 English）。
  // 不做下拉——只有两种语言，一次点击比一个菜单更直接。
  const langBtn = document.createElement("button");
  langBtn.type = "button";
  langBtn.className = "langsw";
  function renderLangBtn() {
    const cur = (window.sisI18n && window.sisI18n.getLang && window.sisI18n.getLang()) || "zh-CN";
    langBtn.textContent = cur === "en" ? "中文" : "English";
    langBtn.setAttribute("aria-label", t("lang.switch"));
    langBtn.title = t("lang.switch");
  }
  langBtn.addEventListener("click", () => {
    if (!window.sisI18n || !window.sisI18n.setLang) return;
    const cur = window.sisI18n.getLang();
    window.sisI18n.setLang(cur === "en" ? "zh-CN" : "en");
  });

  header.append(brand, nav, slot, langBtn);
  renderLangBtn();
  // 语言切换后重绘导航文字（setLang 会派发 sis:langchange）。
  document.addEventListener("sis:langchange", () => {
    for (const a of nav.children) {
      const it = items.find((x) => x.href === a.getAttribute("href"));
      if (it) a.textContent = t(it.label);
    }
    nav.setAttribute("aria-label", t("nav.rail"));
    renderLangBtn();
  });
  // 插在跳转链接**之后**：跳转链接必须是页面第一个 Tab 停靠点，
  // 否则「跳到操作栏」就没意义了（键盘用户先被导航栏拦一次）。
  const skip = document.querySelector(".skip-link");
  document.body.insertBefore(header, skip ? skip.nextSibling : document.body.firstChild);
  document.body.classList.add("appnav-on");
  // 主界面 / 子页面的让位量不同，见样式里 body.appnav-main 与 body.appnav-page 的注释。
  document.body.classList.add(path === "/" ? "appnav-main" : "appnav-page");

  // 迁移：各页面旧的「← 返回」条已被导航取代，隐藏掉避免出现两套入口。
  document.querySelectorAll(".top").forEach((el) => el.remove());
})();
