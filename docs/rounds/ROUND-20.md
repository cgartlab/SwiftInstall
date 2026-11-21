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

## QA 第二十二轮

| 级别 | 问题 | 处理 |
|---|---|---|
| P1 | 排查表第 5 行根因错：`body_path` 与 `generate_release_notes: true` 同时存在时，英文 commit 列表**追加**在正文后，不是「文件缺失才生成」 | `release.yml` 去掉 `generate_release_notes`；缺失说明时写占位正文（避免 `body_path` ENOENT）；runbook 改写根因与处置 |
| P2 | 「任何一步红，Release 就不完整」对 verify job 不成立 | 区分：release 前的 job 红=产物缺失；verify 红=已发布但校验不过，直接走回退 |
| P2 | `sis update` 网络失败被误判为发布失败 | 与 preflight 一致优先用 `gh` token；失败只提示「核验未完成」，不置 fail |
| P2 | 预发布 tag 永远显示 latest 不一致 | rc tag 跳过 latest 判断并说明原因 |
| P2 | 三份收尾清单不一致，且缺「实机安装」这一唯一端到端证据 | RUNBOOK/CHECKLIST/脚本统一，补「能进主界面」 |
| P3 | `git tag -d` 前未确认远端 | 增加 `git ls-remote` 前置检查 |
| P3 | 参数拼错被静默忽略、换目录运行失败 | 校验参数个数；脚本自动切到仓库根 |

## 验证

```
./scripts/post-release-check.sh            → 用法提示，exit 2
./scripts/post-release-check.sh 0.5.0      → 拒绝：需要 v 前缀，exit 2
./scripts/post-release-check.sh v0.5.0     → 当前未发布，正确报"取不到 release"并给排查指引
make verify                                → 全绿
```
