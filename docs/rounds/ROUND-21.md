# Round 21 · 本地模拟发布流水线

> 日期：2026-11-21

## 为什么做

`release.yml` 里有两件事只有推 tag 才会真正执行：`sha256sum * > SHA256SUMS` 的格式，
以及用户照抄的 `shasum -a 256 -c --ignore-missing SHA256SUMS`。QA 已经证明过：
**只要格式错一点，第一个信任动作就会失败**。等到推 tag 再发现，代价是一次坏发布。

## `scripts/simulate-release.sh`

| 步骤 | 检查 |
|---|---|
| 1 | 交叉编译 darwin/arm64、darwin/amd64、windows/amd64、linux/amd64，ldflags 注入版本 |
| 2 | `make dmg` 产出 .app + dmg，`Info.plist` 版本必须等于目标 |
| 3 | 按 `release.yml` 同款命令生成 `SHA256SUMS`（`sha256sum *`，没有则 `shasum -a 256 *`） |
| 4 | 每条 dmg 记录必须匹配 `^[0-9a-f]{64}  <asset>$`——这正是 `verify-release.sh` 的解析规则 |
| 5 | 在"只下载 dmg + SHA256SUMS"的临时目录里跑用户命令，必须通过 |

## 实测结果

```
✓ sis-darwin-arm64 / sis-darwin-amd64 / sis-windows-amd64.exe / sis-linux-amd64
✓ SwiftInstall-0.5.0-arm64.dmg
✓ 5 行 SHA256SUMS
✓ 记录格式与 verify-release 一致
✓ shasum -a 256 -c --ignore-missing SHA256SUMS 通过（只下 dmg 的场景）
```

## QA 第二十三轮：模拟本身也能假绿

| 级别 | 问题 | 处理 |
|---|---|---|
| **P1** | 脚本不校验 dmg 架构名：`ARCH=x86_64` 时产出 `x86_64.dmg` 仍全过，而 `verify-release` 会判 arm64/amd64 都缺 | 按 `dist/SwiftInstall-<ver>-<goarch>.dmg` 显式取产物，断言名字匹配 `-(arm64|amd64)\.dmg`；构建前清掉同版本旧 dmg |
| P2 | 二进制版本门没模拟 | ldflags 改用**带 v 的 tag**（与 CI 一致），并原生运行 darwin 产物断言输出含 `v0.5.0` |
| P2 | 只覆盖 1/2 架构却像全覆盖 | 明确打印"本地架构覆盖：arm64（1/2）"，结尾写"本脚本通过 ≠ verify-release 会通过" |
| P3 | 没有 dmg 时报错难看 | 加 `ls *.dmg` 分支，给出可读失败 |
| P3 | 日志写到固定 `/tmp` 路径 | 改到 mktemp 目录，自动清理 |
| — | CI 里 `go version -m \| grep -ldflags` 永远不命中（buildinfo 不记 `-ldflags`） | 从 `release.yml` 删除这半条死检查；版本门只保留原生执行 |

## 本地覆盖不到的部分（写在输出里，不装作全跑过）

- 另一个架构的 .app 与 dmg 必须在 macOS runner 上构建
- Windows/Linux 二进制只验证能编译，没有运行
- 真实 GitHub Release 的资产命名与 API 行为
