# Round 42 · 最终一致性核对

> 日期：2026-11-21

## 目的

不写功能，只核对"文档说的"与"仓库实际"是否一致——发布前最后一道人工检查。

## 权威数字（`scripts/docs-stats.py`）

```
12 1 47 8 47 8 279 279 32 14 17
```

| 含义 | 值 | 出现在 |
|---|---|---|
| macOS 清单 / Windows 清单 | 12 / 1 | STATUS、ROADMAP、RELEASE-NOTES |
| macOS 条目 / Windows 条目 | 252 / 52 | 同上 |
| macOS 平替 / Windows 平替 | 47 / 8 | 同上 |
| zh / en 键数 | 279 / 279 | STATUS、RELEASE-NOTES |
| 站点文件 | 32 | STATUS、ROADMAP |
| 含测试包 / 总包 | 14 / 17 | STATUS |

tokens 现在是 **brew 253 / winget 52**：253 比 252 多出的是平替目标去重后的那一个
（Capso），已写进 `kind` 那轮的文档。

## 查出的问题

| 问题 | 处理 |
|---|---|
| STATUS P1 行有一句双括号「（含平替目标）（支持…）」 | 改为单句 |
| `docs/rounds` 缺 `ROUND-15.md`，编号不连续 | **不重排**（26 个文件与 CHANGELOG 的 Round 引用都会受牵连）；在 `DEVELOPMENT-PROCESS.md` 记明"历史缺口，新轮次继续递增" |
| CHANGELOG `[Unreleased]` 为空、所有条目在 `[0.5.0]` | 符合现状：0.5.0 尚未打 tag，这些改动都属于该版本 |

## 最终验证

```
make verify        全绿
make rehearse      三步通过（verify → simulate-release → preflight 七项）
sis version        sis 0.5.0
check-docs         数字一致、无过期口径
```

## 结论

**0.5.0 代码、内容、产物、文档四层一致。** 发布只差一条需要授权的 `git tag`。
