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

## 说明

体检入口页需要点击"开始体检"才出结果，headless 截图只能停在入口页；
结果区渲染由 QA 用 CDP 点击后截图复核。
