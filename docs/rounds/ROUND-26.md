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

## 仍未覆盖

- 真实 GitHub Actions 的 runner 环境（网络、缓存、macos-15-intel）；
- 代码签名 / 公证（已决定不做）；
- Windows 与 Linux 的运行时行为。
