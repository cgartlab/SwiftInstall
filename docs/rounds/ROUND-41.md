# Round 41 · 让 tokens 分清 formula 与 cask

> 日期：2026-11-21

## 起因

Round 40 把 Handbrake 的 token 从 `handbrake` 改成 `handbrake-app`，但当时 `tokens`
仍然报"252 全过"。原因是校验器**先查 cask、查不到再查 formula**，而 `handbrake`
恰好是一个 formula（CLI 包）——于是"装得上点什么"被当成了"这个 GUI 应用可用"。

这不是数据错误，是**校验器的语义缺口**。

## 改了什么

| 层 | 变化 |
|---|---|
| 数据模型 | `Item` 与 `equivalences[].to` 增加可选 `kind`（`formula` / `cask`）；留空表示沿用旧的自动探测 |
| 校验 | `kind` 非法值直接报错；两份清单 schema 都管 |
| tokens | 声明了 `kind` 就只查该类型；查不到时提示"同名 formula/cask 不算" |
| 数据 | Handbrake 三份清单与平替目标都标 `kind: cask` |
| 去重 | 同一清单里的去重键加入 `kind`，避免同 token 不同 kind 被折叠 |

## 为什么不做成"自动判定"

自动判定需要猜"这个条目是 GUI 还是 CLI"，猜错就是另一种假绿灯。
显式声明 + 留空兼容，是成本最低、语义最清楚的做法；存量 252 条不受影响。

## 测试

`TestCheckBrewTokensHonorsKind`：假 API 只提供 `formula/handbrake-app`：

- 未声明 kind → 通过（回退到 formula，符合既有行为）；
- 声明 `kind: cask` → **missing**（同名 formula 不算）。

## 验证

```
sis toollist verify --all --strict   13 份 0 问题
sis toollist lint --all             0 错 0 警
sis toollist tokens                 brew 252 / winget 52（带 GITHUB_TOKEN）
make verify                          全绿
```
