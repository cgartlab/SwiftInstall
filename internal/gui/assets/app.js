"use strict";

const $ = (id) => document.getElementById(id);

// t / tf 取界面文案。i18n.js 没加载时退回原样返回 key——宁可显示 key 也不要
// 抛异常把整页搞挂（上一轮 nav.js 就是因为初始化顺序报错，导航整个不渲染）。
// 注意：这里必须是**调用时查找**，不能把 window.sisI18n.t 捕获成常量。
// app.js 在 i18n.js 之前加载时，捕获到的是回退函数，之后永远返回 key——
// 实测就是这个问题：按钮的 title 和「已选 N / 共 M 项」显示成 bar.pickFirstInstall。
const t = (k) => (window.sisI18n ? window.sisI18n.t(k) : k);
const tf = (k, v) => (window.sisI18n ? window.sisI18n.tf(k, v) : k);
const catName = (n) => (window.sisI18n ? window.sisI18n.cat(n) : n);

// esc 把任何要拼进 innerHTML 的外部文本转义掉。
// 搜索词、后端返回的 error/hint 都是外部输入，直接插进模板串等于把它们当 HTML 执行。
function esc(s) {
  return String(s == null ? "" : s)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

// fetchT 给请求加一个超时。
//
// 后端卡住（winget 卡死、磁盘忙）时 fetch 会一直挂着，按钮就永远停在
// 「正在生成计划…」——用户唯一能做的是刷新页面。有了超时至少能给出失败提示。
// jsonOK 把「非 2xx」当失败。
//
// 全站以前都是 `.then(r => r.json())`：5xx 的响应体是合法 JSON，json() 不抛，
// 于是服务端错误被当成「空结果」渲染——/api/status 挂了显示「全都未安装」、
// /api/outdated 挂了显示「没有可更新」、/api/search 挂了显示「没搜到」。
// 三种都是误导，而且界面上没有任何提示。
async function jsonOK(resp) {
  if (resp.ok) return resp.json();
  let detail = "";
  try {
    const j = await resp.json();
    if (j && j.error) detail = String(j.error);
  } catch (_) {}
  throw new Error(detail || "服务返回 HTTP " + resp.status);
}
async function fetchT(url, opts, ms) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), ms);
  try {
    return await fetch(url, Object.assign({}, opts || {}, { signal: ctl.signal }));
  } finally {
    clearTimeout(timer);
  }
}

// Windows 键盘上没有 ⌘ 键，把命令面板的标注改成 Ctrl+K；macOS 保持 ⌘K。
// 写死在 HTML 里对一半用户是错的标注——按钮上写着「⌘K」，他按 Ctrl+K 才是对的。
function applyModifierLabel() {
  const isMac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
  const btn = document.getElementById("cmdkBtn");
  const kbd = document.getElementById("kbdCmd");
  // 两个平台都要写：HTML 里的默认值只对 Windows 成立，Mac 上写「Ctrl K」是错的。
  if (btn) btn.textContent = isMac ? "⌘K" : "Ctrl K";
  if (kbd) kbd.textContent = isMac ? "⌘K" : "Ctrl+K";
}
const state = {
  packages: [],
  installed: {},
  selected: new Set(),
  query: "",
  statusLoaded: false,
  running: false,
  planning: false, // 正在向后端要安装计划（要问包管理器，实测 53 项约 2 秒）
  statusWarned: false, // 安装状态取不到只提醒一次，不刷屏
  source: "", // 当前清单来源，作已安装状态缓存的键（换清单/预设后不串台）
};

/* Package id -> icon slug in the embedded /icons/*.svg set. Packages absent
   from this map (or whose icon fails to load) get a coloured letter tile. */
const ICONS = {
  git: "git",
  gh: "github",
  "python@3.12": "python",
  node: "nodedotjs",
  pnpm: "pnpm",
  go: "go",
  bat: "bat",
  htop: "htop",
  neovim: "neovim",
  tmux: "tmux",
  zsh: "zsh",
  starship: "starship",
  "visual-studio-code": "vscode",
  iterm2: "iterm2",
  figma: "figma",
  krita: "krita",
  blender: "blender",
  "unity-hub": "unity",
  telegram: "telegram",
  wechat: "wechat",
  notion: "notion",
  obsidian: "obsidian",
  raycast: "raycast",
  loop: "loop",
  steam: "steam",
  scrcpy: "android",
  "squirrel-app": "rime",
  mas: "appstore",
};

const MONO_HUES = [255, 210, 152, 12, 340, 280, 190, 96, 30];
function monoColor(id) {
  let h = 0;
  for (let i = 0; i < id.length; i++) h = (h * 31 + id.charCodeAt(i)) >>> 0;
  return `hsl(${MONO_HUES[h % MONO_HUES.length]}, 52%, 48%)`;
}
function monoText(id) {
  if (id.startsWith("font-")) return "Aa";
  const c = id.replace(/[^a-z0-9]/gi, "");
  return (c[0] || "?").toUpperCase();
}

// makeIcon 取软件的真实图标。
//
// 三级：内置的少量本地图标（最快、离线可用）→ /api/icon（服务端下载并缓存到
// 磁盘，来自开源图标库）→ 字母色块（最后的兜底）。
// 以前一律用字母色块：一屏几十个彩色首字母，既认不出是什么软件，也不好看。
// 图标 URL 统一带缓存版本号。
//
// /api/icon 的响应是 max-age 7 天：设置页「清空图标缓存」只清了服务端磁盘，
// 浏览器的 HTTP 缓存还会让用户看到旧图，等于云端更新了本地也拿不到。
// 清空时把版本号写进 localStorage（同源跨页面共享），这里读它拼进 URL，
// 版本一变 URL 就变，浏览器缓存自然失效。
function iconCacheV() {
  try { return localStorage.getItem("sis.iconCacheV") || "0"; }
  catch (_) { return "0"; }
}

function iconURL(id, name) {
  return "/api/icon?v=" + iconCacheV() +
    "&id=" + encodeURIComponent(id) +
    "&name=" + encodeURIComponent(name || "");
}

// 图标批量预取。
//
// 以前每行各发一个 /api/icon：浏览器对同一 host 只开 6 条连接，而冷缓存时
// 每个请求要查图标库、约 2 秒——53 个串下来十几二十秒。改成一次 POST 拿全部
// 结果（服务端并发解析），墙钟时间降到一个请求那么长。
//
// 关键取舍：先画字母块、图标到了再替换。否则批量请求还没回来时，53 行全是
// 空白方块——比慢更难看。
let iconQueue = [];
let iconFlushTimer = 0;

function queueIcon(icon, id, name) {
  iconQueue.push({ icon: icon, id: id, name: name });
  clearTimeout(iconFlushTimer);
  iconFlushTimer = setTimeout(flushIcons, 30);
}

// iconElFor 按包 id 找当前 DOM 里的图标容器。
//
// 批量请求要 1–2 秒，这期间列表会因 /api/status 返回而重绘一次，排队时保存的
// icon 元素已经脱离文档。以前就是靠 `it.icon.isConnected` 判断，于是整批结果
// 被丢弃——实测 53 行永远停在字母块（imgs=0 mono=53），但请求确实发出去了。
// 所以按 id 去当前 DOM 里找，而不是用排队时的引用。
function iconElFor(id) {
  try {
    const row = document.querySelector('#list .row[data-id="' + CSS.escape(id) + '"]');
    return row ? row.querySelector(".pkg-icon") : null;
  } catch (_) {
    return null;
  }
}
// 图标缓存：id -> data URL，落在 localStorage 里。
//
// 批量接口第一次要 2 秒左右（少数图标要联网解析），而列表在打开窗口、搜索、
// 切清单、刷新状态时都会重跑 render()。只放内存的话，每次打开窗口又要重新取
// 一遍——用户看到的就是「图标又下载了一遍」。存进 localStorage 之后，同一个
// 缓存版本下只有第一次会真的发请求。
// 「清空图标缓存」会改 sis.iconCacheV，key 跟着变，旧缓存自然失效。
const ICON_CACHE_MAX = 2 * 1024 * 1024; // 超过 2MB 不落盘，避免撑爆配额
const iconCache = new Map();
let iconCacheDirty = false;
let iconCacheTimer = 0;

function iconCacheKey() { return "sis.icons." + iconCacheV(); }

// 只保留当前版本的缓存条目。
//
// 每次「清空图标缓存」都会把 sis.iconCacheV 改成一个新值，于是 iconCacheKey()
// 变了，旧 key 再也读不到——但 localStorage 里还占着位置。一个版本约 24 张图、
// 上百 KB，清几次就把配额占满；配额满之后 iconCacheSave 抛异常被 catch 吞掉，
// 持久化静默失效，「下载一次下次直接出来」也就跟着失效。
// 所以每次读写之前顺手清掉别的版本。
function iconCachePurgeOld() {
  try {
    const cur = iconCacheKey();
    const drop = [];
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k && k.indexOf("sis.icons.") === 0 && k !== cur) drop.push(k);
    }
    for (let i = 0; i < drop.length; i++) localStorage.removeItem(drop[i]);
  } catch (_) {
    // 隐私模式下 localStorage 可能不可用，忽略即可。
  }
}
function iconCacheLoad() {
  iconCachePurgeOld();
  try {
    const raw = localStorage.getItem(iconCacheKey());
    if (!raw) return;
    const obj = JSON.parse(raw);
    for (const k in obj) if (typeof obj[k] === "string") iconCache.set(k, obj[k]);
  } catch (_) {
    // 读不出来（隐私模式、坏数据）就当没有，功能照常。
  }
}

function iconCacheSave() {
  if (!iconCacheDirty) return;
  iconCacheDirty = false;
  iconCachePurgeOld();
  try {
    const obj = {};
    for (const [k, v] of iconCache) obj[k] = v;
    const raw = JSON.stringify(obj);
    if (raw.length <= ICON_CACHE_MAX) localStorage.setItem(iconCacheKey(), raw);
  } catch (_) {
    // 配额满或被禁用：放弃持久化，本次会话内仍走内存缓存。
  }
}

// 空字符串表示「这个包确认没有图标」，也要记住——否则每次打开窗口
// 都要为它再发一次请求（服务端回 1×1 占位图，肉眼看不见但确实是请求）。
function iconCacheSet(id, data) {
  if (iconCache.get(id) === data) return;
  iconCache.set(id, data);
  iconCacheDirty = true;
  clearTimeout(iconCacheTimer);
  iconCacheTimer = setTimeout(iconCacheSave, 400);
}

iconCacheLoad();

async function flushIcons() {
  const batch = iconQueue;
  iconQueue = [];
  if (!batch.length) return;

  // 同一份清单里可能有重复 ID，先去掉再请求。
  const uniq = new Map();
  for (const it of batch) if (!uniq.has(it.id)) uniq.set(it.id, it);
  const items = Array.from(uniq.values()).map(function (it) {
    return { id: it.id, name: it.name };
  });

  let icons = {};
  try {
    const r = await fetchT(
      "/api/icons",
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ items: items }),
      },
      60000
    );
    if (r.ok) icons = (await r.json()).icons || {};
  } catch (_) {
    // 批量失败不要紧：下面退回逐个请求，行为与以前一致。
  }

  // 先把拿到的存进缓存：即使对应的行已被重绘掉，下一轮重绘也能直接用，
  // 不必再发一次请求。这就是「下载一次，下次直接出来」。
  for (const id in icons) {
    if (icons[id] && icons[id].data) iconCacheSet(id, icons[id].data);
  }

  for (const it of batch) {
    // 排队时的元素可能已经因重绘脱离 DOM；这种情况按 id 去当前 DOM 里找。
    const el = it.icon.isConnected ? it.icon : iconElFor(it.id);
    // 已经贴过图的别再贴一张：同一行可能被多次重绘，每次都会走到这里。
    if (!el || el.querySelector("img")) continue;
    const hit = icons[it.id];
    const src = hit && hit.data ? hit.data : iconURL(it.id, it.name);
    const img = document.createElement("img");
    img.alt = "";
    img.decoding = "async";
    img.src = src;
    el.appendChild(img);
    img.addEventListener("load", () => {
      if (img.naturalWidth <= 1 || img.naturalHeight <= 1) {
        img.remove();
        return;
      }
      // 换成真图标：去掉字母块（只删文本节点，别把 img 也删了）。
      el.classList.remove("mono");
      el.style.background = "";
      Array.from(el.childNodes).forEach((n) => {
        if (n.nodeType === 3) n.remove();
      });
    });
    img.addEventListener("error", () => { img.remove(); iconCacheSet(it.id, ""); });
    img.addEventListener("load", () => {
      // 服务端未命中会回 1×1 占位图：这也是「没有图标」，记下来别再问。
      if (img.naturalWidth <= 1 || img.naturalHeight <= 1) iconCacheSet(it.id, "");
    });
  }
  // 给自动化检查一个「图标已全部挂上」的信号（test/browser/console-check.mjs 用）。
  window.__sisIconFlush = (window.__sisIconFlush || 0) + 1;
}

function makeIcon(p) {
  const icon = document.createElement("span");
  icon.className = "pkg-icon";
  const fallback = () => {
    icon.classList.add("mono");
    icon.textContent = monoText(p.id);
    icon.style.background = monoColor(p.id);
  };
  const slug = ICONS[p.id];
  if (slug) {
    const img = document.createElement("img");
    img.alt = "";
    img.loading = "lazy";
    // 与 store 页保持一致：异步解码，避免 53 行同时解码时卡住主线程。
    img.decoding = "async";
    img.addEventListener("error", () => {
      img.remove();
      fallback();
    });
    // 服务端未命中时回 1×1 占位图（而不是 404，避免控制台噪音）。
    img.addEventListener("load", () => {
      if (img.naturalWidth <= 1 || img.naturalHeight <= 1) {
        img.remove();
        fallback();
      }
    });
    img.src = `/icons/${slug}.svg`;
    icon.appendChild(img);
    return icon;
  }
  // 缓存里有就直接用，不排队、不请求。
  const cachedIcon = iconCache.get(p.id);
  if (cachedIcon === "") {
    // 确认过没有图标：直接字母块，不再请求。
    fallback();
    return icon;
  }
  if (cachedIcon) {
    const ci = document.createElement("img");
    ci.alt = "";
    ci.decoding = "async";
    ci.src = cachedIcon;
    ci.addEventListener("load", () => {
      if (ci.naturalWidth <= 1) return;
      icon.classList.remove("mono");
      icon.style.background = "";
      Array.from(icon.childNodes).forEach((n) => { if (n.nodeType === 3) n.remove(); });
    });
    ci.addEventListener("error", () => ci.remove());
    icon.appendChild(ci);
    return icon;
  }
  // 没有内置 SVG：先给字母块，批量接口回来再换成真图标。
  fallback();
  queueIcon(icon, p.id, p.name || "");
  return icon;
}

/* ---------------- sis:// 导入 ---------------- */

// 网页上的「导入这份清单」会用 sis:// 唤起客户端，客户端把链接放进首屏 URL。
// 这里负责把清单拉下来导入，然后提示用户去「软件库 / 精选清单」里看。
async function handleProtocolImport() {
  const link = new URLSearchParams(location.search).get("import");
  if (!link) return;
  // 从 sis://import?url=<encoded> 里取出真正的清单地址
  let target = "";
  try {
    const q = link.slice(link.indexOf("?") + 1);
    target = new URLSearchParams(q).get("url") || "";
  } catch (e) {
    target = "";
  }
  if (!target) {
    toast("这个导入链接里没有清单地址：链接可能被截断了。下一步：回网页重新点一次「导入这份清单」。");
    return;
  }
  toast("正在导入清单…");
  try {
    const res = await fetch("/api/toollist/import-url", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url: target }),
    }).then((r) => r.json());
    if (!res.ok) {
      toast("导入失败：" + (res.error || "服务端拒绝了这份清单") +
        (res.hint ? "。" + res.hint : "。下一步：确认链接能直接下载到文件，再重试一次。"));
      return;
    }
    toast(`已导入「${res.name}」，共 ${res.count} 款。去「软件库」查看。`);
  } catch (e) {
    toast("导入失败：" + errText(e) + "。下一步：检查网络后重试，或改用「软件库」手动添加。");
  }
}

handleProtocolImport();

/* ---------------- data ---------------- */

async function loadState() {
  try {
    const resp = await fetchT("/api/state", null, 15000);
    // 非 2xx 必须当失败。以前直接 .then(r => r.json())：5xx 的响应体是合法
    // JSON（{"error":"…"}），json() 不会抛，于是「后端挂了」被当成「清单是
    // 空的」渲染出来——用户看到空列表，完全不知道出了什么事。下面那段
    // 「安装清单没加载出来」的空状态因此只在断网时才出现。
    if (!resp.ok) {
      let detail = "";
      try {
        const j = await resp.json();
        if (j && j.error) detail = String(j.error);
      } catch (_) {}
      throw new Error(detail || "服务返回 HTTP " + resp.status);
    }
    const s = await resp.json();
    state.packages = s.packages || [];
    state.source = s.source || "";
    $("backend").textContent = s.backend || "未识别";
    // 搜索开关的提示文案要说对平台：Mac 上默认搜的是 brew，不是 winget。
    const pm = s.backend === "homebrew" ? "brew" : (s.backend || "包管理器");
    const tg = $("srcToggle");
    if (tg) tg.title = tf("side.srcToggleTitleDyn", { pm: pm });
    $("source").textContent = s.source || "（未指定安装清单）";
    render();
    // 缓存到 sessionStorage：切页时先用它即时渲染，不必等网络
    try { sessionStorage.setItem("sis.state", JSON.stringify({ source: s.source || "", value: s })); } catch (_) {}
    loadStatus();
  } catch (e) {
    // 网络失败时退回缓存，至少能把上次的内容画出来
    let cached = null;
    try { const raw = sessionStorage.getItem("sis.state"); if (raw) cached = JSON.parse(raw).value; } catch (_) {}
    if (cached && cached.packages && cached.packages.length) {
      state.packages = cached.packages;
      $("backend").textContent = cached.backend || "未识别";
      $("source").textContent = cached.source || "（未指定安装清单）";
      render();
      loadStatus();
      return;
    }
    // 空列表分不清是「清单是空的」还是「根本没加载出来」，所以这里单独说清楚，
    // 并给两个能点的下一步：重试，或者去看后端到底活着没有。
    $("list").innerHTML =
      '<div class="empty">' +
      '<div class="empty-title">安装清单没加载出来</div>' +
      '<div class="empty-sub">原因：' + esc(errText(e)) + '。下一步：点「重新加载」重试；仍然失败就打开「系统自检」，看后端是否在运行。</div>' +
      '<div class="empty-acts">' +
      '<button class="btn primary" id="retryLoad">重新加载</button>' +
      '<a class="btn" href="/health">打开系统自检</a>' +
      '</div></div>';
    const retry = $("retryLoad");
    if (retry) retry.addEventListener("click", () => { $("list").innerHTML = ""; loadState(); });
  }
}

async function loadStatus() {
  state.statusLoaded = false;
  // 先用 sessionStorage 里的上次状态即时渲染，消除「先全显未安装、数据到了
  // 再翻成已安装」的中间闪烁。装/卸完成后这里会被清空，不会显示旧结果。
  try {
    const raw = sessionStorage.getItem("sis.installed");
    if (raw) {
      const cached = JSON.parse(raw);
      if (cached && cached.source === (state.source || "")) {
        state.installed = cached.installed || {};
        state.statusLoaded = true;
        updateStats();
        render();
      }
    }
  } catch (_) {}
  updateStats();
  render();
  try {
    const r = await jsonOK(await fetchT("/api/status", null, 30000));
    if (r.error) throw new Error(r.error);
    state.installed = r.installed || {};
    state.statusWarned = false; // 这次拿到了，下次失败要重新提醒
    // 记下数据源并缓存：切页时先用它即时渲染，装卸后服务端会清这个键
    try { sessionStorage.setItem("sis.installed", JSON.stringify({ source: state.source, installed: state.installed })); } catch (_) {}
    loadSelection(); // 恢复上次勾选（异步，不阻塞首屏）
  } catch (e) {
    console.error("status:", e);
    // 状态取不到时，每一行都会退回「未安装」，看起来像全都卸掉了。
    // 必须说一句，否则用户会照着假状态去操作。只提醒一次，避免刷屏。
    if (!state.statusWarned) {
      state.statusWarned = true;
      toast("安装状态没取到：" + errText(e) + "。列表暂时都显示「未安装」，点侧栏的刷新按钮可重试。");
    }
  }
  state.statusLoaded = true;
  updateStats();
  render();
}

function statusOf(id) {
  if (!state.statusLoaded) return "unknown";
  return state.installed[id] ? "installed" : "missing";
}

/* ---------------- rendering ---------------- */

var kbIndex = -1;
var lastG = 0;
function visibleRows() { return Array.prototype.slice.call(document.querySelectorAll("#list .row")); }
function setKb(i) {
  var rows = visibleRows();
  if (!rows.length) { kbIndex = -1; return; }
  kbIndex = Math.max(0, Math.min(rows.length - 1, i));
  rows.forEach(function (r, j) { r.classList.toggle("kb", j === kbIndex); });
  rows[kbIndex].scrollIntoView({ block: "nearest" });
}

// 分类的展示顺序。
//
// 以前的顺序是安装清单里第一次出现的先后——那只是编辑历史，不是逻辑：
// 「未分类」会顶在最前面，「游戏」排在「工具」前面，用户每次打开都先看到一堆
// 不知道归到哪里去的软件。这里按使用频率与语义排：常用工具 → 开发 → 设计 →
// 知识 → 社交 → AI → 游戏，其余（含未分类）一律沉底。
const CATEGORY_ORDER = ["工具", "开发", "设计", "知识", "社交", "AI", "游戏", "字体", "系统"];

function categoryRank(catLabel) {
  const i = CATEGORY_ORDER.indexOf(catLabel);
  return i < 0 ? CATEGORY_ORDER.length : i;
}

// 分组内：还没装的排前面（那才是用户要动手的），同状态内按名字排。
function comparePackages(a, b) {
  const ai = state.installed[a.id] ? 1 : 0;
  const bi = state.installed[b.id] ? 1 : 0;
  if (ai !== bi) return ai - bi;
  return displayNameOf(a.id).localeCompare(displayNameOf(b.id), "zh-Hans-CN");
}

function render() {
  kbIndex = -1;
  const q = state.query.trim().toLowerCase();
  const filtered = state.packages.filter(
    (p) =>
      !q ||
      (p.name || "").toLowerCase().includes(q) ||
      (p.purpose || "").toLowerCase().includes(q) ||
      p.id.toLowerCase().includes(q) ||
      (p.category || "").toLowerCase().includes(q)
  );

  // 只让「结果条数」进 live region：aria-live 挂在整个列表上时，
  // 每敲一个字读屏器都会把整份清单念一遍。条数没变就不写，避免重复播报。
  const statusEl = $("listStatus");
  if (statusEl) {
    const text = q ? `找到 ${filtered.length} 项` : `共 ${filtered.length} 项`;
    if (statusEl.textContent !== text) statusEl.textContent = text;
  }
  const listEl = $("list");
  listEl.innerHTML = "";

  const groups = new Map();

  for (const p of filtered) {
    const c = p.category || "未分类";
    if (!groups.has(c)) groups.set(c, []);
    groups.get(c).push(p);
  }

  // 板块按 CATEGORY_ORDER 排，未知分类（含未分类）沉底；同名的保持稳定。
  const ordered = [...groups.entries()]
    .map(([cat, items], index) => ({ cat, items, index, rank: categoryRank(categoryLabel(cat)) }))
    .sort((a, b) => (a.rank !== b.rank ? a.rank - b.rank : a.index - b.index));

  for (const { cat, items } of ordered) {
    items.sort(comparePackages);
    const sec = document.createElement("section");
    sec.className = "section";
    const head = document.createElement("div");
    head.className = "section-head";
    const title = document.createElement("span");
    title.className = "section-title";
    title.textContent = catName(categoryLabel(cat));
    const count = document.createElement("span");
    count.className = "section-count";
    // 「13 项」不够用：用户想知道的是这里面还有几个没装。
    const missing = items.filter((p) => !state.installed[p.id]).length;
    count.textContent = missing > 0 ? tf("side.pending", { n: missing, m: items.length }) : tf("side.allDone", { m: items.length });
    head.append(title, count);
    sec.appendChild(head);
    for (const p of items) sec.appendChild(renderRow(p));
    listEl.appendChild(sec);
  }

  const emptyEl = $("empty");
  if (filtered.length === 0) {
    // 空状态必须回答两件事：现在是什么情况，下一步做什么（给可点的按钮）。
    if (state.packages.length === 0) {
      emptyEl.innerHTML =
        '<div class="empty-title">安装清单还是空的</div>' +
        '<div class="empty-sub">现在没有任何可安装的软件。下一步：去软件库挑一批只收免费 / 开源的工具，或在左侧选一份预设。</div>' +
        '<div class="empty-acts">' +
        '<a class="btn primary" href="/store">打开软件库</a>' +
        '<a class="btn" href="/toollists">浏览精选清单</a>' +
        '</div>';
    } else {
      emptyEl.innerHTML =
        '<div class="empty-title">没有匹配 “' + esc(state.query.trim()) + '” 的软件</div>' +
        '<div class="empty-sub">当前安装清单共 ' + state.packages.length + ' 项，没有一个同时匹配这个关键词。下一步：换个关键词，或清空过滤回到完整清单。</div>' +
        '<div class="empty-acts"><button class="btn" id="emptyReset">清空过滤</button></div>';
    }
    emptyEl.hidden = false;
  } else {
    emptyEl.hidden = true;
  }
  syncSelectAll(filtered);
  updateActions();
}

function renderRow(p) {
  const wrap = document.createElement("div");
  wrap.className = "row-wrap";

  const row = document.createElement("div");
  row.className = "row";
  row.dataset.id = p.id;

  const cb = document.createElement("input");
  cb.type = "checkbox";
  // 读屏器念的是可访问名称，不是 placeholder 也不是视觉上的位置。
  // 以前 53 个复选框全是无名控件，用户只能听到「复选框」四个字。
  cb.setAttribute("aria-label", tf("side.pickName", { name: p.name || p.id }));
  cb.checked = state.selected.has(p.id);
  cb.addEventListener("change", () => {
    if (cb.checked) state.selected.add(p.id);
    else state.selected.delete(p.id);
    updateStats();
    updateActions();
    syncSelectAllCurrent();
  });

  const main = document.createElement("div");
  main.className = "pkg-main";
  // 两行结构：第一行是软件名 + 可选标记 + 折叠箭头，第二行是一句话中文用途。
  // 包管理器 ID（Git.Git）只留在悬浮提示与详情里：对不熟悉包管理器的人它没有意义。
  const nameRow = document.createElement("div");
  nameRow.className = "pkg-namerow";
  const nameEl = document.createElement("span");
  nameEl.className = "pkg-name";
  nameEl.textContent = p.name || p.id;
  const tipName = p.name || p.id;
  nameEl.title = p.purpose ? `${tipName}（${p.id}）\n${p.purpose}` : `${tipName}（${p.id}）`;
  nameRow.appendChild(nameEl);
  if (p.optional) {
    const opt = document.createElement("span");
    opt.className = "pkg-opt";
    opt.textContent = "可选";
    nameRow.appendChild(opt);
  }
  const chev = document.createElement("span");
  chev.className = "chev";
  chev.textContent = "›";
  nameRow.appendChild(chev);
    main.appendChild(nameRow);
    if (p.purpose) {
      const whyEl = document.createElement("span");
      whyEl.className = "pkg-purpose";
      whyEl.textContent = p.purpose;
      main.appendChild(whyEl);
    }

    // 键盘可达：这一行以前只是个 div，读屏器不知道它能展开，Tab 也到不了——
    // 只有鼠标用户能看详情。用 role=button + tabindex=0，而不是真的 <button>：
    // 行里还套着复选框，按钮里嵌交互元素是非法 ARIA。
    // （div 上的 role=button 不会原生触发 click，所以 Enter/Space 要自己接。）
    main.tabIndex = 0;
    main.setAttribute("role", "button");
    main.setAttribute("aria-expanded", "false");
    main.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        toggleDetail(wrap, row, p);
      }
    });

    const kind = document.createElement("span");
  // For non-brew sources, show the source (npm/github) instead of the
  // Homebrew channel; brew packages show formula/cask as before.
  if (p.source === "npm" || p.source === "github") {
    kind.className = "kind src-" + p.source;
    kind.textContent = p.source;
  } else {
    kind.className = "kind" + (p.kind === "cask" ? " cask" : "");
    kind.textContent = kindLabel(p.kind);
  }

  const st = statusOf(p.id);
  const status = document.createElement("span");
  status.className = "status " + st;
  status.innerHTML = `<span class="led"></span>`;
  status.appendChild(
    document.createTextNode(
      st === "installed" ? t("status.installed") : st === "missing" ? t("status.missing") : t("status.checking")
    )
  );

  row.append(cb, makeIcon(p), main, kind, status);
  // Clicking anywhere on the row except the checkbox toggles details.
  row.addEventListener("click", (e) => {
    if (e.target === cb) return;
    toggleDetail(wrap, row, p);
  });

  wrap.appendChild(row);
  return wrap;
}

  function toggleDetail(wrap, row, p) {
    const open = wrap.classList.contains("open");
    // aria-expanded 要跟着视觉状态走，否则读屏器一直说「已折叠」。
    row.querySelector(".pkg-main")?.setAttribute("aria-expanded", open ? "false" : "true");
    if (open) {
    wrap.classList.remove("open");
    wrap.querySelector(".detail")?.remove();
    return;
  }
  const detail = document.createElement("div");
  detail.className = "detail loading";
  detail.textContent = "加载中…";
  wrap.appendChild(detail);
  wrap.classList.add("open");
  loadDetail(wrap, detail, p);
}

async function loadDetail(wrap, detail, p) {
  try {
    const r = await jsonOK(await fetch(`/api/info?name=${encodeURIComponent(p.id)}`));
    if (r.error) {
      // 后端已经用内置中文表打底，走到这里说明连内置信息都没有。
      // 即使如此也要给出能读的回应，不要甩一句"无法获取详情"就完事。
      detail.className = "detail";
      detail.textContent = p.purpose
        ? `${p.name || p.id}：${p.purpose}。版本等信息暂时取不到：软件源没有返回。下一步：稍后重新点开这一行，或直接安装（不影响）。`
        : `${p.name || p.id}：暂时取不到这个软件的详情，软件源没有返回。下一步：稍后重新点开这一行。`;
      return;
    }
    detail.className = "detail";
    detail.textContent = "";
    const meta = document.createElement("div");
    meta.className = "detail-meta";
    // winget 对商店包会把版本写成 "Unknown"；这种情况下不显示比显示占位词好。
    const dm = (label, value, mono) =>
      `<span class="dm"><span class="dm-l">${label}</span><span class="dm-v${mono ? " mono" : ""}">${value}</span></span>`;
    meta.innerHTML =
      (knownVersion(r.version) ? dm("版本", esc(r.version)) : "") +
      (knownVersion(r.updated) ? dm("最近更新", esc(r.updated)) : "") +
      // 类型只在它真的是信息时才显示：Windows 上后端一律回 "app"，
      // 每条详情都写着「类型 应用」等于没写。
      (kindLabel(r.kind) ? dm("类型", esc(kindLabel(r.kind))) : "") +
      dm("包 ID", esc(r.id || p.id), true);

    // 用途一句话独立一行：它是给小白看的，和长篇官方说明分开。
    const head = document.createElement("div");
    head.className = "detail-purpose";
    head.textContent = r.purpose || p.purpose || "";

    const desc = document.createElement("div");
    desc.className = "detail-desc";
    // 内置用途已经在上面显示过，避免同一句话出现两次。
    const longDesc = r.desc && r.desc !== (r.purpose || p.purpose) ? r.desc : "";
    desc.textContent = longDesc;
    desc.hidden = !longDesc;
    if (r.ai_desc) {
      const badge = document.createElement("span");
      badge.className = "ai-badge";
      badge.textContent = "AI 补全";
      desc.appendChild(badge);
    }

    const links = document.createElement("div");
    links.className = "detail-links";
    const addLink = (href, text) => {
      const a = document.createElement("a");
      // 只放行 http(s)：把 a.href 设成 javascript: 一样会在点击时执行。
      const safe = safeHref(href);
      if (!safe) return;
      a.href = safe; a.target = "_blank"; a.rel = "noreferrer"; a.textContent = text;
      links.appendChild(a);
    };
    if (r.homepage) addLink(r.homepage, "主页");
    if (r.history_url) addLink(r.history_url, "更新历史");

    detail.append(meta, head, desc, links);

    // 没拿到实时数据时明确说明，而不是假装版本"未知"是正常现象。
    if (!r.live) {
      const note = document.createElement("div");
      note.className = "detail-offline";
      note.textContent = "未连接到软件源，以下为内置资料；联网后重新点开会显示版本与说明。";
      detail.appendChild(note);
    }

    // Collapsed update log
    const updates = r.updates || [];
    if (updates.length) {
      const upd = document.createElement("details");
      upd.className = "detail-updates";
      const sum = document.createElement("summary");
      sum.textContent = `更新信息（${updates.length}）`;
      upd.appendChild(sum);
      const ul = document.createElement("ul");
      for (const u of updates) {
        const li = document.createElement("li");
        li.innerHTML = `<span class="upd-d">${esc(u.date)}</span><span class="upd-m"></span>`;
        li.querySelector(".upd-m").textContent = u.message;
        ul.appendChild(li);
      }
      upd.appendChild(ul);
      detail.appendChild(upd);
    }
  } catch (e) {
    detail.className = "detail";
    detail.textContent = p.purpose
      ? `${p.name || p.id}：${p.purpose}。网络不通，取不到版本信息。下一步：检查网络后重新点开这一行。`
      : `${p.name || p.id}：网络不通，取不到详情。下一步：检查网络后重新点开这一行。`;
  }
}

// kindLabel 把包管理器的术语翻成人话。
// auto / formula / cask 是 Homebrew 与 winget 的内部叫法，直接摆出来没人看得懂。
function kindLabel(kind) {
  switch ((kind || "").toLowerCase()) {
    case "formula": return "命令行";
    case "cask": return "图形应用";
    // 未知就什么都不显示：每一行都写"自动"，用户学不到任何东西。
    default: return "";
  }
}

// knownVersion 判断一个值是不是真的信息。
// winget 对商店包会把版本/日期写成 "Unknown"，Homebrew 偶尔给空串——
// 这些都不该当成版本号显示出来。
function knownVersion(v) {
  const s = (v || "").trim();
  if (!s) return false;
  const lower = s.toLowerCase();
  return !["unknown", "未知", "n/a", "na", "-", "—"].includes(lower);
}

function updateStats() {
  const total = state.packages.length;
  const installed = state.statusLoaded
    ? state.packages.filter((p) => state.installed[p.id]).length
    : "–";
  $("statTotal").textContent = total;
  $("statInstalled").textContent = installed;
  $("statSelected").textContent = state.selected.size;
  // 数字要带范围：只说「已选 3」，用户不知道这是 3/5 还是 3/500。
  $("selInfo").innerHTML = tf("bar.selectedOf", { n: `<b>${state.selected.size}</b>`, t: total });
  // 每次选中变化后保存到服务端（best-effort）
  saveSelection();
}

function updateActions() {
  const n = state.selected.size;
  // 不再用 disabled 挡空选：禁用状态下点击事件不触发，用户点了没反应，
  // 而代码里本来准备了「先勾选要安装的软件」的提示，等于白写。
  // 生成计划期间也要挡住：否则用户会连点，后端被问两遍。
  const blocked = state.running || state.planning;
  $("install").disabled = blocked;
  $("uninstall").disabled = blocked;
  // 真正 disabled 的只有「正在跑」这一种情况，所以必须把原因写在 title 里；
  // 空闲时 title 反过来当说明用，告诉用户这两个按钮各做什么。
  const busy = state.planning
    ? "正在向后端确认哪些需要处理，请稍候"
    : "正在执行，完成前不能再次提交";
  $("install").title = state.running
    ? busy
    : n
      ? tf("bar.installN", { n: n })
      : t("bar.pickFirstInstall");
  $("uninstall").title = state.running
    ? busy
    : n
      ? tf("bar.uninstallN", { n: n })
      : t("bar.pickFirstUninstall");
}

// 计划是后端问包管理器算出来的：53 项实测 2003ms。这 2 秒里按钮若毫无变化，
// 用户会以为点空了再点一次，所以把等待做成可见的按钮状态（文案 + aria-busy）。
function setPlanning(on, which) {
  state.planning = on;
  if (which) {
    const el = $(which);
    el.textContent = on ? "正在生成计划…" : which === "install" ? "安装所选" : "卸载所选";
    el.setAttribute("aria-busy", on ? "true" : "false");
  }
  updateActions();
}

function syncSelectAll(filtered) {
  const all = filtered.length > 0 && filtered.every((p) => state.selected.has(p.id));
  const picked = filtered.filter((p) => state.selected.has(p.id)).length;
  $("selectAll").checked = all;
  $("selectAll").indeterminate =
    !all && filtered.some((p) => state.selected.has(p.id));
  // 数字要说出来：全选/取消全选在筛选后作用范围会变，用户得看得见。
  const label = $("selectAllLabel");
  if (label) {
    if (picked) label.textContent = tf("bar.selectedOf", { n: picked, t: filtered.length });
    else if (!filtered.length && state.selected.size) label.textContent = tf("bar.selectedFilteredOut", { n: state.selected.size });
    else label.textContent = tf("bar.allN", { n: filtered.length });
  }
  const inv = $("selInvert");
  if (inv) {
    inv.disabled = filtered.length === 0;
    inv.title = filtered.length
      ? tf("bar.invertTitleN", { n: filtered.length })
      : "当前筛选下没有可反选的软件";
  }
  const none = $("selNone");
  if (none) {
    none.disabled = state.selected.size === 0;
    none.title = state.selected.size
      ? `取消已勾选的 ${state.selected.size} 项（不改动清单内容）`
      : t("bar.noneTitle");
  }
}

function syncSelectAllCurrent() {
  syncSelectAll(currentFiltered());
}

// 选中状态持久化到服务端（gui.json），刷新/重开后回到上次勾选。
function saveSelection() {
  try {
    fetch("/api/settings", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ selectedIds: [...state.selected] }),
    });
  } catch (_) { /* best-effort */ }
}

function loadSelection() {
  try {
    fetch("/api/settings")
      .then((r) => r.json())
      .then((d) => {
        if (!d || !d.settings || !d.settings.selectedIds) return;
        d.settings.selectedIds.forEach((id) => state.selected.add(id));
        updateStats();
        render();
      })
      .catch(() => {});
  } catch (_) { /* best-effort */ }
}

function currentFiltered() {
  const q = state.query.trim().toLowerCase();
  return state.packages.filter(
    (p) =>
      !q ||
      (p.name || "").toLowerCase().includes(q) ||
      (p.purpose || "").toLowerCase().includes(q) ||
      p.id.toLowerCase().includes(q) ||
      (p.category || "").toLowerCase().includes(q)
  );
}

/* ---------------- selection / filter ---------------- */

// 反选与清空：与「更新软件」面板同一套语义（作用于当前筛选）。
$("selInvert").addEventListener("click", () => {
  for (const p of currentFiltered()) {
    if (state.selected.has(p.id)) state.selected.delete(p.id);
    else state.selected.add(p.id);
  }
  updateStats();
  render();
});
$("selNone").addEventListener("click", () => {
  state.selected.clear();
  updateStats();
  render();
});
$("selectAll").addEventListener("change", (e) => {
  const filtered = currentFiltered();
  if (e.target.checked) filtered.forEach((p) => state.selected.add(p.id));
  else filtered.forEach((p) => state.selected.delete(p.id));
  updateStats();
  render();
});

$("refresh").addEventListener("click", () => loadStatus());

// 「更新软件」已移到 updates.js：要显示版本号、要能真的更新，靠一句 toast 不够。
// 这里保留入口元素，处理逻辑在那边，避免两个监听器抢同一次点击。

/* ---------------- 动手之前的确认 ---------------- */

let cfResolve = null;
// 打开确认框之前焦点在哪，关闭后要还回去：键盘用户不该被丢到页首。
let cfReturnFocus = null;

function askConfirm(opts) {
  return new Promise((resolve) => {
    cfResolve = resolve;
    cfReturnFocus = document.activeElement;
    $("cfTitle").textContent = opts.title;
    $("cfSub").textContent = opts.sub || "";
    const body = $("cfBody");
    body.textContent = opts.body || "";
    if (opts.items && opts.items.length) {
      const ul = document.createElement("ul");
      ul.className = "cf-list";
      opts.items.forEach((t) => {
        const li = document.createElement("li");
        li.textContent = t;
        ul.appendChild(li);
      });
      body.appendChild(ul);
    }
    const ok = $("cfOk");
    ok.textContent = opts.ok || "继续";
    ok.className = "btn " + (opts.danger ? "danger" : "primary");
    $("confirm").hidden = false;
    // 危险操作（卸载）默认焦点给「取消」：弹层刚出现时手一抖按到 Enter，
    // 不该卸载任何东西。安装这类非破坏性操作仍然默认聚焦确认键。
    (opts.danger ? $("cfCancel") : ok).focus();
    // 异步补详情（版本 / 发布者 / 授权）：不阻塞弹出，数据到了再加一行。
    if (opts.infoIds && opts.infoIds.length) loadConfirmInfo(opts.infoIds);
  });
}

// loadConfirmInfo 异步拉取 /api/info，往确认弹层里补一行软件详情。
// 不阻塞弹出：先让用户看到「要装什么」，细节到了补上。
function loadConfirmInfo(ids) {
  const body = $("cfBody");
  const meta = document.createElement("div");
  meta.className = "cf-meta";
  meta.textContent = "正在获取软件详情…";
  body.appendChild(meta);
  fetch("/api/info?name=" + encodeURIComponent(ids[0]))
    .then((r) => r.json())
    .then((d) => {
      if ($("confirm").hidden) return;
      meta.remove();
    const rows = [];
    if (d.version) rows.push("版本 " + d.version);
    // 这里原来还有「发布者」和「授权」两行，读的是 d.publisher / d.license——
    // 而 /api/info 从来就没返回过这两个字段（backend.PackageInfo 里也没有）。
    // 于是它们永远不会渲染，是一段看起来在工作的死代码。
    // 真要显示发布者，得先有与语言无关的来源：winget show 的字段名随系统语言变
    // （中文是「发布者」、英文是 Publisher），拿它做解析会在别的语言下静默失败。
    if (!rows.length) rows.push("暂时没有额外详情（不影响安装）");
      const el = document.createElement("div");
      el.className = "cf-meta";
      el.textContent = rows.join(" · ");
      body.appendChild(el);
    })
    .catch(() => { if (meta.parentNode) meta.remove(); });
}

function settleConfirm(value) {
  $("confirm").hidden = true;
  const r = cfResolve;
  cfResolve = null;
  const back = cfReturnFocus;
  cfReturnFocus = null;
  if (back && document.contains(back) && typeof back.focus === "function") {
    back.focus();
  }
  if (r) r(value);
}

// confirmFocusables lists what Tab may move between while the dialog is open.
function confirmFocusables() {
  return [...$("confirm").querySelectorAll("button:not([disabled]), [href], input:not([disabled])")];
}

$("cfCancel").addEventListener("click", () => settleConfirm(false));
$("cfOk").addEventListener("click", () => settleConfirm(true));
$("confirm").addEventListener("click", (e) => {
  if (e.target === $("confirm")) settleConfirm(false);
});

// 捕获阶段拦截：确认框打开时，Enter / Esc / Tab 只作用于它。
// Tab 必须被拦住：模态框里焦点跑到背后的列表上，是视觉上像模态、键盘上不是。
document.addEventListener(
  "keydown",
  (e) => {
    if ($("confirm").hidden) return;
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopImmediatePropagation();
      settleConfirm(false);
    } else if (e.key === "Enter") {
      e.preventDefault();
      e.stopImmediatePropagation();
      // Enter 跟着焦点走，不是「一律确认」。
      // 危险操作（卸载）默认把焦点放在「取消」上，就是为了「手一抖按到 Enter
      // 不该卸载任何东西」；这里如果无条件 settleConfirm(true)，那条默认值
      // 会被自己抵消掉，而且抵消得无声无息。
      settleConfirm(document.activeElement === $("cfOk"));
    } else if (e.key === "Tab") {
      const list = confirmFocusables();
      if (list.length === 0) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      const at = list.indexOf(document.activeElement);
      const step = e.shiftKey ? -1 : 1;
      const next = at === -1 ? 0 : (at + step + list.length) % list.length;
      list[next].focus();
    }
  },
  true
);

// 先问服务端"这一批到底会做什么"，再把结果摆给用户看，而不是只报个数字。
async function fetchPlan(action, ids) {
  try {
    const r = await fetchT(`/api/plan?action=${action}&ids=${encodeURIComponent(ids.join(","))}`, null, 20000);
    if (!r.ok) return null;
    return await r.json();
  } catch (e) {
    return null;
  }
}

// 计划里前 N 项直接列出，其余折叠成一句，避免弹层被长清单撑破。
const CF_MAX_ITEMS = 8;

/* 清单里的分类名是英文（Dev / Tools / Design…），界面是中文的。
   这里做一层映射；没收录的分类原样显示，不做猜测。 */
const CATEGORY_ZH = {
  dev: "开发", tools: "工具", design: "设计", social: "社交",
  knowledge: "知识", ai: "AI", game: "游戏", media: "媒体",
  office: "办公", security: "安全", network: "网络", writing: "写作",
};

function categoryLabel(cat) {
  const key = String(cat || "").trim().toLowerCase();
  return CATEGORY_ZH[key] || cat;
}

function displayNameOf(id) {
  const hit = state.packages.find((p) => p.id === id);
  if (hit && hit.name) return hit.name;
  // 安装清单外的包（「更新软件」会列出机器上所有可升级项）：至少把发布者前缀去掉、
  // 驼峰拆开，不要把 calibre.calibre 这种原始 ID 直接甩给用户。
  const segs = String(id).split(/[.\/]/).filter(Boolean);
  const last = segs.length ? segs[segs.length - 1] : String(id);
  // 连字符保留（CPU-Z 不该变成 CPU Z），只拆驼峰与下划线；
  // 连续大写后接小写也要断开（OBSStudio → OBS Studio）。
  const pretty = String(last)
    .replace(/_/g, " ")
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .replace(/([A-Z]+)([A-Z][a-z])/g, "$1 $2")
    .replace(/\s+/g, " ")
    .trim();
  return pretty || String(id);
}

function planItems(plan, action, extraTail) {
  const rows = plan.items.filter((i) => i.action === action).map((i) => displayNameOf(i.id));
  const shown = rows.slice(0, CF_MAX_ITEMS);
  if (rows.length > CF_MAX_ITEMS) shown.push(`…其余 ${rows.length - CF_MAX_ITEMS} 个`);
  if (extraTail) shown.push(extraTail);
  return shown;
}

$("install").addEventListener("click", async () => {
  const ids = [...state.selected];
  if (ids.length === 0) {
    toast("还没勾选软件。下一步：在列表左侧勾选要安装的项，再点「安装所选」。");
    return;
  }
  if (state.planning) return;
  setPlanning(true, "install");
  let plan = null;
  try {
    plan = await fetchPlan("install", ids);
  } finally {
    setPlanning(false, "install");
  }
  if (!plan) {
    toast("生成安装计划失败：后端没有返回计划。下一步：重试一次；仍然失败就点侧栏的刷新按钮，或看 sis logs 的最近记录。");
    return;
  }
  if (plan.toDo === 0) {
    toast(`所选的 ${plan.total} 项都已安装，无需重复安装`);
    return;
  }
  const ok = await askConfirm({
    title: `安装 ${plan.toDo} 项软件`,
    sub: plan.skipped ? `另有 ${plan.skipped} 项已安装，将跳过` : "",
    body: "安装逐个进行，单个失败不会中断其他软件；完成后会汇总结果，并复查是否真的装上了。",
    ok: "开始安装",
    items: planItems(plan, "install"),
  });
  if (ok) run("install");
});

$("uninstall").addEventListener("click", async () => {
  const ids = [...state.selected];
  if (ids.length === 0) {
    toast("还没勾选软件。下一步：在列表左侧勾选要卸载的项，再点「卸载所选」。");
    return;
  }
  if (state.planning) return;
  setPlanning(true, "uninstall");
  let plan = null;
  try {
    plan = await fetchPlan("uninstall", ids);
  } finally {
    setPlanning(false, "uninstall");
  }
  if (!plan) {
    toast("生成卸载计划失败：后端没有返回计划。下一步：重试一次；仍然失败就点侧栏的刷新按钮，或看 sis logs 的最近记录。");
    return;
  }
  if (plan.toDo === 0) {
    toast(`所选的 ${plan.total} 项都没有安装，没有可卸载的项`);
    return;
  }
  const ok = await askConfirm({
    title: `卸载 ${plan.toDo} 项软件`,
    sub: plan.skipped
      ? `另有 ${plan.skipped} 项未安装，将跳过 · 卸载不能撤销`
      : "卸载不能撤销",
    body: "会调用系统卸载程序；个人文件与配置默认保留。确认要卸载这些软件：",
    ok: "确认卸载",
    danger: true,
    items: planItems(plan, "uninstall"),
  });
  if (ok) run("uninstall", ids);
});

/* ---------------- batch run ---------------- */

function run(action, ids) {
  ids = ids && ids.length ? ids : [...state.selected];
  if (ids.length === 0) return;

  state.running = true;
  updateActions();

  const progList = $("progList");
  const barFill = $("barFill");
  const title = $("progTitle");
  const sub = $("progSub");
  const badge = $("progBadge");
  const summary = $("progSummary");
  const closeBtn = $("closeProgress");
  const retryBtn = $("retryFailed");

  retryBtn.hidden = true;
  const staleVerify = $("progVerify");
  if (staleVerify) staleVerify.remove();

  title.textContent = action === "install" ? "正在安装" : "正在卸载";
  sub.textContent = `已完成 0 / 共 ${ids.length} 项`;
  badge.textContent = "";
  summary.textContent = "准备中…";
  barFill.style.transform = "scaleX(0)";
  progList.innerHTML = "";
  closeBtn.hidden = true;
  $("overlay").hidden = false;

  const items = new Map();
  const ensure = (id) => {
    if (!items.has(id)) {
      const li = document.createElement("li");
      li.innerHTML = `<span class="led"></span><span class="pid"></span><span class="err"></span>`;
      // 进度行同样显示软件名：商店包（如 9NBLGGH4R32NV）的裸 ID 用户读不懂。
      li.querySelector(".pid").textContent = displayNameOf(id);
      progList.appendChild(li);
      items.set(id, li);
    }
    return items.get(id);
  };

  let done = 0;
  const url = `/api/run?action=${action}&ids=${encodeURIComponent(ids.join(","))}`;
  const es = new EventSource(url);

  es.addEventListener("start", (ev) => {
    const d = JSON.parse(ev.data);
    sub.textContent = `已完成 0 / 共 ${d.total} 项`;
    summary.textContent = "进行中…";
  });

  es.addEventListener("progress", (ev) => {
    const d = JSON.parse(ev.data);
    done += 1;
    const li = ensure(d.id);
    li.classList.remove("ok", "fail", "skip");
    li.classList.add(d.status === "success" ? "ok" : d.status === "failed" ? "fail" : "skip");
    li.querySelector(".err").textContent =
      d.error ||
      (d.status === "success" ? "完成" : d.status === "failed" ? "失败" : "跳过");
    sub.textContent = `已完成 ${done} / 共 ${d.total} 项`;
    barFill.style.transform = `scaleX(${(done / d.total).toFixed(4)})`;
  });

  es.addEventListener("done", (ev) => {
    const d = JSON.parse(ev.data);
    es.close();
    state.running = false;
    updateActions();
    if (d.error) {
      summary.textContent = "执行中断：" + d.error +
        "。下一步：看 sis logs 的最近记录；已完成的项不回滚，可以直接重试。";
    } else {
      barFill.style.transform = "scaleX(1)";
      const parts = [`<b>${d.succeeded}</b> 项成功`];
      if (d.skipped) parts.push(`<b>${d.skipped}</b> 项跳过`);
      if (d.needsReboot) parts.push(`<b>${d.needsReboot}</b> 项需重启`);
      if (d.failed) parts.push(`<b>${d.failed}</b> 项失败`);
      summary.innerHTML = parts.join("　") + `　用时 ${d.duration}`;
      if (d.needsReboot) {
        // A restart is a success that is not finished yet; saying so stops
        // "it failed" from being the takeaway.
        badge.textContent = "重启后生效";
      }
      renderVerify(d.verify);
      // Retrying only what failed beats re-running the whole manifest.
      const failed = Array.isArray(d.failedIds) ? d.failedIds : [];
      if (failed.length) {
        retryBtn.hidden = false;
        retryBtn.textContent = `只重试失败的 ${failed.length} 项`;
        retryBtn.onclick = () => {
          retryBtn.hidden = true;
          $("overlay").hidden = true;
          run(action, failed);
        };
      }
    }
    closeBtn.hidden = false;
    // 装卸改变了本机状态，清掉缓存的已安装表：否则 loadStatus 会先用旧结果
    // 渲染，刚装好的显示「未安装」。清掉后它直接拉真实状态。
    try { sessionStorage.removeItem("sis.installed"); } catch (_) {}
    loadStatus();
  });

  es.onerror = () => {
    es.close();
    state.running = false;
    updateActions();
    summary.textContent = "连接中断：进度流断开了，已完成的项不会回滚。下一步：关闭面板后点侧栏的刷新按钮，确认当前安装状态。";
    closeBtn.hidden = false;
  };
}

$("closeProgress").addEventListener("click", () => ($("overlay").hidden = true));

// 帮助面板里显示的键位与设置保持一致：写死的话用户改了快捷键，这里就成了假话。
function syncShortcutHelp() {
  const K = window.SIS_KEYS;
  if (!K) return;
  const cmd = $("kbdCmd");
  if (cmd) cmd.textContent = K.get("palette") || "Ctrl+K";
  const help = $("kbdHelpKey");
  if (help) help.textContent = K.get("help") || "?";
}
setTimeout(syncShortcutHelp, 300);
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    if (!$("overlay").hidden && !state.running) $("overlay").hidden = true;
    else if (!$("saveOverlay").hidden) $("saveOverlay").hidden = true;
    else if ($("kbdHelp") && !$("kbdHelp").hidden) $("kbdHelp").hidden = true;
  }
  // vim-style list navigation: j/k move, Space toggles, Enter opens detail.
  const tag = (e.target && e.target.tagName || "").toLowerCase();
  const typing = tag === "input" || tag === "textarea" || tag === "select" || (e.target && e.target.isContentEditable);
  const cm = document.getElementById("cmdk");
  const cmOpen = cm && !cm.hidden;
  const active = document.activeElement;
  const onControl = active && active !== document.body && !(active.classList && active.classList.contains("row"));
  const helpOpen = $("kbdHelp") && !$("kbdHelp").hidden;
  // 「更新软件」弹层也是模态：它开着的时候，j / k / 空格 / Enter 不能再去动背后的列表。
  const updOpen = $("updOverlay") && !$("updOverlay").hidden;
  // 这四个键可由用户在「设置」里改；SIS_KEYS 没加载时按默认值工作。
  const K = window.SIS_KEYS;
  const key = (name, fallback) => (K ? K.matches(name, e) : fallback);
  if (!typing && !cmOpen && !updOpen && key("help", e.key === "?")) {
    e.preventDefault();
    if ($("kbdHelp")) $("kbdHelp").hidden = helpOpen;
    return;
  }
  if (!typing && !cmOpen && !updOpen && key("focusSearch", false)) {
    e.preventDefault();
    $("search").focus();
    return;
  }
  if (!typing && !cmOpen && !updOpen && key("selectAll", false)) {
    e.preventDefault();
    const cb = $("selectAll");
    if (cb) cb.click();
    return;
  }
  if (!updOpen && key("refreshState", false)) {
    e.preventDefault();
    loadStatus();
    return;
  }
  if (typing || cmOpen || helpOpen || updOpen) return; // never act behind an open dialog
  if (kbIndex < 0 && onControl) return; // let buttons/links keep their native keys
  if (e.key === "g") { const now = Date.now(); if (now - lastG < 600) { e.preventDefault(); setKb(0); lastG = 0; return; } lastG = now; return; }
  if (e.key === "G") { e.preventDefault(); const rows = visibleRows(); if (rows.length) setKb(rows.length - 1); return; }
  if (e.key === "j") { e.preventDefault(); setKb(kbIndex < 0 ? 0 : kbIndex + 1); }
  else if (e.key === "k") { e.preventDefault(); setKb(kbIndex < 0 ? 0 : kbIndex - 1); }
  else if (e.key === " " || e.key === "Spacebar") {
    const rows = visibleRows();
    if (kbIndex >= 0 && rows[kbIndex]) {
      e.preventDefault();
      const cb = rows[kbIndex].querySelector('input[type=checkbox]');
      if (cb) { cb.checked = !cb.checked; cb.dispatchEvent(new Event("change")); }
    }
  } else if (e.key === "Enter") {
    const rows = visibleRows();
    if (kbIndex >= 0 && rows[kbIndex]) { e.preventDefault(); rows[kbIndex].click(); }
  }
});

  function toast(msg) {
    toast.el = toast.el || document.createElement("div");
    const el = toast.el;
    el.textContent = msg;
    // 错误提示只走 toast（没有任何别的地方会说「失败了」），而它以前没有
    // live region：屏幕阅读器不会读出来，键盘/朗读用户永远不知道出了什么事。
    el.setAttribute("role", "status");
    el.setAttribute("aria-live", "polite");
  el.style.cssText =
    "position:fixed;left:50%;bottom:80px;transform:translateX(-50%);max-width:min(560px,calc(100vw - 32px));" +
    "background:var(--panel);border:1px solid var(--line);color:var(--ink);padding:8px 16px;border-radius:8px;" +
    "box-shadow:var(--shadow);font-size:13px;line-height:1.6;text-align:left;z-index:80;pointer-events:none;" +
    "opacity:0;transition:opacity 180ms cubic-bezier(.23,1,.32,1)";
  document.body.appendChild(el);
  requestAnimationFrame(() => (el.style.opacity = "1"));
  clearTimeout(toast.t);
  toast.t = setTimeout(() => (el.style.opacity = "0"), 1800);
}

/* ---------------- LLM settings ---------------- */

if ($("kbdBtn")) $("kbdBtn").addEventListener("click", () => { $("kbdHelp").hidden = false; });
if ($("kbdHelp")) $("kbdHelp").addEventListener("click", (e) => { if (e.target === $("kbdHelp")) $("kbdHelp").hidden = true; });
$("openLLM").addEventListener("click", openLLM);
$("llmCancel").addEventListener("click", () => ($("llmOverlay").hidden = true));
$("llmSave").addEventListener("click", saveLLM);
$("llmClear").addEventListener("click", clearLLM);

async function openLLM() {
  $("llmError").textContent = "";
  try {
    const r = await jsonOK(await fetch("/api/llm"));
    $("llmBase").value = r.base_url || "";
    $("llmModel").value = r.model || "";
    $("llmKey").value = r.api_key || "";
    $("llmKey").placeholder = r.configured ? "（已配置，留空保持不变）" : "sk-…";
    // 明确写出当前状态：以前只有 API Key 的 placeholder 变化，用户根本看不出
    // 到底配没配过。
    const st = $("llmState");
    if (st) {
      st.textContent = r.configured ? "当前状态：已配置" : "当前状态：未配置（可选，不配也能正常装软件）";
      st.style.color = r.configured ? "var(--moss)" : "var(--faint)";
    }
  } catch (e) {
    $("llmError").textContent = "读不到当前配置：" + errText(e) + "。仍可直接填写并保存。";
  }
  $("llmOverlay").hidden = false;
  setTimeout(() => $("llmBase").focus(), 30);
}

// 清除本机保存的 LLM 配置：配过 API Key 之后必须有撤销入口，
// 否则凭据一直留在磁盘上、界面上却没有任何办法去掉。
async function clearLLM() {
  const ok = await askConfirm({
    title: "清除 LLM 配置",
    sub: "删除本机保存的 Base URL / Model / API Key",
    body: "清除后 AI 相关功能将不可用，可以随时重新填写。",
    ok: "清除",
    danger: true,
  });
  if (!ok) return;
  try {
    const r = await fetch("/api/llm", { method: "DELETE" }).then((r) => r.json());
    if (r.error) { $("llmError").textContent = r.error; return; }
    $("llmOverlay").hidden = true;
    toast("已清除 LLM 配置");
  } catch (e) {
    $("llmError").textContent = "清除失败：" + errText(e) + "。下一步：重试一次；配置还在磁盘上，也可以手动删除 gui.json。";
  }
}

async function saveLLM() {
  $("llmError").textContent = "";
  const body = {
    base_url: $("llmBase").value.trim(),
    model: $("llmModel").value.trim(),
    api_key: $("llmKey").value,
  };
  try {
    const r = await fetch("/api/llm", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then((r) => r.json());
    if (r.error) { $("llmError").textContent = r.error; return; }
    $("llmOverlay").hidden = true;
    toast(r.configured ? "LLM 已配置，软件详情将自动补全简介" : "已保存（配置不完整）");
  } catch (e) {
    $("llmError").textContent = "保存失败：" + errText(e) + "。下一步：检查 Base URL 是否可访问后重试。";
  }
}

/* ---------------- presets ---------------- */

async function loadPresetList(selected) {
  try {
    const r = await jsonOK(await fetch("/api/presets"));
    const ul = $("presetList");
    ul.innerHTML = "";
    const names = r.presets || [];
    state.presets = names;
    if (names.length === 0) {
      ul.innerHTML = '<li class="muted">' + esc(t("side.noPresets")) + '</li>';
      return;
    }
    for (const n of names) {
      const li = document.createElement("li");
      li.className = "preset-item" + (n === selected ? " active" : "");
      li.dataset.name = n;
      const name = document.createElement("span");
      name.className = "preset-name";
      name.textContent = n;
      const del = document.createElement("button");
      del.className = "preset-del";
      del.textContent = "×";
      del.title = "删除预设";
      del.addEventListener("click", async (e) => {
        e.stopPropagation();
        // 与卸载确认用同一套自绘弹层：原生 confirm 在桌面 webview 里样式由系统
        // 决定，键盘行为也不同，一套界面两种模态。
        const ok = await askConfirm({
          title: `删除预设 “${n}”`,
          sub: "只删除这份预设，电脑上已装的软件不受影响",
          body: "确认要删除这个预设吗？",
          ok: "删除",
          danger: true,
        });
        if (!ok) return;
        const wasCurrent = ($("source").textContent || "") === `预设：${n}`;
        const rr = await fetch("/api/preset?action=delete", {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ name: n }),
        }).then((r) => r.json());
        if (rr.error) { toast(rr.error); return; }
        toast(`已删除 “${n}”`);
        await loadPresetList();
        // 删掉的正是当前数据源时，必须重新拉一次状态，否则侧栏还写着
        // 「来源：预设：已删除的名字」，刷新才恢复。
        if (wasCurrent) await loadState();
      });
      li.addEventListener("click", () => loadPresetByName(n));
      li.append(name, del);
      ul.appendChild(li);
    }
  } catch (e) {
    console.error("presets:", e);
    // 侧栏空着不说原因，用户会以为「一个预设都没存过」。说清是没取到。
    const ul = $("presetList");
    if (ul) ul.innerHTML = '<li class="muted">预设列表没取到（后端可能已退出），点侧栏底部的刷新按钮重试</li>';
  }
}

// defaultPresetName 给一个中文默认名：用户按回车就能存，不必自己想英文名。
// 重名时自动加序号，不覆盖已有预设。
function defaultPresetName() {
  const base = "我的常用软件";
  const taken = new Set(state.presets || []);
  if (!taken.has(base)) return base;
  for (let i = 2; i < 100; i++) {
    const n = base + " " + i;
    if (!taken.has(n)) return n;
  }
  return base + " " + Date.now();
}

async function loadPresetByName(name) {
  try {
    const r = await fetch(`/api/preset?name=${encodeURIComponent(name)}`).then((r) => r.json());
    if (r.error) { toast(r.error); return; }
    state.packages = r.packages || [];
    // 数据源跟着换：已装状态的缓存按 source 区分，不同步会让切预设后
    // 沿用上一份清单的缓存，闪一下错的「已安装」。
    state.source = r.source || "preset: " + name;
    state.selected.clear();
    state.installed = {};
    state.statusLoaded = false;
    $("source").textContent = "预设：" + name;
    render();
    updateStats();
    loadStatus();
    loadPresetList(name);
    toast(`已加载预设 “${name}”`);
  } catch (e) {
    toast("加载预设失败：" + errText(e) + "。下一步：重试一次，或换一个预设。");
  }
}

$("presetSave").addEventListener("click", () => {
  $("saveError").textContent = "";
  // 预填一个中文名：让用户直接按回车就行，而不是自己想一个英文名。
  $("saveName").value = defaultPresetName();
  $("saveOverlay").hidden = false;
  setTimeout(() => { $("saveName").focus(); $("saveName").select(); }, 30);
});
$("saveCancel").addEventListener("click", () => ($("saveOverlay").hidden = true));
$("saveName").addEventListener("keydown", (e) => { if (e.key === "Enter") $("saveConfirm").click(); });
$("saveConfirm").addEventListener("click", async () => {
  const name = $("saveName").value.trim();
  if (!name) { $("saveError").textContent = "请先填写预设名称：它会作为左侧列表里的条目名。"; return; }
  const body = {
    name,
    // name/purpose 一起存：否则重新加载预设后名字又退回 Git.Git。
  packages: state.packages.map((p) => ({
    id: p.id, name: p.name, purpose: p.purpose,
    category: p.category, kind: p.kind, optional: p.optional,
  })),
  };
  try {
    const r = await fetch("/api/preset?action=save", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then((r) => r.json());
    if (r.error) { $("saveError").textContent = r.error; return; }
    $("saveOverlay").hidden = true;
    toast(`已保存 “${name}”（${r.total} 个包）`);
    await loadPresetList(name);
  } catch (e) {
    $("saveError").textContent = "保存失败：" + e;
  }
});

/* ---------------- cross-source repository search ---------------- */
// The single search box both filters the loaded manifest and searches the
// Homebrew / npm / GitHub repositories. Manifest matches show in the list;
// repository hits show in a section below, each with a "加入清单" button.

// abort 让用户在慢查询里能按「取消」：四路后端一起查要 6 秒左右，
// 没有取消按钮的话，用户只能干等，还会重复输入。
const repoState = { timer: null, req: 0, abort: null };

$("search").addEventListener("input", (e) => {
  state.query = e.target.value;
  render(); // filter the loaded list immediately
  clearTimeout(repoState.timer);
  const q = state.query.trim();
  if (!q) {
    if (repoState.abort) repoState.abort.abort();
    $("repoResults").hidden = true;
    $("repoResults").innerHTML = "";
    return;
  }
  repoState.timer = setTimeout(() => runRepoSearch(q), 350);
});

// 空状态里的「清空过滤」：搜索无结果时的一步出口，不必手动删字再回车。
document.addEventListener("click", (e) => {
  const btn = e.target && e.target.closest ? e.target.closest("#emptyReset") : null;
  if (!btn) return;
  const s = $("search");
  if (s) { s.value = ""; s.focus(); }
  state.query = "";
  if (repoState.abort) repoState.abort.abort();
  $("repoResults").hidden = true;
  $("repoResults").innerHTML = "";
  render();
});

// 「也搜 npm / GitHub」：默认关闭。winget 一次搜索本身就要 5-13 秒，
// 三路加起来更久；而用户绝大多数时候要找的是能装到这台机器上的 Windows 软件。
const searchAllChk = $("searchAllSources");
const searchAllOn = () => !!(searchAllChk && searchAllChk.checked);
if (searchAllChk) {
  const saved = localStorage.getItem("sis.searchAllSources");
  searchAllChk.checked = saved === "1";
  searchAllChk.addEventListener("change", () => {
    localStorage.setItem("sis.searchAllSources", searchAllChk.checked ? "1" : "0");
    const q = state.query.trim();
    if (q) runRepoSearch(q);
  });
}

async function runRepoSearch(q) {
  const my = ++repoState.req;
  if (repoState.abort) repoState.abort.abort();
  const ctl = new AbortController();
  repoState.abort = ctl;
  const el = $("repoResults");
  el.hidden = false;
  const started = Date.now();
  el.innerHTML = `<div class="repo-head">正在搜索软件库…<button class="btn" id="repoCancel" style="margin-left: 8px">取消</button></div>`;
  const cancelBtn = el.querySelector("#repoCancel");
  if (cancelBtn) {
    cancelBtn.addEventListener("click", () => {
      ctl.abort();
      el.innerHTML = `<div class="repo-head">已取消这次搜索。清空搜索框即可退出结果区。</div>`;
    });
  }
  const tick = setInterval(() => {
    const t = ((Date.now() - started) / 1000).toFixed(1);
    const head = el.querySelector(".repo-head");
    if (head && head.contains(cancelBtn)) head.firstChild.textContent = `正在搜索软件库… ${t} 秒`;
  }, 200);
  try {
    const srcParam = searchAllOn() ? "&sources=all" : "";
    const r = await fetch(`/api/search?q=${encodeURIComponent(q)}${srcParam}`, { signal: ctl.signal }).then((r) => r.json());
    if (my !== repoState.req) return;
    if (r.error) {
      el.innerHTML = `<div class="repo-head">搜索失败：${esc(r.error)}。下一步：重试一次；仍然失败就关掉「也搜 npm / GitHub」，只搜 winget。</div>`;
      return;
    }
    const hits = r.hits || [];
    const installed = r.installed || {};
    const inManifest = r.inManifest || {};
    // Group by source for the heading.
    const bySrc = {};
    for (const h of hits) (bySrc[h.source] ||= []).push(h);
    if (hits.length === 0) {
      el.innerHTML = `<div class="repo-head">软件库里没有与 “${esc(q)}” 匹配的结果。下一步：换个关键词，或勾上「也搜 npm / GitHub」扩大范围。</div>`;
      return;
    }
    el.innerHTML = "";
    const head = document.createElement("div");
    head.className = "repo-head";
    head.textContent = `软件库里找到 ${hits.length} 项 — 点「加入清单」把它加进当前安装清单`;
    el.appendChild(head);
    for (const h of hits) {
      const row = document.createElement("div");
      row.className = "srow";
      const icon = document.createElement("span");
      icon.className = "pkg-icon mono";
      icon.textContent = (h.name[0] || "?").toUpperCase();
      icon.style.background = monoColor(h.name);
      const main = document.createElement("div");
      main.className = "srow-main";
      const name = document.createElement("span");
      name.className = "sname";
      name.textContent = h.name;
      name.title = h.name;
      const desc = document.createElement("span");
      desc.className = "sdesc";
      desc.textContent = h.desc || "";
      main.append(name, desc);
      const tag = document.createElement("span");
      tag.className = "kind src-" + h.source;
      tag.textContent = h.source;
      const tail = document.createElement("div");
      tail.className = "srow-tail";
      if (installed[h.name]) {
        const st = document.createElement("span");
        st.className = "sstatus installed";
        st.textContent = "已安装";
        tail.appendChild(st);
      }
      const add = document.createElement("button");
      add.className = "add-btn";
      if (inManifest[h.name]) {
        add.classList.add("added");
        add.textContent = "已加入";
        add.disabled = true;
      } else {
        add.textContent = "加入清单";
        add.addEventListener("click", async () => {
          // 真正写进安装清单：以前只 push 到内存数组，关掉窗口就没了。
          const pkg = {
            id: h.name,
            source: h.source,
            kind: h.source === "brew" ? (h.kind || "") : "",
            category: sourceCategory(h.source),
            optional: false,
          };
          add.disabled = true;
          let res = { ok: false };
          try {
            res = await fetch("/api/manifest/add", {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify(pkg),
            }).then((r) => r.json());
          } catch (e) {
            toast("加入清单失败：" + errText(e) + "。下一步：重试一次，或到软件库页手动添加。");
            add.disabled = false;
            return;
          }
          if (!res.ok) {
            toast("加入清单失败：" + (res.error || "服务端拒绝了这项") + (res.hint ? "。" + res.hint : ""));
            add.disabled = false;
            return;
          }
          if (!res.already) state.packages.push(pkg);
          add.classList.add("added");
          add.textContent = "已加入";
          add.disabled = true;
          updateStats();
          render();
          // 加了但被当前过滤词挡住时，用户只会看到「已加入」，列表却还是空的，
          // 会以为没成功。这时候告诉他一句怎么找到它。
          const q = (state.query || "").trim().toLowerCase();
          const visible = !q || [h.name, h.desc, sourceCategory(h.source)]
            .join(" ").toLowerCase().includes(q);
          toast(visible
            ? `已加入安装清单：${h.name}`
            : `已加入安装清单：${h.name}（当前过滤词看不到它，清空搜索框即可看到）`);
        });
      }
      tail.appendChild(add);
      row.append(icon, main, tag, tail);
      el.appendChild(row);
    }
  } catch (e) {
    // 用户主动取消不是错误：AbortError 不该被渲染成「搜索出错」。
    if (e && (e.name === "AbortError" || ctl.signal.aborted)) return;
    if (my === repoState.req) {
      el.innerHTML = `<div class="repo-head">搜索出错：${esc(errText(e))}。下一步：重试一次；仍然失败就关掉「也搜 npm / GitHub」，只搜 winget。</div>`;
    }
  } finally {
    clearInterval(tick);
  }
}

function sourceCategory(src) {
  if (src === "npm") return "npm 包";
  if (src === "github") return "GitHub 工具";
  if (src === "winget") return "winget 包";
  if (src === "brew") return "brew 包";
  // 以前这里写了 h.kind，而这个作用域根本没有 h —— winget / brew 的条目一点
  // 「添加」就抛 ReferenceError，按钮看着能点其实什么都不发生。
  return "其他来源";
}

loadState();
loadPresetList();

// renderVerify shows the post-run check under the panel. It stays quiet when the
// check could not be done: "no result" is not "nothing found".
function renderVerify(v) {
  const old = $("progVerify");
  if (old) old.remove();
  if (!v || !v.checked) return;
  // Sits under the summary, inside the information column, so it cannot collide
  // with the buttons on the right.
  const summaryEl = $("progSummary");
  const host = summaryEl ? summaryEl.parentElement : null;
  if (!host) return;
  const div = document.createElement("div");
  div.id = "progVerify";
  div.className = "prog-verify";
  if (!v.suspicious || v.suspicious.length === 0) {
    div.textContent = `复核：${v.confirmed} 项确认已安装。`;
  } else {
    div.innerHTML =
      `复核：${v.confirmed} 项确认已安装，<span class="bad">${v.suspicious.length} 项报告成功但当前查不到</span>` +
      v.suspicious.map((id) => `<br>· ${esc(displayNameOf(id))}`).join("") +
      `<br>可能需要重启，或装在了清单识别不到的位置。用 sis status 可复查。`;
  }
  host.appendChild(div);
}
// errText turns a browser/JS exception into something worth showing a person.
// The raw text ("TypeError: Failed to fetch") tells them nothing they can act on;
// the detail stays in the console and in the server's log.
function errText(e) {
  const s = String((e && e.message) || e || "");
  if (/failed to fetch|networkerror|load failed|network request failed/i.test(s)) {
    return "无法连接到本机服务（后端可能已退出）";
  }
  if (/timeout|timed out/i.test(s)) return "响应超时（服务端迟迟没有返回）";
  if (/abort/i.test(s)) return "请求已取消";
  console.error(e);
  return "请求失败，后端没有返回结果（详情见 sis logs）";
}
applyModifierLabel();

