# 发布清单（未签名开源版）

> 目标：把"本地能验证的"和"必须人工确认的"分开，避免发布时才发现缺口。
> 配套脚本：`scripts/preflight-release.sh <version>`、`scripts/verify-release.sh <tag> --download`

## 0. 前置

- [ ] 用户明确授权推送 tag（本仓库约定：远程写操作必须逐次授权）。
- [ ] 工作区干净：`git status --short` 为空。
- [ ] 在 `main` 的最新提交上操作（不要从功能分支直接发布）。

## 1. 定版本号

- [ ] 选定版本（预发布用 `0.5.0-rc1` 这类带 `-` 的形式，GitHub 会标 pre-release）。
- [ ] 改 `VERSION` 文件；`go run ./cmd/sis version` 应显示新版本。
- [ ] `CHANGELOG.md` 顶部把 `[Unreleased]` 改成对应版本 + 日期。
- [ ] `docs/STATUS.md` 的"最后核对"日期与版本同步。

## 2. 本地前置检查（自动）

先跑一次干净环境演练（新建 clone → verify → simulate-release → preflight）。
**注意：演练对象是已提交的 HEAD**——改完 `VERSION` 要先 commit 再演练，否则 clone 里还是旧版本：

```bash
make rehearse VERSION_OVERRIDE=0.5.0
```

再单独跑发布流水线模拟（交叉编译 + 校验和格式 + 用户校验命令）：

```bash
make simulate-release VERSION_OVERRIDE=0.5.0
```

```bash
./scripts/preflight-release.sh 0.5.0
```

它会依次验证 7 项，任何一项失败即退出非 0：

1. 目标版本与仓库 `VERSION` 一致（不一致直接失败，不只提示）；
2. `make verify`（build / vet / test -race / regression / verify / lint / docs）；
3. `toollist tokens`：brew + winget 标识真实存在。**网络失败（exit 2）算"核验未完成"，不算内容问题**；
   脚本会优先用 `GITHUB_TOKEN` 或 `gh auth token`，避免匿名额度（60 次/小时）导致误报；
4. `make dmg` 产物 + `Info.plist` 版本与目标一致 + ad-hoc 签名（用字符串匹配，不受 SIGPIPE 影响）；
5. `docs/catalog` 齐全，且**与当前清单重新生成的结果一致**（清单改了没重生成会提示过期）；
6. `STATUS.md` 未验证清单的人工复核；
7. 结论与后续命令。

## 3. 人工确认（脚本替不了）

- [ ] **首启体验**：在干净机器/新用户下打开 dmg，按「如何打开.txt」放行，能进主界面。
- [ ] **退出码语义**：故意用错误参数跑一次 `sis toollist lint`，确认 exit 1。
- [ ] **未验证项**：读一遍 `STATUS.md` §2，确认没有把未验证项写成已完成。

## 4. 推送与发布

```bash
git tag v0.5.0
git push origin v0.5.0
```

workflow 会做：

- 4 平台二进制构建 + 版本号校验；
- macOS `.app`（双架构）+ dmg + `SHA256SUMS`；
- `verify` job：检查两份 dmg 与校验和，**产物不合格直接红掉**。

## 5. 发布后验证（必须做）

具体排查与回退见 [`RUNBOOK.md`](RUNBOOK.md)。

```bash
./scripts/verify-release.sh v0.5.0 --download
go run ./cmd/sis update --format json
```

- [ ] `verify-release` 打印"两个架构的 dmg 均已下载并校验"。
- [ ] **下载 dmg 实机打开一次**：过 Gatekeeper、进主界面、看到首启三步。只有校验和不算端到端。
- [ ] `sis update` 显示 `has_update=false`（刚发布）或正确识别。
- [ ] 在浏览器里打开下载页，确认 dmg 与 `SHA256SUMS` 可下载。

## 6. 回退

产物有问题时：

1. **不要**直接删 tag 重推（会破坏已下载用户的校验和记录）；
2. 在 GitHub 上把该 release 标为 pre-release 或删除 release（保留 tag）；
3. 修好后发更高版本（`0.5.1`）；
4. 若只是元数据错误（如 CHANGELOG 笔误），直接改 release 说明，不重新构建。

## 7. 发布后

- [ ] `docs/STATUS.md`：P2 从"端到端未验证"改为"已验证"，附 `verify-release` 输出与实机结果。
- [ ] `docs/rounds/` 记录当轮发布动作与验证结果。
- [ ] `ROADMAP.md` P2 标记完成。
