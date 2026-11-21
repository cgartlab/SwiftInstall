# Round 19 · 发布说明与最后一屏

> 日期：2026-11-21

## 交付

`docs/RELEASE-NOTES-0.5.0.md`：推 tag 时直接贴进 GitHub Release 的正文。

| 段落 | 内容 |
|---|---|
| 这个版本有什么 | 12/252 + 1/52、47+8 组迁移指导、dmg + SHA256 + 更新检查/下载 + 首启引导、静态站与分享图 |
| 下载 | 双架构 dmg 文件名、`shasum -a 256 -c SHA256SUMS` |
| 安装 | 拖入应用程序 → 右键打开 → 命令行 `xattr` 放行 |
| **已知限制** | 未签名、不自动安装更新、Windows 只到清单可核验、迁移指导未实机走通、站点未部署、云端未开放 |
| 反馈 | 仓库与清单纠错的提法 |

## 两个保障

- `scripts/preflight-release.sh` 第 6 步：**发布说明不存在就阻塞**；
- `scripts/check-docs.sh`：说明文件必须提到当前版本号与 `SHA256SUMS`，防止"改了版本忘了改说明"。

## 为什么把限制写进发布说明

未签名、不自动替换、Windows 未实测——这些如果不写，用户会在第一次双击被拦、第一次发现更新要手动装、
第一次在 Windows 上发现没有 `.app` 时觉得被骗。写清楚反而建立了"这个工具不会夸大"的预期。

## QA 第二十一轮：两条"用户第一条信任动作会失败"

| 级别 | 问题 | 处理 |
|---|---|---|
| **P1** | `shasum -c SHA256SUMS` 必报错——`SHA256SUMS` 覆盖四个平台二进制 + 2 个 dmg，用户只下 dmg，`shasum` 会对 4 个缺失文件 exit 1 | 文档与 dmg 内说明统一改为 `shasum -a 256 -c --ignore-missing SHA256SUMS`；本地 preflight 只对本版本 dmg 重算 |
| **P1** | 已知限制漏了最要紧的一条：**macOS 安装/卸载从未在真机执行**，读者会以为只有 Windows 未测 | 补三条：macOS 安装未真机、`update --download` 与 dmg 流水线未对真实 release 验证、英文界面未校对 |
| P2 | macOS 15+ 已移除"右键 → 打开"绕过入口 | 安装步骤按系统版本分写；`如何打开.txt` 同步 |
| P2 | `check-docs` 对发布说明数字无约束 | 复用同一套 YAML 统计，校验正文的 macOS/Windows 条目数；反例实测 999 → exit 1 |
| P3 | 发布说明不会自动进 Release（`generate_release_notes: true`） | `release.yml` 增加 `Prepare release body`，用 `body_path` 引用整理好的说明 |
| P3 | 措辞：`.lrcat` 候选、`.psd` 图层平台混写 | 改为 `.lrcat 目录数据库`，并按平台分开举例 |

## 验证

```
./scripts/preflight-release.sh 0.5.0   7 项（第 6 步含发布说明）
bash scripts/check-docs.sh             docs: OK
make verify                            全绿
```
