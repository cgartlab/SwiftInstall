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

## 验证

```
./scripts/preflight-release.sh 0.5.0   7 项（第 6 步含发布说明）
bash scripts/check-docs.sh             docs: OK
make verify                            全绿
```
