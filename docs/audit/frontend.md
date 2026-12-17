# 前端审计 — `internal/gui/assets/`

> 范围：`app.js` `store.html` `styles.css` `settings.html` `audit.html` `toollists.html` `index.html` `swap.html` `share.html` `health.html` `nav.js` `cmdk.js` `updates.js` `keys.js` `scroll.js`，以及为确认数据流读过的 `internal/gui/{gui,settings,import_url,manifest_add}.go`、`internal/toollist`、`docs/DESIGN-SYSTEM.md`、`docs/ui-polish/BRIEF.md`。
> 只读审计，未改源码，未启动 `sis web`，未跑 `test/browser/ui-check.mjs`（见文末「没做什么」）。
>
> **注（2026-12-17）**：上面提到的 `docs/ui-polish/BRIEF.md` 已在一次仓库清理中删除（连同 `docs/ui-polish/` 整个目录，约 1.2 MB 的探索中间产物）。审计当时它存在，所以这句保留原样不改；现在点进去会是 404。

## 整体判断

这套前端（无框架、手写 DOM、约 34 万字节）的**转义纪律比预期好得多**：`app.js` 有统一的 `esc()`，列表、搜索结果、预设名、LLM 回答（`toollists.html:414`）都走了转义或 `textContent`，`innerHTML` 的调用点大多是静态骨架。真正的 XSS 洞集中在**同一处新数据源**：用户导入的精选清单 YAML（`/api/toollist/import` 与网页一键导入的 `/api/toollist/import-url`）——服务端只校验了 `id` 的正则，`title`/`license`/`sources` 全部原样穿过，而四个渲染点（`cmdk.js`、`index.html` 内联命令面板、`toollists.html`、`audit.html`）把它们拼进 `innerHTML`。这不是"innerHTML 危险"的泛泛之谈：把一份带 `<img onerror>` 的清单导进来，再按一次 Ctrl+K 就执行，攻击面是应用自身的源，能读 `/api/llm` 里的 API Key、能 `POST /api/run` 装任意包。

**比 XSS 更该先修的是 P0：主界面每次渲染都会把 `gui.json` 里的设置整份覆盖成默认值。** `app.js` 的 `saveSelection()` 只发 `{selectedIds}`，而 `POST /api/settings` 是整体覆盖语义 —— 用户在设置页选的深色主题、配的代理、重试次数、启动检查更新，在回到主界面点一次勾选框之后就没了，且没有任何提示。

其余问题集中在三类：**危险操作的键盘行为与设计意图相反**（确认弹层里按 Enter 等于确认卸载）、**无障碍实现参差**（主界面 toast 没有 live region，而 `store.html`/`settings.html` 的 toast 有；`--faint` 对比度 2.66:1 却用于 11–12px 标签）、**错误路径不完整**（`settings.html` 四个写操作没有 `try/catch`，请求失败时按钮永久禁用、页面空白且不给任何提示）。性能上 53 个图标逐个打 `/api/icon` 属于可接受但未优化（服务端命中失败时要连打两个 CDN + 本机提取 + Iconify 搜索）。

## 汇总表

| ID | 严重度 | 位置 | 问题 | 用户可见后果 | 建议修法 |
|---|---|---|---|---|---|
| F-01 | P0 | `app.js:585,659-667`；`settings.go:227-249` | `saveSelection()` 只 POST `{selectedIds}`，服务端整体覆盖设置 | 深色主题回退为「跟随系统」、代理被清空、重试次数归零、启动检查更新被关 | 服务端改增量合并（只覆盖请求里出现的字段），或前端先 GET 再整份 POST |
| F-02 | P1 | `cmdk.js:78-85,134-138`；`index.html:358-369` | 导入清单的 `title` 未转义进 `innerHTML` | 导入一份恶意清单后按 Ctrl+K 即执行任意脚本（可读 LLM Key、调 `/api/run`） | 两处 `paint()` 改 DOM API 或 `esc()` |
| F-03 | P1 | `toollists.html:290,309`；`audit.html:379,400` | `license` 兜底分支未转义 | 同上：选中那份导入的清单、它渲染出来时就执行 | 照 `share.html:91` 的写法加 `esc()` |
| F-04 | P1 | `app.js:481-487`（配 `gui.go:878-880`） | `/api/info` 回显的 `id` 未转义进 `meta.innerHTML` | 清单里出现带标记的包 ID 时，点开该行即执行 | `dm()` 的 value 走 `esc()`；`updates[].date`（`:538`）同样 |
| F-05 | P1 | `app.js:811-835,748-754` | 确认弹层里按 Enter 恒等于「确认」，与「危险操作焦点给取消」的规则相反 | 卸载确认框一出现就按 Enter 会直接卸载 | Enter 交给当前焦点元素处理，只拦 Tab/Esc |
| F-06 | P1 | `styles.css:15-40,101-140` | `--faint` 2.66:1（亮）/3.14:1（暗）、`--copper` 3.45:1，用于 11–12px 文字 | 弱信息文字在纸底/暗底上读不清，低于 `DESIGN-SYSTEM.md §四` 自定的 4.5:1 | 调深 `--faint`/`--copper`，或把这类文字改用 `--muted` |
| F-07 | P2 | `app.js:1144-1157` | 主界面 toast 无 `role`/`aria-live`，且所有错误只走它 | 屏幕阅读器听不到「安装状态没取到」这类唯一提示 | 加 `role="status" aria-live="polite"`（对齐 `store.html:334`） |
| F-08 | P2 | `index.html:186`；`store.html:276` | `aria-live="polite"` 挂在整个列表容器上，每次按键整块重建 | 读屏器每敲一个字就播报整份清单 | live region 只放「结果条数/状态摘要」 |
| F-09 | P2 | `settings.html:248-257,259-285,588-601,603-618` | 四个写操作没有 `try/catch` | 后端断开时页面空白、按钮永久禁用、无任何提示 | 统一 `loadJSON` + 错误文案 + `finally` 恢复按钮 |
| F-10 | P2 | `swap.html:247-252` | 文档级 keydown 吞掉 Enter/方向键 | 键盘用户无法用 Enter 触发该页任何按钮（撤销/详情/保留/换/保存） | 仅在卡片或非交互元素上处理 |
| F-11 | P2 | `app.js:838-846,233`；`store.html:887` | 关键 fetch 无超时/取消（plan、status、state、outdated、run） | 后端卡住时按钮停在「正在生成计划…」，只能刷新 | `AbortController` + 超时 + 可取消 |
| F-12 | P2 | `app.js:436-441,366-445` | 列表行的详情开关是 `div` + click，无 `role`/`tabindex` | 读屏器无法打开详情，Tab 也到不了 | 行改 `button` 或加 `tabindex=0` + Enter/Space |
| F-13 | P2 | `toollists.html:293,317`；`audit.html:375,396,441`；`swap.html:179`；`app.js:509-516` | 链接 URL 只转义字符、不校验 scheme | 导入清单里的 `javascript:` 链接点一下就执行 | 白名单 `http(s)` |
| F-14 | P2 | `toollists.html:10-23`；`swap.html:11-21`；`audit.html:11,190`；`health.html:10-16`；`share.html:10-16` | 五个子页面各自复制一套调色板 | 改 `styles.css` 令牌不会传导，页面间会慢慢漂 | 删掉本地 `:root`，只用 `styles.css`（`store.html:9-13` 已写明该规则） |
| F-15 | P2 | `app.js:105-133`；`store.html:440-451`；`icons.go:89-186` | 每行一次 `/api/icon`，未命中时服务端要多跳 | 首屏 53 行 ≈ 53 个请求，冷缓存时明显变慢 | 一次批量接口或首屏只取可视区 |
| F-16 | P3 | `store.html:770-785` | `loadList` 无序号守卫 | 快速连点清单标签，旧响应会盖住新视图 | 复用搜索的 `S.seq` 模式 |
| F-17 | P3 | `app.js:1304-1321` | 切预设后 `state.source` 未同步（响应里有 `source` 但没用） | 已安装状态缓存键错位，切回来时可能先闪一下错的「已安装」 | 用响应里的 `source` 更新 `state.source` |
| F-18 | P3 | `nav.js:169-172` | `<header role="navigation">` 里再套 `<nav>` | 读屏器出现两个导航地标，且丢了 banner 语义 | 去掉 header 上的 `role` |
| F-19 | P3 | `store.html:275,752-759` | `role="tablist"`/`role="tab"` 但没有 `tabpanel`/`aria-controls` | ARIA 结构不完整，读屏器读不出「标签对应哪块内容」 | 补 `tabpanel`，或去掉 role 当普通按钮 |
| F-20 | P3 | `scroll.js:13-45` | 每个 scroll 事件都读 `scrollHeight/clientHeight` 并 `querySelectorAll` | 滚动时反复强制同步布局 | 只对 `e.target` 判一次，用 `IntersectionObserver`/缓存 |
| F-21 | P3 | `health.html:92,101` | `pm.error` 未转义拼进 `row()` 的 `innerHTML` | 包管理器错误文本里带标记时执行（可能性低） | `row()` 内部统一 `esc()` |
| F-22 | P3 | `settings.html:386-434` | 录制快捷键时对**所有**按键 `preventDefault` | 按 Tab 无法离开录制态，只能按 Esc | 只拦非 Tab 键 |
| F-23 | P3 | `styles.css` `.mini`(26px)/`.btn`(32px)/`navseg a`(30px) | 触控目标小于 `DESIGN-SYSTEM.md §三` 要求的 44px | 触屏/精细操作时容易点错（仍满足 WCAG 2.2 AA 的 24px） | 提到 36–44px 或加透明热区 |
| F-24 | P3 | `index.html:346-386` vs `cmdk.js` | 主界面内联复制了一份命令面板 | 两个面板行为不一致（无分组、无最近使用、无重复初始化守卫） | 主界面改加载 `cmdk.js` |

---

## 详情

### F-01（P0）主界面每次渲染都把整份设置覆盖成默认值

**证据**

```js
// app.js:659-667  —— 只发一个字段
function saveSelection() {
  try {
    fetch("/api/settings", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ selectedIds: [...state.selected] }),   // ← 只有 selectedIds
    });
  } catch (_) { /* best-effort */ }
}
```

```js
// app.js:574-586  —— updateStats 每次都调它
function updateStats() {
  ...
  saveSelection();
}
```

`updateStats()` 在 `loadStatus()` 里被调用两次（`app.js:230`、`250`，缓存命中时 `225`），在 `loadSelection()`（`:676`）里一次，在勾选/全选/反选/清空里各一次。**每次打开主界面都会至少触发 2 次 POST。**

```go
// internal/gui/settings.go:227-245 —— 服务端是整体覆盖语义
//	POST /api/settings → 保存（整体覆盖）
case http.MethodPost:
	var body Settings
	if err := json.NewDecoder(...).Decode(&body); err != nil { ... }
	if err := SaveSettings(body); err != nil { ... }
```

`body` 里除 `SelectedIds` 外全是零值，`SaveSettings` → `normaliseSettings`（`settings.go:103-139`）只补 `Theme` 和空快捷键，**布尔值与 `Behavior` 一律留在零值**，然后 `os.WriteFile` 整份写回。

**后果（都是静默的）**

- `theme` → `"auto"`：用户在设置页选的「深色」在下一次加载时失效（服务端 `themeAttr()` 读的就是这个文件）。
- `behavior.proxy` → `""`：`engineOptions`（`settings.go:320-321`）读它，代理配置消失后安装直连，在需要代理的网络里表现为「安装全部失败」。
- `behavior.retryCount/retryDelay` → `0`。
- `autoCheckUpdate` → `false`：启动检查更新被悄悄关掉。
- `confirmBeforeRun` → `false`（该字段目前没有消费方，属另一处死配置）。

**修法**：优先改服务端——`POST /api/settings` 用指针字段或 `map[string]any` 做增量合并；退一步前端先 `GET /api/settings`、合并后整份 POST，并加 300ms 防抖。附带补一条测试：只 POST `{selectedIds}` 后断言 `theme`/`proxy`/`autoCheckUpdate` 不变。

---

### F-02（P1）导入清单的 `title` → 命令面板 `innerHTML`（完整数据流）

1. 网页上的「导入这份清单」→ `sis://import?url=<encoded>`，客户端把链接放进首屏 URL。
2. `app.js:139-172 handleProtocolImport()` 取出 `url`，`POST /api/toollist/import-url`。
3. `internal/gui/import_url.go:91-109`：`toollist.Parse(data)` 后**只校验 `cat.ID`**（`toollistIDRe`），`Title` 原样 `addImported(cat)`。
4. `internal/gui/gui.go:516-533 catalogSummary()` 把 `"title": c.Title` 原样放进 `/api/toollists`。
5. `cmdk.js:78-85` 取 `b.title` 拼命令名：`CMDS.push({ t: "逐条决策 · " + b.title, ... })`。注意这里有一道 `if (b.equivalences > 0)`，所以恶意清单要带至少一组 `equivalences`（一行 YAML 的事，`index.html:360` 是同一个条件）。
6. `cmdk.js:134-138` 把它拼进 `innerHTML`：

```js
html += '<li class="cmdk-item ' + (i === sel ? "on" : "") + '" data-i="' + i + '">' +
  '<div><div class="ct">' + c.t + '</div><div class="cd">' + c.d + '</div></div>' +   // ← c.t 未转义
  '<span class="ck">↵</span></li>';
...
list.innerHTML = html;
```

7. 用户按 Ctrl+K（默认快捷键）→ 脚本在 `http://127.0.0.1:<port>` 源内执行。

**同一份数据的第二个渲染点**：`index.html:358-369` 内联命令面板同样 `"逐条决策 · " + b.title` 后 `${c.t}` 进 `list.innerHTML`，未转义。

**为什么值得当 P1 而不是 P2**：执行上下文是应用自身源，`GET /api/llm` 会返回已保存的 `api_key`（`app.js:1174` 就把它填进输入框），`POST /api/run?action=install&ids=...` 能装任意软件，`POST /api/settings` 能改设置——一次导入 + 一次 Ctrl+K 就能拿到这些能力。前置条件是"用户导入了别人的清单"，而这个功能的产品定位就是分享清单。

**修法**：两处 `paint()` 改成 `document.createElement` + `textContent`（和 `store.html` 的写法一致）；同时在 `catalogSummary` 里对 `title` 做长度与字符收敛。CSP（`script-src 'self'`）可以作为兜底，但当前没有任何 CSP 响应头。

---

### F-03（P1）`license` 兜底分支未转义

```html
<!-- toollists.html:290 -->
<span class="chip ${esc(it.license)}">${LIC[it.license]||it.license}</span>
<!-- toollists.html:309 -->
<span class="chip ${esc(eq.to.license)}">${LIC[eq.to.license]||eq.to.license}</span>
<!-- audit.html:379 / :400 -->
<span class="chip ${esc(r.license)}">${LIC[r.license]||r.license}</span>
```

`LIC` 只有 `oss/free/freemium/paid` 四个键，其余值一律落进后面的裸插值。数据源同上（导入的 YAML，`toollist.Parse` 不校验 `license` 取值）。渲染时机：在「精选清单」左侧栏点开那份导入的清单（`loadToollist` → `render`），或在「环境体检」页的下拉里选中它——即**只要看到它渲染出来就已经执行**，不需要点击条目本身。

`share.html:91` 是正确写法（`LIC[it.license]||esc(it.license)`），说明这是逐点手工转义的漏项，不是设计选择。

**修法**：四处补 `esc()`；更稳的是把 `license` 收敛成枚举（服务端 `toollist` 校验时就拒绝未知值），前端只做查表。

---

### F-04（P1）`/api/info` 回显的 `id` 进 `meta.innerHTML`

```js
// app.js:479-487
const dm = (label, value, mono) =>
  `<span class="dm"><span class="dm-l">${label}</span><span class="dm-v${mono ? " mono" : ""}">${value}</span></span>`;
meta.innerHTML =
  (knownVersion(r.version) ? dm("版本", r.version) : "") +
  (knownVersion(r.updated) ? dm("最近更新", r.updated) : "") +
  (kindLabel(r.kind) ? dm("类型", kindLabel(r.kind)) : "") +
  dm("包 ID", r.id || p.id, true);          // ← r.id 原样拼进去
```

服务端把查询参数原样回显：

```go
// internal/gui/gui.go:878-880
writeJSON(w, http.StatusOK, map[string]any{
	"name": info.Name,
	"id":   name,          // name = r.URL.Query().Get("name")
	...
```

**可达路径（完整）**

1. `toollists.html:383-399 saveAsPreset()` 把清单条目的 `it.winget || it.brew` 当包 ID，`POST /api/preset?action=save`。
2. `gui.go:1148-1191` 只取 `raw["id"].(string)`，**不做任何校验**，`preset.Save` 之后 `s.loadPreset(...)`，会话切到这份预设。
3. `/api/state` → `app.js:179 state.packages`。
4. 用户点该行 → `app.js:464 fetch("/api/info?name=" + encodeURIComponent(p.id))`。
5. 服务端回显 `id` → `app.js:481` 拼进 `innerHTML`。

另一条等价入口：`POST /api/manifest/add`（`manifest_add.go:37-41`，同样只 `TrimSpace`）写入清单文件后重新加载。

**修法**：`dm()` 的 `value` 一律 `esc()`；`app.js:538` 的 `u.date` 同理（`li.innerHTML = \`<span class="upd-d">${u.date}</span>...\``）。服务端侧建议对 `id` 做字符白名单，避免任何回显类问题。

---

### F-05（P1）确认弹层里 Enter 恒等于「确认」，抵消了危险操作的焦点保护

```js
// app.js:748-754 —— 危险操作默认焦点在「取消」
(opts.danger ? $("cfCancel") : ok).focus();
```

```js
// app.js:811-835 —— 捕获阶段拦截，Enter 直接 settleConfirm(true)
document.addEventListener("keydown", (e) => {
  if ($("confirm").hidden) return;
  if (e.key === "Escape") { ...; settleConfirm(false); }
  else if (e.key === "Enter") {
    e.preventDefault(); e.stopImmediatePropagation();
    settleConfirm(true);            // ← 不管焦点在哪，都是「确认」
  } else if (e.key === "Tab") { ... }
}, true);
```

`app.js:944-954` 的卸载确认是 `danger:true`，焦点在 `#cfCancel`。用户看到「卸载不能撤销」后按 Enter（最自然的"确认我看到了"）→ `settleConfirm(true)` → `run("uninstall", ids)`。`AGENTS.md`「危险操作的默认焦点放在『取消』上」和 `LESSONS.md` 的同条规则在这里被绕过了。

**修法**：Enter 不要劫持，让浏览器把 Enter 派发给当前聚焦按钮（原生 `<button>` 自带）；只保留 Tab 的焦点陷阱与 Esc。

---

### F-06（P1）两套主题下的弱文字对比度不达 AA

`DESIGN-SYSTEM.md §四` 自己写的是「正文对比度 ≥ 4.5:1」。实测（相对亮度按 WCAG 公式计算）：

| 组合 | 比值 | 用在哪 |
|---|---|---|
| `--faint #9A9384` on `--paper #F4EFE6`（亮） | **2.66** | `.st-sec-sub`、`.rm`、`.hint`、`.detail-offline`、`.kbd-list` 等 11–12px |
| `--faint` on `--panel #FBF8F1`（亮） | **2.88** | 面板内标签 |
| `--faint #6F6858` on `--paper #16140F`（暗） | **3.33** | 同上 |
| `--faint` on `--panel #1D1A13`（暗） | **3.14** | 同上 |
| `--copper #A9762A` on `--paper`（亮） | **3.45** | `.st-marks`（12.5px）、`.chip.freemium` |
| `--muted #6E6B60` on `--paper`（亮） | 4.66 | 勉强达标 |

**修法**：`--faint` 提到 ≈`#7C7468`（≈4.5）或把 11–12px 的弱信息改用 `--muted`；`--copper` 亮色提到 ≈`#8A5F1F`。改完把上表写成测试/脚本常量，避免回归。

---

### F-07（P2）主界面 toast 没有 live region，而它是错误提示的唯一出口

```js
// app.js:1144-1157
function toast(msg) {
  toast.el = toast.el || document.createElement("div");
  const el = toast.el;
  el.textContent = msg;
  el.style.cssText = "position:fixed;...;opacity:0;transition:opacity 180ms cubic-bezier(.23,1,.32,1)";
  document.body.appendChild(el);
  ...
}
```

`app.js` 里所有「状态没取到」「导入失败」「生成计划失败」都只走这个函数（如 `:246`、`:905`）。对比：

```html
<!-- store.html:334 -->
<div class="st-toast" id="toast" role="status" aria-live="polite"></div>
```

`settings.html:497-511` 的 toast 也显式设了 `role="status" aria-live="polite"`。三份实现三套行为，主界面（用户停留最久的那个）恰好缺。

顺带：内联 `style.cssText` 硬编码了过渡曲线，绕过 `styles.css` 的 `--ease-out` 与 `prefers-reduced-motion` 块（`styles.css:777` 的列表里没有 toast）。

**修法**：给 toast 一个固定节点（写在 HTML 里）并带 `role="status"`，样式移进 `styles.css` 并纳入 reduced-motion 降级。

---

### F-08（P2）把 `aria-live` 挂在整个列表容器上

```html
<!-- index.html:186 -->
<div id="list" class="list" aria-live="polite"></div>
```

`app.js:293-364 render()` 每次调用都 `listEl.innerHTML = ""` 再逐行重建，而 `render()` 由搜索框 `input`（`:1366-1378`）、反选、全选、清空、加载预设触发。`store.html:276` 的 `#listBody` 同样如此（切清单标签即整块替换）。

**修法**：live region 只放一句摘要（如「找到 12 项，3 项已安装」），列表本身去掉 `aria-live`。

---

### F-09（P2）`settings.html` 的四个写操作没有错误处理

```js
// settings.html:248-257
async function load() {
  const r = await fetch("/api/settings").then((r) => r.json());   // 无 try/catch
  cfg = r.settings;
  ...
}
...
load();          // :620，IIFE 里也没有 catch
```

`save()`（`:259-285`）同样没有 `try/catch`，`#clearIcons`（`:588-601`）与 `#resetAll`（`:603-618`）里的 `await fetch(...).then(r=>r.json())` 也没有。后果：

- 后端已退出 → `load()` 抛未捕获 rejection，页面停在 `…` 占位（`#aboutVersion` 等），没有任何错误态。
- `save()` 失败 → toast 不出现，用户以为已保存（`cfg` 已在本地 `Object.assign` 过）。
- `#clearIcons` 失败 → `btn.disabled = true` 之后永远不再恢复（恢复代码在成功路径里）。

**修法**：抽一个 `loadJSON`（`store.html:400-412` 已有现成实现），统一 `try/catch/finally` 与三段式错误文案。

---

### F-10（P2）`swap.html` 的文档级按键吞掉 Enter，按钮全部失效

```js
// swap.html:247-252
document.addEventListener("keydown",e=>{
  if(e.key==="ArrowLeft"){e.preventDefault();act("keep");}
  else if(e.key==="ArrowRight"){e.preventDefault();act("swap");}
  else if(e.key==="Enter"){e.preventDefault();const c=$(".card.c0");if(c)c.classList.toggle("flipped");}
  else if(e.key==="z"||e.key==="Z"){e.preventDefault();undo();}
});
```

没有检查 `e.target`。焦点在「把已换的存成安装清单」上按 Enter → 卡片翻面，按钮不触发（`preventDefault` 阻止了原生 click）。该页共有 6 个按钮（`#undoBtn` `#flipBtn` `#keepBtn` `#swapBtn` `#resetBtn` `#saveBtn`），键盘用户只能用 Space 或鼠标。

**修法**：`if (e.target.closest("button,a,input")) return;`，或只在 `#stage` 上监听。

---

### F-11（P2）关键请求没有超时与取消

```js
// app.js:838-846
async function fetchPlan(action, ids) {
  try {
    const r = await fetch(`/api/plan?action=${action}&ids=${encodeURIComponent(ids.join(","))}`);
    if (!r.ok) return null;
    return await r.json();
  } catch (e) { return null; }
}
```

`fetchPlan`、`loadStatus`（`:233`）、`loadState`（`:178`）、`updates.js:41`、`store.html:887`（`/api/plan`）都没有 `AbortController` 或超时。`/api/plan` 要跑包管理器查询（注释里写实测 53 项约 2 秒），`/api/search` 要问三路后端（5–15 秒）。对比之下 `runRepoSearch`（`:1407-1430`）和 `enrichPurposes`（`store.html:623-626`）都正确实现了取消。

后果：后端卡住时 `setPlanning(true)` 的按钮文案停在「正在生成计划…」且 `#install` 保持 disabled，用户唯一的出路是刷新页面。

**修法**：给这几个调用统一包一层 `withTimeout(ms)`，并在 UI 上保留「取消」入口（搜索区已有先例）。

---

### F-12（P2）列表行的详情开关不是可聚焦控件

```js
// app.js:370-441
const row = document.createElement("div");
row.className = "row";
row.dataset.id = p.id;
...
row.addEventListener("click", (e) => {
  if (e.target === cb) return;
  toggleDetail(wrap, row, p);
});
```

`row` 是 `div`，没有 `role`、没有 `tabindex`、没有键盘处理；唯一的等价入口是 `j`/`k` + Enter（`:1127-1141`），而这条路径只在"已经用 j/k 移动过"之后才生效（`if (kbIndex < 0 && onControl) return;`）。读屏器把整行当成静态文本，无法激活。行内的 `checkbox` 可聚焦，但打开详情的语义不在它身上。

**修法**：行改 `<button>`（或加 `tabindex="0" role="button"` + Enter/Space），`aria-expanded` 反映展开状态。

---

### F-13（P2）链接 URL 只转义字符，不校验 scheme

```html
<!-- toollists.html:293 -->
${src?`<div class="item-links"><a href="${esc(src)}" target="_blank" rel="noopener">官方 / 来源</a></div>`:""}
```

`esc()` 只处理 `& < > " '`，`javascript:alert(document.domain)` 原样通过。同样写法出现在 `toollists.html:317`、`audit.html:375,396,441`、`swap.html:179`，以及 `app.js:509-516 addLink()`（`a.href = href`，来源是 `/api/info` 的 `homepage`/`history_url`，即包管理器输出的元数据）。

`rel="noopener"` 只挡 `window.opener`，挡不住 `javascript:`。

**修法**：拼 href 前 `new URL(v, location.href)` 并断言 `protocol === "http:" || "https:"`，否则丢弃。

---

### F-14（P2）五个子页面各复制一套调色板

```css
/* toollists.html:10-23 */
:root{
  --paper:#F4EFE6; --card:#FBF8F1; --ink:#1C1B17; --muted:#6E6B60;
  --faint:#9A9384; --line:#DDD6C7; ...
}
```

同样的块在 `swap.html:11-21`、`audit.html:11,190`、`health.html:10-16`、`share.html:10-16`。而 `store.html:9-13` 的注释明确写着相反规则：

> 颜色一律取 styles.css 的纸墨变量，深浅色由那边的 `prefers-color-scheme` 决定，这里不重复定义一套。

影响：`styles.css` 里改令牌（比如 F-06 修对比度）不会传导到这五页；页面级 `:root` 与 `styles.css` 的 `:root` 同特异性且更晚出现，等于把亮色令牌钉死在副本里。暗色目前侥幸没坏，因为 `styles.css` 用的是 `:root:not([data-theme="light"])`/`:root[data-theme="dark"]`（特异性更高）。

**修法**：删掉本地 `:root` 块，只保留页面独有的尺寸/布局变量。

---

### F-15（P2）图标：每行一次请求，服务端未命中时要多跳

```js
// app.js:114-131
const img = document.createElement("img");
img.alt = ""; img.loading = "lazy";
...
img.src = slug ? `/icons/${slug}.svg` : iconURL(p.id, p.name);   // 每行一个 /api/icon
```

服务端 `handleIcon`（`icons.go:89-186`）在磁盘缓存未命中时依次：两个 CDN（`iconSources`）→ 本机提取（`installedIcon`）→ Iconify 按名搜索 ×2 → 返回 1×1 占位。冷缓存首屏 53 行就是 53 个请求，每个请求最坏要串 5 次外部调用；`loading="lazy"` 只救可视区之外的行。

**修法**：加一个 `POST /api/icons`（批量 id → 结果），首屏只请求可视区 12–20 个；服务端对 `handleIcon` 加并发上限，避免一次性打满。

---

### F-16 / F-17 / F-18–F-24（P3 摘要）

- **F-16** `store.html:770-785 loadList()` 没有序号守卫：`search()` 有 `S.seq`（`:654,686`），切清单没有。快速连点两个清单标签，慢的那个后到就盖掉当前视图。
- **F-17** `app.js:1304-1321 loadPresetByName()` 收到 `r.source`（`gui.go:1110` 有返回）却不用，`state.source` 停在旧值 → `sessionStorage` 缓存键（`:238`）与真实来源错位。
- **F-18** `nav.js:169-172`：`header.setAttribute("role","navigation")` 之后又在里面建 `<nav>`，两个导航地标；`<header>` 原本的 `banner` 语义被覆盖。
- **F-19** `store.html:275` `role="tablist"` + `:752-759` `role="tab"`，但没有 `tabpanel`/`aria-controls`/方向键支持。
- **F-20** `scroll.js:13-45`：每个 `scroll` 事件都对 `documentElement`、`body` 和 `querySelectorAll("main, .list, .main")` 调 `scrollable()`（读 `scrollHeight`/`clientHeight`），滚动时反复强制同步布局。
- **F-21** `health.html:101`：`pm.error` 直接进 `row()` 的 `innerHTML`（`:92`）。数据来自 `backend.Detect()` 的错误文本，攻击者不易控制，但同类缺陷应统一转义。
- **F-22** `settings.html:391-433`：录制快捷键时 `onKey` 对每个按键 `e.preventDefault()`，`normalise()` 返回空（Tab/Dead/纯修饰键）时只是 `return`，监听器仍挂着 → Tab 出不去。
- **F-23** `.mini` 26px（`styles.css:751`）、`.btn` 32px、`.navseg a` 30px，低于 `DESIGN-SYSTEM.md §三`「触控目标 ≥ 44px」。
- **F-24** `index.html:346-386` 内联了第二份命令面板，与 `cmdk.js` 漂移：无分组标题、无最近使用、无 `window.__cmdkInit` 守卫；两者共用 `.cmdk` 类但样式来自不同地方。

---

## 没做什么（限制说明）

- **没有启动 `sis web`，也没有跑 `test/browser/ui-check.mjs`**：它需要起真实服务 + Edge，且会走 `/api/plan`（要调 winget）。本次只做静态审计，因此**焦点相关结论（F-05、F-10、F-12、F-22）来自代码路径推演，不是浏览器实测**；修复后建议按 `test/browser/README.md` 补一条「卸载确认框焦点在取消、按 Enter 不卸载」的用例。
- 没有验证 SSE 断线重连：`app.js:1064` 与 `updates.js:431` 的 `onerror` 都会 `close()`，`/api/run` 服务端用 `context.WithoutCancel`（`gui.go:1372`）跑完，因此**没有发现重连风暴或重复提交的路径**（这是检查过并排除的项，不是漏查）。
- 没有审计 `docs/` 下的原型文件与 `index.html`（仓库根的 GitHub Pages 落地页），它们不在 GUI 运行时范围内。
