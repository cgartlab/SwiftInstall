# Round 36 · 暗色主题的三态切换

> 日期：2026-11-21

## 背景

标题栏一直有个太阳按钮，但点了只弹一句"主题跟随系统设置"——它不是开关，是个假控件。
暗色令牌其实早就存在（`prefers-color-scheme`），只是没有手动入口。

## 改了什么

| 位置 | 变化 |
|---|---|
| `tokens.css` | 暗色变量从 `@media` 改为 `:root[data-theme="dark"]`；补 `color-scheme`，让复选框/滚动条跟随主题 |
| `index.html` | 样式表之前的内联脚本先定主题（读 `?theme=` → localStorage → 系统），避免首屏闪白 |
| `shell.js` | 三态循环 system → light → dark，写 localStorage；`system` 时监听系统变化；按钮图标随模式切换（半圆/太阳/月亮） |
| i18n | `theme.system/light/dark` 与 `toast.theme`（279 键） |

## 为什么不用两套媒体查询

如果同时保留 `@media (prefers-color-scheme: dark)` 和 `[data-theme=dark]`，暗色变量要写两遍，
迟早不同步。改成"JS 把解析结果写到 `html[data-theme]`"，CSS 只有一处暗色定义，
系统模式由 JS 监听 `matchMedia` 维护——单一事实来源。

## 截图验证

- `?theme=dark` 下清单、自检两视图：背景 `#131211`、正文 `#ede9e1`、强调 `#7fb79e`；
- 复选框从"白块"变为深色描边（`color-scheme: dark` 生效）；
- 右上角图标变为月亮；浅色仍是太阳；跟随系统为半圆。

## QA 第三十九轮

QA 用 CDP 实测：三态循环、system 实时跟随、固定模式不跟随、刷新保持、首屏 10.4ms 写入
（first-paint 24ms，无闪白），暗色五视图对比度约 15:1。无 P0/P1。三处 P2 已修：

| 级别 | 问题 | 处理 |
|---|---|---|
| P2 | 首屏/切语言后按钮 title 与 aria-label 被 `sisI18n.apply` 重置为「切换主题」 | 去掉按钮上的 `data-i18n-title`，状态名只由 `applyTheme` 维护；切语言后再调用一次 |
| P2 | `?theme=dark` 会被写进 localStorage，永久改写用户偏好 | 查询参数只影响本次渲染（`applyTheme(mode, persist=false)`） |
| P2 | 暗色下分享海报导出为暗底图 | 海报固定浅色：`.poster` 作用域内重定义整套令牌 + `color-scheme: light`，canvas 改读 `.poster` 的令牌，预览与导出一致 |

修海报时踩到一个 CSS 细节：`color` 是继承值，只在 `.poster` 上改 `--ink` 不会改已继承的文字颜色，
必须显式 `color: var(--ink)`——第一次截图就是白底浅灰字。

## 验证

```
node -e "new Function(shell.js)"   语法通过
python3 scripts/i18n-check.py      279/279
make verify                        全绿
```

## 说明

`?theme=` 参数只用于分享/截图与排障，正常用户用按钮循环；localStorage 记住选择。
