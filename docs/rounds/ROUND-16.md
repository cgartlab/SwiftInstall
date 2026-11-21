# Round 16 · 收口到 0.5.0（只差一条 tag）

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 做了什么

| 项 | 变化 |
|---|---|
| `VERSION` | 0.4.0 → **0.5.0** |
| `cmd/sis/main.go` 默认版本 | 0.4.0 → **0.5.0**（本地 `sis version` 不再与发布版本脱节） |
| `CHANGELOG.md` | `[Unreleased]` 下新增 `[0.5.0] - 2026-11-21`，并补三段摘要 |
| `docs/STATUS.md` | 标注当前版本 0.5.0 与"只差推 tag" |
| 产物 | `make dmg VERSION=0.5.0` → `SwiftInstall-0.5.0-arm64.dmg`（5.8 MB）；`Info.plist` 0.5.0 |

## 版本号为什么要改 main.go

项目用 ldflags 注入版本，但 `main.go` 里还有一个硬编码默认值。
只改 `VERSION` 文件时，`go run ./cmd/sis version` 仍打印 0.4.0——本地调试、文档示例都会对不上。
已同步，`sis version` 现在输出 `sis 0.5.0`。

## 发布前状态

```
./scripts/preflight-release.sh 0.5.0
  1/7 版本一致性        ✓
  2/7 make verify       ✓
  3/7 内容核验（brew + winget）
  4/7 dmg + plist + ad-hoc 签名 ✓
  5/7 站点产物与清单一致 ✓
  6/7 未验证项复核      （人工）
  7/7 结论              ✓
```

**只差 `git tag v0.5.0 && git push origin v0.5.0`**——远程写操作，等你逐次授权。

## 仍写在 STATUS 里的未验证项

真实安装/卸载、dmg 端到端、Windows 运行时、迁移指导可执行性、部署、英文校对。
这些不会因为版本号变了就变成已验证。

## QA 第十六轮：又一个"假绿"

QA 指出 `check-docs.sh` 的条目数校验是死代码：

- `toollist list --format json` 返回的是**裸数组**，脚本却按 `{"toollists": [...]}` 解析；
- python 抛错被 `2>/dev/null || true` 吞掉，`sums` 为空 → 走跳过分支；
- 再加上 `toollist list` 按平台过滤（macOS 机器上 Windows 计数为 0），即使解析对也会要求写"0 条"。

于是这个门禁从没真正比较过 252/52，却一直打印"条目数一致"。

已改为**直接读 YAML**（不依赖 CLI 的平台过滤），并加反例验证：把 STATUS 的 252 改成 999 → `exit 1` 并点名
`✗ STATUS.md 未写 252 条（macOS 实际 252）`。

## 下一步

授权后：推 tag → 看 workflow 的 4 平台二进制与双架构 dmg → 跑 `verify-release.sh v0.5.0 --download`
→ `sis update` → 把 P2 在 STATUS 里改成"已验证"。
