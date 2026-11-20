# GUI 单一外壳架构（UI Shell）

> 适用版本：v0.5（重做）。旧的多页面实现（6 个独立 HTML + 两套命令面板）已删除。
> 设计决策见 `UI-REDESIGN-PLAN.md`；对标资料见 `UI-REFERENCES.md`。

## 一、结构

```
internal/gui/assets/
  index.html        唯一页面：外壳 + 6 个视图的 markup
  ui/tokens.css     颜色 / 字号 / 间距 / 圆角 / 动效（唯一事实源）
  ui/components.css 组件与布局
  ui/shell.js       路由、数据、渲染、动效、命令面板
  icons/*.svg       软件图标
```

Go 侧：`/`、`/audit`、`/toollists`、`/swap`、`/health`、`/share` 全部返回 `index.html`，
由前端按路径或 `#/view` 决定初始视图。**新增视图不需要新增路由。**

## 一之二、宿主：桌面 / 网页 / 云端（同一份 UI）

服务端在返回 `index.html` 时替换 `<!--SIS_BOOT-->`，注入
`window.__SIS_HOST__`（`native` / `web` / `cloud`）与 `window.__SIS_VERSION__`。

| 宿主 | 触发 | 界面差异 |
|---|---|---|
| 桌面版 | `.app` 双击 → `gui --native` | `html[data-host="native"]`：标题栏左让 84px 避红绿灯、可拖动 |
| 网页版 | `sis gui` | 状态栏徽标「网页版」 |
| 云端 | `sis gui --host cloud`（服务端部署） | 侧栏显示「登录」，徽标「云端」 |

**架构约定**：三种宿主共用同一套组件与令牌，不允许出现"桌面一套、网页一套"。
差异只允许出现在：窗口装饰、账号/计划入口、状态栏徽标。

## 二、视图

| id | 名称 | 职责 | 状态 |
|---|---|---|---|
| `library` | 清单 | 当前清单的软件、状态、勾选、执行 | 空 / 骨架 / 列表 / 执行中 |
| `discover` | 发现 | 精选清单浏览、设为安装清单、导入导出 | 加载 / 网格 / 详情 |
| `scan` | 体检 | 扫描 → 报告（可换 / 建议 / 够用） | 待开始 / 扫描中 / 报告 / 失败 |
| `decide` | 决策 | 平替逐条取舍（拖拽或键盘） | 卡池 / 翻面 / 完成 |
| `health` | 自检 | 环境状态行 | 检查中 / 结果 |
| `share` | 分享 | 清单海报、下载 PNG、复制文案 | 预览 |

切换方式：侧栏按钮、`1`–`6`、工具栏 `‹ ›`、`←/→`、`⌘K`。视图切换带方向感（前进从右、后退从左）。

## 三、令牌

全部定义在 `ui/tokens.css`，组件内**不允许出现裸色值与魔法数字**。

- 颜色：`--base/--surface/--sunken/--ink/--ink-2/--muted/--faint/--line/--accent/--accent-soft/--danger/--warn`
- 字号：仅 4 级 `12 / 13 / 15 / 22`
- 间距：`4 / 8 / 12 / 16 / 24 / 32 / 48 / 64`
- 圆角：`6 / 10 / 14 / 999`，嵌套时内 = 外 − 间距
- 动效：`120 / 200 / 300 / 420ms`；缓动 `--ease-out`、`--ease-in-out`、`--ease-spring`

对比度：`--muted` 与 `--faint` 在亮/暗两种底色上均 ≥ 4.5:1（旧版 `--faint` 只有 2.66:1）。

## 四、动效规则

| 位置 | 动效 | 时长 |
|---|---|---|
| 视图切换 | 交叉淡入 + 4px 纵向位移（同层，不做横向滑动） | 180ms `--ease-out` |
| 侧栏指示条 | 共享元素滑动 | 300ms `--ease-spring` |
| 列表进入 | 每行 22ms 错峰，上限 10 行 | 300ms |
| 数字（统计） | 从 0 数到目标值 | 520ms |
| 详情列 | 从右浮入 8px | 200ms `--ease-out` |
| 决策卡回弹 | 未过阈值时弹回 | 300ms `--ease-spring` |
| 扫描进度 | 圆环 stroke-dashoffset | 200ms |
| 选择条 | 出现/收起（max-height） | 200ms |

`prefers-reduced-motion`：全部动画压到 0.01ms，视图切换直接显示。
`prefers-reduced-transparency`：阴影令牌置空，浮层退回实底。

## 五、组件

`rail` · `titlebar` · `toolbar` · `view-title/sub` · `seg`（分段） · `field`（搜索） · `select` ·
`rows/row` · `pill`（状态） · `chip`（标签） · `btn`（primary/ghost/danger/icon/sm/lg） ·
`drawer`（详情/设置） · `skeleton` · `ring`/`bar`（进度） · `toast` · `empty` · `stats` ·
`deck`（决策卡） · `poster`（分享） · `cmdk`（命令面板） · `progress-dock`（执行进度）

## 五之一、空态与加载的优先序

判定顺序固定为：**执行中 → 加载中（骨架）→ 清单真空 → 无匹配**。
先判「无匹配」再判「加载中」会让人看到"没有结果"闪一下再变成列表（Raycast 明确规定的顺序）。

## 六、可访问性

- 所有交互元素可 Tab 到达，`:focus-visible` 统一 2px 强调色描边。
- 浮层用 `role="dialog" aria-modal="true"`；`Esc` 关闭；toast 用 `role="status" aria-live="polite"` 且 `pointer-events:none`（不遮挡点击）。
- 列表支持 `j/k` 移动、`空格` 勾选、`Enter` 打开详情。
- 状态不只靠颜色表达（"已安装 / 未安装"始终有文字）。

## 七、测试与验收

- `go test ./internal/gui/`：外壳内嵌、路由 200、API 契约。
- `bash scripts/regression.sh`：CLI 矩阵 + 跨平台构建 + GUI 路由（含 `/ui/shell.js`、`/ui/tokens.css`）。
- 视觉验收：headless Chromium 打本地 `sis gui` 逐视图截图（见 `docs/screenshots/gui-*`）。
