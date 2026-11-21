# Round 26 · 干净环境演练

> 日期：2026-11-21

## 做了什么

在 `git clone --local` 出来的全新副本里，按 `RELEASE-CHECKLIST` 从零跑：

| 阶段 | 结果 |
|---|---|
| `make verify` | 通过（build / vet / test -race / regression / verify / lint / docs） |
| `make simulate-release` | 通过（4 平台交叉编译、dmg、SHA256SUMS 格式、用户校验命令） |
| `./scripts/preflight-release.sh 0.5.0` | 7 项全过（含 brew 252 / winget 52 真实核验、dmg + plist + ad-hoc、站点与清单一致） |

这条链路回答的是"**新机器拿到仓库，照文档能不能走到发布前**"，而不是"我这台机器上碰巧能跑"。

## 顺手修的一个真问题

用 `git archive`（GitHub 源码包，不含 `.git`）导出后构建，`simulate-release.sh` 里的
`git rev-parse --short HEAD` 会直接报"不是 Git 仓库"并中断。

已改为 `git rev-parse ... 2>/dev/null || echo unknown`。
实测无 `.git` 的源码包现在可以完整构建并通过模拟（版本显示 `sis v0.5.0`，无 commit 信息）。

## 新增

- `scripts/rehearse-release.sh` + `make rehearse`：把上面三步串起来，自动建临时 clone、跑完删除；
- `RELEASE-CHECKLIST` 第 2 步加入这条演练。

## 验证

```
make rehearse VERSION_OVERRIDE=0.5.0
  ✓ 干净环境演练通过：新机器按文档可以完成构建与发布前置检查
```

## QA 第二十七轮

| 级别 | 问题 | 处理 |
|---|---|---|
| P1 | 「干净环境演练」只测已提交的 HEAD，却不自证；checklist 先改 VERSION 再 rehearse 时会遇到反向误导的错误 | 开头打印**演练对象 commit + 分支**；有未提交改动时警告"N 处改动不计入"；VERSION 与目标不一致时单独提示"先改并提交 VERSION" |
| P2 | preflight 的 dmg 检查只判存在，0 字节也报 ✓ | 增加大小下限 1 MB，低于即失败 |
| P3 | 版本格式到 preflight 才校验，白跑 1–2 分钟 | rehearse 开工前用同一正则校验 |
| P3 | 每轮 `make verify` 跑两遍 | preflight 支持 `SKIP_VERIFY=1`，rehearse 传入 |
| P3 | `git checkout -q HEAD` 是空操作，易被误读为"会复原工作区" | 删除 |
| P3 | 本机 `/tmp` 有演练残留 | 已清理本次手工产生的三个目录 |

## 仍未覆盖

- 真实 GitHub Actions 的 runner 环境（网络、缓存、macos-15-intel）；
- 代码签名 / 公证（已决定不做）；
- Windows 与 Linux 的运行时行为。
