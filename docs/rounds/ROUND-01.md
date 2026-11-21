# Round 01 · P1 内容可信化（第一批）

> 日期：2026-11-21
> 分支：`feat/p1-content`
> 团队：Lead（集成/UX/文档）、core-validate（校验层）、content-curator（内容）、qa-redteam（对抗验收）

## 目标

把"内容"从**一堆手写 YAML** 变成**有校验、可门禁、能显示依据**的数据资产；同时把三条垂直（创作+设计 / 开发 / 学生新机）的内容铺开第一批。

## 交付

| 角色 | 交付 | 文件 |
|---|---|---|
| Core | 清单校验层：字段必填、license 枚举、`verified_at` 格式与未来日期、`sources` ≥1 且 http(s)、同名去重、freemium 付费墙说明、playbook 数据保真必填 | `internal/toollist/validate.go`、`validate_test.go` |
| Core | 新增可选字段 `maintenance` / `privacy`（枚举校验） | `internal/toollist/toollist.go` |
| Core | `sis toollist verify` 增加 `--strict`（CI 门禁）与 `--all`（全量） | `internal/cli/toollist.go`、`toollist_verify_test.go` |
| Content | 新增 3 份清单：students（14 条）、writing（12 条）、remote（15 条），共 41 条 / 12 组平替 | `internal/toollist/builtin/{students,writing,remote}.yaml` |
| UX | 发现页展示：免费版够用/受限、平替对照、维护状态、隐私、核验月份、待复核徽标 | `ui/shell.js`、`ui/components.css` |
| Process | 唯一路线图、决策台账、开发流程与团队编制 | `docs/ROADMAP.md`、`DECISIONS.md`、`DEVELOPMENT-PROCESS.md` |
| Process | 回归脚本加入**清单质量门**（`verify --all --strict`） | `scripts/regression.sh` |

## 验证证据

```
go build ./...                                  → OK
go vet ./...                                    → OK
go test -count=1 ./...                          → 全部 ok（12 个包）
sis toollist verify --all --strict               → 共校验 9 份清单；问题 0 个；exit 0
bash scripts/regression.sh                       → PASS=28 FAIL=0（原 27，+清单质量门）
API /api/toollists                               → 8 份 macOS 清单 / 127 条目 / 26 组平替 / 14 个 playbook / 0 项过期
```

内容侧抽查：41 个新 `brew` token 逐个查 `formulae.brew.sh`，未发现 deprecated/disabled；无 `paid` 条目；freemium 均带免费版说明。

## 界面

`docs/screenshots/web-discover.png` 已按新内容更新（8 份清单 + 依据徽标）。

## QA 验收（独立角色）与修复

QA 报告共 1 个 P1、5 个 P2、7 个 P3。本轮修完全部 P1 与 5 个 P2：

| 级别 | 问题 | 修复 |
|---|---|---|
| P1 | 质量门没接进 CI（`regression.sh` 无人调用） | `.github/workflows/ci.yml` 新增 `Toollist quality gate` 步骤；`TestAllBuiltinsIntegrity` 改为直接断言 `Validate`，删除重复规则 |
| P2 | freemium 在体检/分享页退化成「免费版」 | 抽出 `licenseChip()` 单一出口，发现/体检/分享/平替四处共用；未知时只说「免费版」，不下结论 |
| P2 | 校验漏 4 条同源规则（平替来源 / 平替 freemium / 空 playbook / 缺安装 id） | 补：平替来源、平替必须免费版够用、`playbook:` 空占位（按缩进判定）、macOS 必须 `brew` / Windows 必须 `winget` |
| P2 | 待复核边界受时区影响、坏日期反而不标、卡片计数与行内不一致 | `verifiedDays()` 按本地日历日计算，坏日期/空值一律判为待复核；目录卡片计数改为前端与徽标同源重算 |
| P2 | 超长不可断字符串横向溢出 395px | `.item` 改 `minmax(0,1fr)`，名称/说明/元信息加 `overflow-wrap: anywhere` |
| P2 | Syncthing 的 token 装成命令行版 | `brew: syncthing` → `syncthing-app` |
| P3 ×7 | 空清单无空态、导入不校验、空 license 空胶囊、`--all` 忽略位置参数、JSON 形状不一致、`--json` 不存在、报错暴露内部路径 | 未修，记入遗留 |

**新增规则的副作用**：一上线就抓出 17 条历史问题，全部是我自己的检测器误报（`playbook:` 后跟缩进子键是合法写法）。
已把判据改为"看下一行缩进"，并双向验证：正常内容 0 问题、真占位仍能被抓。

修复后复跑：`go build/vet`、`go test -race ./...` 全绿；`verify --all --strict` 0 问题；`regression.sh` PASS=28。

## 遗留（下一轮）

- 内容规模：P1 目标是 **12 份 / 250 项**，当前 **8 份 / 127 项**（已完成 51%）。
- 存量 5 份清单的条目**尚未补** `maintenance` / `privacy`（校验允许为空）。
- Playbook 覆盖 14 / 26 组平替，未达 80% 目标。
- i18n 词表未抽取（D-04：中文优先，但组件内仍写死中文）。
- QA 的 7 个 P3 未处理（空清单空态、导入不校验、`--all` 与位置参数互斥、JSON 顶层形状等）。
- 前端「待复核」边界只有 QA 的几何/日期实测，尚无自动化测试固定。

## 下一轮计划（Round 02）

1. 存量条目补齐 `maintenance` / `privacy`，然后把这两个字段改为**必填**并进质量门。
2. 再扩 4 份清单（摄影、音视频、效率工具、隐私进阶），补到 12 份 / ≥200 项。
3. 给剩余 12 组平替补 Playbook（数据保真 + 来源）。
4. 抽取 i18n 词表骨架（不翻译，只收口文案）。
