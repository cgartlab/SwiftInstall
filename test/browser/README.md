# 浏览器端交互验证

静态检查只能证明`index.html` / `app.js` / `styles.css` 里"该有的字符串都在"，
证明不了弹层打开后焦点在哪、Tab 会不会跑到背后的列表上、点按钮到底有没有反应。
这里用 Chrome DevTools Protocol 在真实浏览器里跑一遍。

## 为什么不在 CI 里

需要本机有 Chromium 内核浏览器（Edge 或 Chrome）且能启动它；CI 的 ubuntu runner
没有、windows runner 也不该为了这一步装桌面浏览器。所以它是**发布前手动跑一次**的工具，
CI 里由 `internal/gui/assets_wiring_test.go` 做结构性兜底。

## 怎么跑

```powershell
# 1. 起服务（任何端口都行，页面地址要和第 3 步一致）
go run ./cmd/sis/ web --no-open --port 8899 -f Windows/software_list.txt

# 2. 起一个带调试端口的浏览器（用户数据目录用临时的，避免碰你自己的配置）
& "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe" `
  --headless=new --disable-gpu --remote-debugging-port=9333 `
  --user-data-dir="$env:TEMP\edge-sis" http://127.0.0.1:8899/

# 3. 跑检查（PAGE_URL / CDP_PORT 可覆盖）
node test/browser/ui-check.mjs
```

全部通过时退出码为 0；任何一项失败会打印 `✗ 名称 — 详情` 并以非 0 退出。

## 覆盖的内容

| 检查 | 为什么值得测 |
|---|---|
| 打开后焦点在主按钮 | 键盘用户不必先 Tab 一遍 |
| Tab / Shift+Tab 在弹层内循环 | 模态框若让焦点逃走，视觉上像模态、键盘上不是 |
| Esc 关闭并把焦点还回去 | 关闭后焦点掉到 body 等于丢失位置 |
| 未选中时点安装不弹确认 | 空批次不该走到确认 |
| 全选后点安装弹出确认 | 真实点击路径是否接通 |
| 确认标题含数量、列出软件 | 标题必须来自 `/api/plan` 的真实计划，不能是写死文案 |

## 加新检查

`check(名称, 条件, 详情)` 收集结果，脚本最后统一输出。页面里需要触发的动作用
`evaluate(ws, "...")` 执行真实 JS（不要模拟 DOM，那等于自己测自己）。

## 点击扫描：`click-check.mjs`

```powershell
node test/browser/click-check.mjs
```

把 8 个页面在中文和英文下各加载一遍，**逐个点击页面上可交互的元素**，捕获
`Runtime.exceptionThrown`。退出码 0 表示零异常。

为什么单独有这一份：静态检查能证明「按钮在 DOM 里」，证明不了「点了会执行」。
`share` 页曾经有个真 bug——`LIC_KEY` 未定义，「下载图片」的处理函数整行抛
`ReferenceError`，按钮毫无反应；而当时所有检查都通过：元素在、`disabled` 是
`false`、文案也对。只有真点一下才看得见。

**安全闸门（两层，缺一不可）**：

1. 注入脚本包住 `fetch` 和 `EventSource`，打到 `/api/run`、`/api/uninstall`、
   `/api/install`、`/api/update` 的请求直接 reject——不可能真的装卸任何软件。
2. 按 id / 类名 / 文案跳过会写用户配置（`save` / `import` / `reset` / `delete`
   / `clear`）和装卸软件的控件；外链也不点。

下载 / 复制 / 导出是纯前端或只读下载，放开——上一轮那个 bug 正好在下载按钮上。

这条闸门的由来：第 75 轮误跑 `sis uninstall --yes`，删掉了用户 6 个软件。

## 故障态：`error-state.mjs`

```powershell
node test/browser/error-state.mjs
```

在页面脚本执行前把所有 `/api/*` 换成 500，再逐页加载，检查界面上有没有
**可读的说明**。退出码 0 表示每个页面都说得清楚。

这条检查抓到过三种「说错话」，正常路径下永远看不到：

| 现象 | 根因 |
|---|---|
| toollists 说「现在还没有可用的精选清单」，还建议去导入 YAML | `fetch` 之后没查 `r.ok`，500 的 JSON 能解析成功，被当成正常数据走进空状态 |
| audit 显示成「首次启动」，像从来没扫过 | 同上 |
| swap 永远停在「正在读取…」 | `load()` 已经把错误写好了，`apply()` 在 DOMContentLoaded 又用 `data-i18n` 覆盖回去 |

第三种的通用教训：**JS 会全权写入的元素不能带 `data-i18n`**。`apply()` 只跑一次，
但跑的时刻和异步结果谁先到不确定——数据先到，`apply()` 就把错误提示盖掉。
修法是让负责写入的 JS 先 `removeAttribute("data-i18n")`，这样首帧文案仍然由
`apply()` 翻译，之后不会再被覆盖。

配套：`internal/gui/app.js` 里的 `jsonOK()` 是标准写法（读服务端的 `error`，
没有就报「服务返回 HTTP <status>」）。新页面直接用，别裸调 `r.json()`。


