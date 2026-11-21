# Round 02 · P1 内容可信化（第二批：规模 + 必填门）

> 日期：2026-11-21
> 分支：`feat/p1-content`
> 团队：Lead（前端/集成/文档）、content-backfill（存量标注）、content-new（新增清单）、core-fixes（CLI/API）、qa-round2（对抗验收）

## 目标

1. 清单规模到 **12 份 / ≥200 项**（P1 目标是 12 份 / 250 项）。
2. 把 `maintenance` / `privacy` 从"可选"升级为**必填**，并补齐存量。
3. 修掉 Round 01 QA 的 P3（CLI/接口/前端空态）。

## 交付

| 角色 | 交付 |
|---|---|
| content-new | 新增 4 份清单：`photography`(20)、`av`(20)、`productivity`(20)、`privacy-pro`(20)，共 80 条 / 22 组平替 |
| content-backfill | 存量 9 份清单 146 条全部补齐 `maintenance` + `privacy`；纠正 8 处隐私标注（Jitsi/Element/Mattermost/Zulip/RustDesk/Nextcloud → `self-hostable`；MeetingBar/ONLYOFFICE → `local-only`） |
| Lead | `privacy` 新增枚举 `self-hostable`；两个字段改为**必填**；发现页加载/空/出错三态、空清单状态、导入失败回显校验问题 |
| core-fixes | `--all` 与位置参数互斥；`verify --format json` 统一为 `{"catalogs":[...]}`；未知 id 报错不再暴露内部路径；`POST /api/toollist/import` 跑校验并返回 400 + `problems` |
| Lead | 删除测试里硬编码的 category 白名单（与 `Validate` 重复维护，且挡住新分类）；导入夹具补必填字段 |

## 数据现状

```
12 份 macOS 清单 / 202 条 / 47 组平替 / 14 个 Playbook
maintenance：active 137 / slow 7 / dormant 2（mkcert、Kap）
privacy：local-only 106 / telemetry-opt-in 22 / self-hostable 9 / cloud-required 9
```

## 验证证据

```
go build ./... / go vet ./...           → OK
go test -count=1 ./...                  → 全部 ok（含新增导入校验与 CLI 形状测试）
sis toollist verify --all --strict       → 13 份（含 Windows）0 问题；exit 0
bash scripts/regression.sh               → PASS=28 FAIL=0
API /api/toollists                       → 12 份 / 202 项 / 47 平替 / 14 指导
```

## 内容纠错（QA 线索 + 独立核实）

content-new 在核 token 时发现老清单有**装不上的条目**，已核实并修复：

| 问题 | 核实 | 修复 |
|---|---|---|
| `davinci-resolve` token 已不存在（cask/formula 均 404） | `formulae.brew.sh` 双查 404 | creators 条目改为 `kdenlive`；Premiere 平替与 Playbook 同步改写（并诚实说明 XML 只支持一部分） |
| `obs-studio` token 错误 | 正确 token 是 `obs`（200） | creators 条目 brew 改为 `obs` |
| `darktable` cask 被 Homebrew 禁用（`fails_gatekeeper_check`） | 200 但 `disabled` | 从 photography 移除；Lightroom 平替改指 `rawtherapee` |

**教训**：校验层只能保证字段合规，无法发现"token 真实但装不了/装错东西"。

已补齐能力：新增 `sis toollist tokens`——并发查询 Homebrew 官方 API，报告 `missing / disabled / deprecated`；
配 `.github/workflows/tokens.yml` 每周一 + 手动触发（需联网，故不进 PR 门禁）。
一上线就抓出最后一处 `creators` 里的 darktable（我此前只清了摄影清单），修复后 **202 个 token 全绿**。

## 遗留

- **Playbook 覆盖 14 / 47（30%）**，P1 目标 80% → Round 03 主要工作。
- 条目 202 / 250（83%）→ 再补 ~45 条。
- i18n 词表未抽取。
- Round 01 遗留的部分 P3 未处理（`--json` 简写、空 license 空胶囊已随 `licenseChip` 修掉）。

## 下一轮（Round 03）

1. 补齐剩余 33 组平替的 Playbook（数据保真 + 来源 + 步骤）。
2. 补 ~45 条到 250 项（优先补 privacy-pro / essentials 的缺项）。
3. 处理剩余 P3（导入空态、错误文案细节）。
4. 开始 P2 分发闭环的技术准备：自动更新检查（GitHub releases/latest + SHA256）。
