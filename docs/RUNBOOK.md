# 发布 Runbook（推 tag 之后照这个做）

> 前置见 `RELEASE-CHECKLIST.md`。本文只管"推完 tag 发生什么、红了我怎么办"。
> 配套脚本：`scripts/post-release-check.sh v0.5.0`

## 1. 推 tag

```bash
git tag v0.5.0 && git push origin v0.5.0
```

**只推一次**。如果 push 失败但 tag 已建，先用 `git ls-remote --tags origin v0.5.0`
确认远端没有这个 tag，再 `git tag -d v0.5.0` 重来；不要用 `--force` 推 tag。
push 超时但实际成功时，远端已有 tag，重建同名 tag 会与已发布产物脱节。

## 2. 看流水线

打开 `Actions → Release`，会依次跑：

| Job | 做什么 | 正常耗时 |
|---|---|---|
| `Build <os>/<arch>` ×4 | 交叉编译四个平台二进制，校验版本号 | 2–4 分钟 |
| `macOS app + dmg (arm64/amd64)` ×2 | 构建 `.app`、打 dmg、校验 plist 版本 | 3–6 分钟 |
| `Create GitHub Release` | 汇总产物、生成 `SHA256SUMS`、贴发布说明 | <1 分钟 |
| `Verify release assets` | 下载两份 dmg 并核对 SHA256 | 1–3 分钟 |

**区分两种红**：

- `Create GitHub Release` **之前**的 job 红 → Release 不完整（缺二进制或缺 dmg），**不要发布**；
- `Verify release assets` 红 → Release 已经发布、资产可下载，但**校验不过**：按 §5 回退，
  不要以为"重跑一次就好"。

## 3. 发布后验证

```bash
./scripts/post-release-check.sh v0.5.0
```

它会跑 `verify-release.sh --download`（真下载 + 真校验）和 `sis update`，最后打印人工清单。

## 4. 排查表

| 症状 | 多半原因 | 处理 |
|---|---|---|
| `Verify release assets` 报"缺少 arm64/amd64 的 dmg" | `macos-app` job 失败或没跑 | 看该 job 日志；常见是 `make dmg` 里 `hdiutil` 失败或 Xcode 缺 cgo |
| `Verify release assets` 报"SHA256SUMS 缺少…记录" | release 里 `SHA256SUMS` 是旧逻辑生成的 | 确认 `release.yml` 是最新的（`Generate SHA256SUMS` 在 `dist` 下执行） |
| `Info.plist 版本 x ≠ 目标 y` | `make app` 用了 `VERSION` 文件而不是 tag | 检查 `macos-app` job 是否传了 `VERSION="${GITHUB_REF_NAME#v}"` |
| `codesign` 报错 | runner 上 ad-hoc 签名被限制 | 看日志里的 `codesign` 行；ad-hoc 不需要证书，通常是参数问题 |
| Release 正文后面跟着英文 "What's Changed" | `release.yml` 里还有 `generate_release_notes: true`——它会把自动生成的列表**追加**在 `body_path` 之后 | 去掉该行重新发布；已发布的在网页上手动删掉英文段，不用重跑 |
| `verify-release` 下载 404 | 资产名与匹配规则不符 | 看脚本打印的"可用资产"列表，对照 `SwiftInstall-<ver>-<arch>.dmg` |
| 下载慢/超时 | 用户侧网络 | 重试；CI 侧失败再查 |

## 5. 回退

**原则：不删 tag，不重推。**

1. 产物坏了 → 在 GitHub 上把该 release 标为 **pre-release**（或删除 release，保留 tag），
   发一个 `0.5.1` 修好再发。
2. 只是说明文字错了 → 直接编辑 Release 说明，不重新构建。
3. 已经有人下载了坏包 → 在 Release 说明顶部写清"此版本请勿使用，见 0.5.1"，
   并在仓库 README 顶部加同样提示。

**不要**为了"重新跑一次"而删 tag 重推：已下载用户的 `SHA256SUMS` 会永久对不上。

## 6. 收尾

- [ ] Release 正文是中文整理稿，没有英文 "What's Changed" 追加
- [ ] **下载 dmg，按说明放行（macOS 15+ 走系统设置），能进主界面**——这是 P2 标"已验证"的唯一有效证据，
      只有校验和不算端到端
- [ ] 首启引导三步可见（体检 → 挑清单 → 勾选安装）
- [ ] `docs/STATUS.md`：P2 改为"已验证"，附 `post-release-check` 输出**与实机结果**
- [ ] `docs/ROADMAP.md`：P2 标记完成
- [ ] `docs/rounds/`：记录本次发布与验证结果
- [ ] `CHANGELOG.md`：确认 `[Unreleased]` 为空、版本段正确
