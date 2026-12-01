// 全站统一导航栏。
//
// 以前每个页面各有一套入口：主界面靠左侧栏的几个链接，子页面各自在顶部写
// 「← 返回」，还有的页面什么都没有——用户得记住"从哪儿进来的"，还得猜哪些
// 字能点。这里把四个一级区域固定成一条导航，所有页面共用，当前页高亮。
//
// 用固定定位 + 给 body 加内边距，避免改动各页面自己的布局（主界面是 grid，
// 子页面各有各的容器），一处注入、全站一致。
(() => {
  const items = [
    { href: "/", label: "安装清单", match: ["/"] },
    { href: "/store", label: "软件库", match: ["/store", "/toollists", "/swap", "/share"] },
    { href: "/audit", label: "环境体检", match: ["/audit"] },
    { href: "/health", label: "系统自检", match: ["/health"] },
  ];
  const NAV_H = 52;

  const path = (location.pathname || "/").replace(/\/+$/, "") || "/";
  const isActive = (it) =>
    it.match.some((m) => (m === "/" ? path === "/" : path === m || path.startsWith(m + "/")));

  const style = document.createElement("style");
  style.textContent = `
    body.appnav-on { padding-top: ${NAV_H}px !important; }
    .appnav {
      position: fixed; inset: 0 0 auto 0; height: ${NAV_H}px; z-index: 60;
      display: flex; align-items: center; gap: 4px;
      padding: 0 18px;
      background: var(--paper, #f4efe6);
      border-bottom: 1px solid var(--line, #ddd6c7);
      font-family: inherit;
    }
    .appnav .brand {
      display: flex; align-items: center; gap: 8px;
      font-weight: 600; font-size: 14px; letter-spacing: .01em;
      color: var(--ink, #1c1b17); text-decoration: none; margin-right: 14px;
      white-space: nowrap;
    }
    .appnav .brand img { width: 18px; height: 18px; display: block; }
    .appnav nav { display: flex; align-items: center; gap: 2px; flex: 1; }
    .appnav nav a {
      display: inline-flex; align-items: center; height: 32px; padding: 0 12px;
      border-radius: 8px; text-decoration: none;
      color: var(--faint, #6b6659); font-size: 13.5px;
      border: 1px solid transparent;
    }
    .appnav nav a:hover { background: var(--tile, #ebe4d6); color: var(--ink, #1c1b17); }
    .appnav nav a.on {
      color: var(--moss, #2f5d46); font-weight: 600;
      background: color-mix(in srgb, var(--moss, #2f5d46) 10%, transparent);
      border-color: color-mix(in srgb, var(--moss, #2f5d46) 22%, transparent);
    }
    .appnav .slot { display: flex; align-items: center; gap: 8px; margin-left: auto; }
    @media (prefers-color-scheme: dark) {
      .appnav { background: var(--paper, #16140f); border-bottom-color: var(--line, #2a271f); }
    }
  `;
  document.head.appendChild(style);

  const header = document.createElement("header");
  header.className = "appnav";
  header.setAttribute("role", "navigation");

  const brand = document.createElement("a");
  brand.className = "brand";
  brand.href = "/";
  const mark = document.createElement("img");
  mark.src = "/favicon.ico";
  mark.alt = "";
  brand.append(mark, document.createTextNode("SwiftInstall"));

  const nav = document.createElement("nav");
  for (const it of items) {
    const a = document.createElement("a");
    a.href = it.href;
    a.textContent = it.label;
    if (isActive(it)) a.className = "on";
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
