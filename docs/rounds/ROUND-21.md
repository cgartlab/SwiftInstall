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

## 本地覆盖不到的部分（写在输出里，不装作全跑过）

- 另一个架构的 .app 与 dmg 必须在 macOS runner 上构建
- Windows/Linux 二进制只验证能编译，没有运行
- 真实 GitHub Release 的资产命名与 API 行为
