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

## 验证

```
node -e "new Function(shell.js)"   语法通过
python3 scripts/i18n-check.py      279/279
make verify                        全绿
```

## 说明

`?theme=` 参数只用于分享/截图与排障，正常用户用按钮循环；localStorage 记住选择。
