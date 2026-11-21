# Round 04 · P2 分发闭环（下载校验 + 首启引导）+ Playbook 返工

> 日期：2026-11-21
> 分支：`feat/p1-content`
> 团队：Lead（首启引导/集成/文档）、core-download（下载校验）、pb-refine（Playbook 返工）、qa-round4（审计）

## 目标

1. 自动更新从"只检查"推进到"下载 + SHA256 校验"（不自动替换）。
2. 首启引导：空清单时给三步路径。
3. 14 组旧 Playbook 返工到新标准，处理两处同源重复。

## 交付

| 角色 | 交付 |
|---|---|
| core-download | `internal/update/download.go`：按 `-<arch>.dmg` 匹配资产 → 下载 `.part` → rename → 用同一 release 的 `SHA256SUMS` 校验；不匹配删文件。`sis update --download/--dir/--arch`，与 `--fail-if-outdated` 互斥；12 个单测 |
| pb-refine | 14 组旧 playbook 返工：`data_fidelity` 214–295 字，写清格式名与丢失项；creators 的 Premiere→Kdenlive、Photoshop→GIMP 改为创作者视角，与 av / photography 的工程细节分开 |
| Lead | 首启三步引导（体检 → 挑清单 → 勾选安装），空清单时隐藏筛选栏；`docs/screenshots/web-onboarding.png` |

## 数据与验证

```
13 个包测试全绿；regression PASS=28 FAIL=0
toollist verify --all --strict   13 份 0 问题
toollist tokens                  252/252 通过
Playbook 47 组：最短 97 字（Magnet→Rectangle，该组确实没有可迁移数据，97 字已说清）
14 组返工后均为 214–295 字
```

## 一个真实的外部依赖（P2 未完成项）

`sis update --download` 实测**暂时拿不到 dmg**：GitHub 上 `v0.4.0` 是 2026-11-16 发的，而产出 dmg 与 `SHA256SUMS` 的 release job 是本轮才加进分支的。
所以"下载→校验→落到 ~/Downloads"这条链路只有**下一个用新工作流产出的 tag** 才能端到端验证。

这不影响代码正确性（12 个单测覆盖成功/摘要不匹配/缺资产/缺清单/缺条目/tag 大小写），但意味着：

- 发布前必须先用一个测试 tag（或 `workflow_dispatch`）跑一次，确认 release 里真的有 dmg + SHA256SUMS；
- 在那之前，"自动更新"对外只能说"能检查、能下载（待首个含 dmg 的版本）"，不能声称已可用。

## 遗留

- P2 剩余：真实下载端到端验证（依赖下一个 tag）、干净机器安装验收。
- 自动替换未做（设计上就是"指路 + 校验"，不擅自改用户应用）。
- P4 Windows 未开始；i18n 未抽取。

## 下一轮（Round 05）

1. 用 dry-run tag 验证 dmg + SHA256SUMS 产出（需要你确认是否允许推送测试 tag）。
2. 干净机器安装验收：下载 dmg → 按说明放行 → 体检 → 装一个 → 卸载。
3. 若 P2 收敛，进入 P4 Windows 分支。
