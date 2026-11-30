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
