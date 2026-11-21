# Round 29 · 体检结果也能核对官网

> 日期：2026-11-21

## 为什么

体检视图会给出「可换的平替」与「还缺什么」两类建议。用户在这里看到软件名，然后决定要不要换——
这正是最需要官网入口的位置：他得先确认"换成的这个东西到底是什么"。

## 实现

| 位置 | 变化 |
|---|---|
| `audit.Recommendation` | 新增 `homepage` 字段 |
| `audit.Run` | 平替取 `eq.To.Homepage`，建议补充取 `it.Homepage` |
| 体检结果 UI | 每条建议下方显示「官网 · 域名」，`rel="noopener noreferrer"` |

`homepage` 为空时字段省略（用户自定义清单可能没有官网，不猜）。

## QA 第三十轮 P1

从体检报告进入决策时，`buildDeckFromReport` 没有映射 `homepage`，卡片上没有官网链接——
而 `/api/audit` 明明已经返回了该字段。已补上（并同时映射 `id`，避免保存清单时又退回显示名）。

教训：**同一个视图有两条入口时，两条都要走一遍**；只测其中一条会漏掉另一条的字段传递。

QA 终稿另有两条 P3，一并修掉：

- 体检 replaces 行右侧角色列一直为空：前端读的是 `x.from_role`，而 `/api/audit` 的字段是 `role`
  （`from_role` 只存在于清单的 equivalence）——改为 `x.role`；
- 补 `TestRunReplacesCarryTargetHomepage`：replaces 的官网必须取 `to.homepage`，
  不能取被替换软件的官网（原测试只覆盖了 adds）。

## 验证

接口实测（`/api/audit?toollist=av`）：

```
adds 17 条
  Aegisub → https://github.com/TypesettingTools/Aegisub/
  Audacity → https://www.audacityteam.org/
  BlackHole → https://existential.audio/blackhole/
```

- 新增 `TestRunRecommendationsCarryHomepage`；
- JSON 黄金快照随字段更新（`audit.json` 新增 homepage 类型）；
- `make verify` 全绿。

## 顺带：决策卡片也带官网

决策视图的平替卡片同样显示「官网 · 域名」（如 `官网 · kdenlive.org`）。
卡片本身可拖拽，所以链接必须阻止拖拽：`bindDrag` 的 pointerdown 里加
`if (e.target.closest("a")) return;`，否则点链接会变成一次拖拽判定。

## 验证

体检入口页需要点击"开始体检"才出结果，headless 截图只能停在入口页；
结果区渲染由 QA 用 CDP 点击后截图复核。
