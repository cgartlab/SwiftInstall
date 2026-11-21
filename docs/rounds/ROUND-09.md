# Round 09 · 迁移指导的质量闸门 + Windows 侧补齐

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 一、新增 `sis toollist lint`：管内容，不管结构

`verify` 只能证明"字段都在、格式合法"。它证明不了"这段迁移指导是不是等于没说"。
Windows 侧就有 3 组 `data_fidelity` 只有 33–55 字：结构全对，用户看完还是不知道会丢什么。

`lint` 检查两件事：

| 检查 | 规则 |
|---|---|
| 长度 | < 90 字为 **error**（不可能说清格式与丢失项），< 120 字为 warn |
| 空话 | 出现「基本兼容 / 可能不完全 / 需核对 / 视情况 / 大致可用 / 差不多」为 **error** |

退出码 1 表示有不合格项，可接 CI。已补单测（过短 / 空话 / 达标三种）。

## 二、Windows 迁移指导补齐

**升级 3 组**（`data_fidelity` 286 / 297 / 294 字）：

- WinRAR → 7-Zip：`.rar`/`.r00` 能解、**不能造 RAR**、`.rev` 恢复卷无效
- Photoshop → GIMP：3.2 能开 `.psd`/`.psb`，智能对象 / 调整图层 / 图层样式会丢
- 1Password / LastPass → KeePassXC：1PUX/CSV 可导，附件、共享库、自动填充、通行密钥会丢

**新增 5 组**（各 4 步）：

| 平替 | 关键损失 |
|---|---|
| Beyond Compare → WinMerge | `.bcss`/`.bcpkg` 无导入入口；FTP/SFTP 与注册表对比无等价物 |
| Acrobat → SumatraPDF | 正文编辑、表单设计、OCR、签名全无；填表仅 3.7 预发布支持 |
| Evernote → Joplin | ENEX 可导，堆栈结构与 OCR 文本丢失 |
| EndNote → JabRef | `.enl` 不可读，须导 RIS/XML/`.nbib`；Word 里已插入的引文要重插 |
| Office → LibreOffice | VBA 不能原样跑、SmartArt 拆成形状；365 协作与 Publisher/Access 无对等物 |

Windows 清单现在 **8 组平替全部带 playbook**，`data_fidelity` 均 ≥ 150 字。

## 三、验证

```
sis toollist lint --all        错误 0 / 警告 0
sis toollist verify --strict   13 份 0 问题
go test ./...                  13 包全绿
regression                     PASS=28 FAIL=0
tokens --platform windows      52 / 52
```

顺带把 macOS 侧唯一一条 97 字的 Magnet 说明补到 120 字以上，闸门不再长期黄灯。

## 四、QA 第九轮追加修复

**P1（最重要）：整块删掉 `playbook:`，verify 与 lint 会双双变绿。**
因为两者都以 `Playbook != nil` 为前提，删掉就没有对象可查。已加测试闸门：

- `TestBuiltinPlaybookCoverage`：所有内置清单的每一组平替都必须有 playbook（删掉一块 → 54/55 → 失败，已实测）；
- `TestWindowsPlaybookGroups`：Windows 侧固定 8 组，防止"删到只剩几组"也算通过。

**P2**：空话检查从只查 `data_fidelity` 扩展到 `summary` 与每一步 `detail`；匹配前去掉空白与零宽字符。

**内容修正**：
- GIMP 3.2 起已能按渲染结果导入投影 / 内阴影 / 外发光三类图层样式（仍不可编辑），原文写成"全丢"是滞后；
- Carlito 是度量兼容字体，行距通常不变，改为"字形有细微差异"；
- Evernote / EndNote 的第一步来源从营销首页换到 Joplin 导入文档与 Clarivate 支持站。

**被否决的一条建议**：给"步骤来源指向站点根目录"加警告——实测 82 条命中，而官方首页本就是本项目接受的来源标准，报警只会淹没有效信息。已撤掉并在代码里注明原因。

## 五、未验证

- 这些迁移步骤**没有在真实 Windows 上执行过**（无机器）：`winget install`、`.enl` 导出、VBA 兼容性都只是按官方文档写的。
- SumatraPDF 的表单填写能力要 3.7 预发布版才有，文中已注明；稳定版 3.6.1 只能看表单。
- JabRef 官方 Import 文档页仍是占位页，过滤器名字（RIS / EndNote XML / MEDLINE）来自源码，不是文档。
