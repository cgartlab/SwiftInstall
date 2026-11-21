# Round 06 · i18n 收尾 + 发布产物验收脚本

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 一、i18n 收尾

`i18n-2` 把剩余界面文案抽完：

| 指标 | 结果 |
|---|---|
| 词表 | zh-CN / en 各 **270 键**，键集完全一致（diff 0） |
| 抽取 | **102 处**硬编码中文界面串；`shell.js` 非注释中文 0 行 |
| 覆盖 | 发现/体检/决策/自检/分享、命令面板、设置·更新·计划抽屉、toast、详情列、执行进度、卸载确认、许可与安装方式徽标 |
| 英文泄漏 | 5 个视图 `?lang=en` 残留界面中文 **0**；rail `aria-label` 补 `data-i18n-title="nav.rail"` |
| 安全 | 带变量进 `innerHTML` 一律 `esc(t(...))` |

**仍为中文的**：清单标题/audience、条目 why、分类名、role、playbook 文案、后端 source 文案——这些是内容（YAML/Go），不属于界面词表。

**顺带改掉的文案问题**：体检报告按钮「逐条决定要不要换」与决策页统一为「逐条决策平替」；决策页保存与 `saveAsPreset` 合并为「已设为安装清单（N 个）」；预设名/分类随语言生成。

## 二、发布产物验收（P2 缺的那块）

新增 `scripts/verify-release.sh <tag> [--download] [--arch]`：

1. 拉 release，列出资产；
2. 要求 **两个架构的 dmg** + `SHA256SUMS` 同时存在，缺一个就失败并说明原因；
3. 校验 `SHA256SUMS` 里有该 dmg 的记录；
4. `--download` 时真的下载并核对 SHA256。

两条路径都实测过：

```
# 负路径（现状）：v0.4.0 没有 dmg
$ ./scripts/verify-release.sh v0.4.0
✗ 缺少 arm64 的 dmg（期望 SwiftInstall-*-arm64.dmg）
✗ 缺少 amd64 的 dmg …
✗ 缺少 SHA256SUMS
exit=1

# 正路径：本地假 release（HTTP 服务，资产齐全）
$ SIS_REPO=o/r SIS_GITHUB_API=http://127.0.0.1:8945 ./scripts/verify-release.sh v9.9.9 --download
✓ 产物齐全：两个架构 dmg + SHA256SUMS
✓ SHA256SUMS 含有 SwiftInstall-9.9.9-arm64.dmg 的记录
✓ 校验通过：SwiftInstall-9.9.9-arm64.dmg（4.0K）
✓ 校验通过：SwiftInstall-9.9.9-amd64.dmg（4.0K）
exit=0

# 负路径（缺 amd64 校验记录）
✗ SHA256SUMS 缺少 SwiftInstall-9.9.9-amd64.dmg 的记录，或格式不是 <64位hex>  <文件名>
exit=1
```

**QA 第六轮修掉的两个问题（这条脚本自身的漏洞）：**

- **P1**：脚本只为所选架构核对 SHA256，CI 又固定 `--arch arm64`，于是 **Intel 的 dmg 坏了也绿灯**。
  已改：`SHA256SUMS` 必须同时含两个架构的记录且格式为 `<64位hex>  <文件名>`；
  `--download` 现在下载并校验**两个架构**，不再挑一个。
- **P2**：不带 `--download` 时即使校验和全错也打印"可用于自动更新链路"。
  已改：check-only 的结论限定为"产物齐全（未下载文件）"，避免被误当发布验收通过。

接入：

- `release.yml` 新增 `verify` job（`needs: release`）：每次发布后自动跑一遍，坏产物会让流水线红掉；
- `make verify-release TAG=v0.4.1`。

## 三、验证

```
node --check i18n.js / shell.js      OK
键集比对                              zh 270 / en 270 / diff 0
go test ./...                        13 包全绿
regression                           PASS=28 FAIL=0
5 视图 ?lang=en 残留界面中文          0
release verify 负路径/正路径          1 / 0，符合预期
截图                                 web-library.png、web-decide-en.png
```

## 四、QA 完整报告后的追加修复

- **P2**：`setLang()` 声称"已修"但监听器调用的是无参 `render()`，一个分支都不进——改成 `go(S.view)`，标题/正文/空态都会重渲染。
- **P2**：英文"平替"三套译法（swaps / replacements / alternatives）与 `decide.presetName` 的 "Swapped replacements"（语义相反且**会写进用户的 preset 文件**）→ 统一为 replacement(s)，预设名改为 "Chosen replacements"。
- **P3**：资产解析只取 `assets[].name`（不再把 release 标题当资产）；同一架构有多个 dmg 时报错而非静默取第一个；下载 404 给可读信息；`plan.sub` 不再写死 "your Mac"；`decide.doneTitle` 改为自然英文；键数口径改为 270。

## 四、遗留

- **P2 端到端仍未完成**：需要一次用新 workflow 产出的 release（含 dmg + SHA256SUMS）。脚本已就绪，`verify` job 会在下次发布时自动执行。
- 内容层本地化（YAML 标题/why）未做，属独立方案。
- 语言选择进设置项未做。
