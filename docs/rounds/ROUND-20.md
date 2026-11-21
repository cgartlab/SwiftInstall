# Round 20 · 发布 Runbook 与发布后检查脚本

> 日期：2026-11-21

## 交付

| 项 | 说明 |
|---|---|
| `docs/RUNBOOK.md` | 推 tag 后看哪几个 job、各步正常耗时、7 类失败的排查表、回退原则、收尾清单 |
| `scripts/post-release-check.sh <tag>` | 发布后自动跑：真下载 + 真校验两份 dmg、`sis update` 对齐 latest、打印人工清单 |

## 两条被写死的原则

1. **不删 tag、不重推**：已下载用户的 `SHA256SUMS` 会永久对不上。坏了就发更高版本。
2. **产物坏 ≠ 说明错**：只是文案问题直接编辑 Release，不重新构建。

## 验证

```
./scripts/post-release-check.sh            → 用法提示，exit 2
./scripts/post-release-check.sh 0.5.0      → 拒绝：需要 v 前缀，exit 2
./scripts/post-release-check.sh v0.5.0     → 当前未发布，正确报"取不到 release"并给排查指引
make verify                                → 全绿
```
