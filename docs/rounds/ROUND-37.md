# Round 37 · 发布就绪汇总

> 日期：2026-11-21

## 这一轮不写功能

把 Round 26–36 的改动（官网可信、分享物料、窄屏、键盘、暗色、并发修复、下载失败路径）
收进 `STATUS.md` 与 `ROADMAP.md`，再跑一遍全量验证，回答一个问题：**现在能不能发。**

## 验证结果（全部在本机实跑）

| 检查 | 结果 |
|---|---|
| `make rehearse 0.5.0` | ✅ 新 clone 三步全过：verify → simulate-release → preflight 七项 |
| `make verify` | ✅ build / vet / test -race / regression 28/0 / verify --all --strict 13 份 0 问题 / lint 0/0 / docs OK / i18n 279/279 |
| `make links` | ✅ 死链 0 · 可疑 0 · 可达 182 · 封爬虫 3 · 未核实 16（网络超时，退出码 2） |
| `docs-stats.py` | ✅ `12 1 47 8 47 8 279 279 32 14 17` 与 STATUS 一致 |
| QA 独立复核 | Round 34/35/36 连续三轮无 P0/P1（QA 各自独立跑 GUI、CDP 真键盘、模拟系统主题） |

## 结论：0.5.0 可发布

**代码与产物层面没有阻塞项。** 发布只差一条需要你授权的动作：

```
git tag -a v0.5.0 -m "SwiftInstall 0.5.0"
git push origin feat/p1-content --tags
```

推 tag 会触发 `release.yml`（四平台构建 + 产物验收 + Release）。

## 发布后仍未验证的（已在 STATUS §2 列明）

1. macOS 真实安装/卸载（从未在真机跑过 `brew install`）；
2. 真实 Release 的 dmg 下载 → 校验 → 落盘（现在只有假 release）；
3. `release.yml` 的 dmg 任务未在 GitHub 真跑过；
4. Windows 一切运行时行为；
5. 47 + 8 组 Playbook 未在真机逐步走过；
6. `docs/catalog` 未部署；
7. 英文界面无母语者校对。

## 为什么现在停手

继续做下去只剩两类事：**需要你的授权**（推 tag）或**需要硬件/外部条件**（Windows 机器、部署目标）。
在没有这些条件时继续加功能，只会增加未验证面。
