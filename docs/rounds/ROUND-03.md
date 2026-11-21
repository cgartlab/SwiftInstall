# Round 03 · P1 收口 + P2 起步

> 日期：2026-11-21
> 分支：`feat/p1-content`
> 团队：Lead（集成/前端/文档）、pb-a / pb-b（迁移指导）、content-items（补充条目）、core-update（更新检查）、qa-round3（审计）

## 目标

1. 把 Playbook 覆盖从 14/47 提到 80% 以上。
2. 条目补到 250。
3. 修第二轮 QA 的 2 个 P2 与廉价 P3。
4. 开 P2：`sis update` / `/api/update`。

## 交付

| 角色 | 交付 |
|---|---|
| pb-a | av / photography / privacy-pro 共 15 组 Playbook |
| pb-b | productivity / remote / students / writing 共 18 组 Playbook |
| content-items | 5 份清单各 +10，共 +50 条（creators 25 / developers 27 / essentials 23 / mac-designers 34 / privacy 23） |
| core-update | `internal/update`（semver + GitHub releases/latest）、`sis update`、`GET /api/update`、18 个测试 |
| Lead | 前端「检查应用更新」抽屉与命令面板入口；QA P2/P3 修复；文档 |

## 数据现状（P1 目标达成）

```
12 份 macOS 清单 / 252 条 / 47 组平替 / 47 个 Playbook（100% 覆盖）
token 校验：252 / 252 通过（无 missing / disabled / deprecated）
字段校验：13 份清单（含 Windows）0 问题
```

P1 三项门槛全部达标：**12/12 份、252/250 项、Playbook 100% ≥ 80%**。

## Playbook 的诚实性（本轮重点）

**47 组全部有 playbook**；其中**本轮新增的 33 组**都写明"什么能过去、什么过不去"；
**旧 14 组（creators 3 / developers 2 / mac-designers 7 / privacy 2）仍偏笼统**（"基本兼容/需核对"，最短 26 字），
已列入 Round 04 返工——覆盖率不等于质量。

新增 33 组的写法示例：
- **Lightroom → RawTherapee**：`.lrcat` 打不开，显影参数/收藏集/历史全废，只能保留原片 + 导出 TIFF 作参照。
- **Parallels → UTM**：`.pvm`/`.vmwarevm` 不能整包打开，需 qemu-img 转 qcow2，Windows 客户机常因驱动蓝屏。
- **云盘 → Syncthing**：云占位符是 0 字节指针，直接同步会**静默丢文件**，必须先全部下载到本地。
- **Slack → Mattermost**：免费版导不出私信与私有频道，需 Business+。

## 修复（第二轮 QA 的 P2/P3）

| 问题 | 修复 |
|---|---|
| VLC 标 `telemetry-opt-in` | 官方明确"不收集任何遥测" → `local-only` |
| yt-dlp 标 `cloud-required` | 纯本地 CLI → `local-only` |
| 12 组平替缺 `free_tier_enough` | 全部补 `true`，并把该字段升级为**所有平替必填**（含 oss/free） |
| Raycast 跨清单 license 不一致 | 统一 `freemium` |
| Itsycal 跨清单 license 不一致 | 统一 `oss` |
| Ice 源站已挂起 | 改用 GitHub 仓库 |
| XnViewMP 未说明商用授权 | 补 `version_note`（个人/教育免费，商用需购买） |
| 未知清单 id 在 `audit` 与 API 仍暴露 `builtin/x.yaml` | 统一走 `toollist.FriendlyLookupError` |
| `essentials` 的 `equivalences` 输出 `null` | `parse()` 归一化空切片为 `[]` |

## 更新检查（P2 第一块）

- `sis update` 打印当前/最新/是否有更新/下载页；`--format json`、`--fail-if-outdated`。
- `GET /api/update` 返回 `{current, latest, has_update, url, published, notes}`；非 GET 405，上游失败 502。
- semver 支持 `v` 前缀、预发布（`rc.9 < rc.10 < 正式版`）、当前更高不降级。
- 真实查询：当前 `0.4.0` vs 最新 `v0.4.0` → `has_update=false`。

## 验证证据

```
go build ./... / go vet ./...            OK
go test -race ./...                      13 个包全绿（含新增 internal/update）
bash scripts/regression.sh               PASS=28 FAIL=0
sis toollist verify --all --strict       13 份 0 问题
sis toollist tokens                      252/252 通过
API /api/toollists                       12 份 / 252 条 / 47 平替 / 47 指导
```

## QA 第三轮（qa-round3）

- **P1 ×1**：FCP→Shotcut 的 playbook 给了做不到的路径（“用 Premiere 或 Kdenlive 转 FCPXML”）。
  实际两者都只认 FCP7 XML → 已改为「Resolve 免费版导入 .fcpxml 再导出 FCP7 XML，或用 XtoCC」。
- 死链 ×2：Adobe 帮助 URL 缺 `-pro-`；CleanShot 的 `/support` 404 → 已修。
- `.hds` → `.hdd`（Parallels 磁盘镜像扩展名）2 处 → 已修。
- **P2 ×2（本轮已修）**：Hammerspoon 配置路径应为 `~/.hammerspoon/init.lua`（原写成 `~/.config/hammerspoon/`）；
  playbook 判定门禁只看 `data_fidelity` 非空——已补 summary、steps 2–4 条、每步 `source_url` 必须 http(s)、`playbook.verified_at` 格式与未来日期。
- **P3 批量修复**：ItsyCal 统一 `free` 并正名（闭源免费不是 oss）；Raycast 平替 `to.license` 改 `freemium`；
  Ice 平替源站改 GitHub；GrandPerspective 域名 `grandperspectiv` 与 maintenance 改 active；Clipy 改 active；
  rclone 命令语义（`sync dropbox: /本地目录`）；界面版本号 `vv0.4.0`；README/CLI_USAGE 补 `sis update` 与清单数量。
- **Parallels→UTM 口径已统一**：以"先备份数据、重装导回"为稳妥路径，整盘 qemu-img 转换降级为"可尝试、不保证"。
- 待办（Round 04）：旧 14 组 playbook 返工；Premiere→Kdenlive 与 Photoshop→GIMP 的同源重复指导去重。

## 遗留（Round 04）

- P2 其余部分：dmg 打包、`SHA256SUMS`、自动更新（下载+校验+替换）、首启引导三步。
- Windows 分支（P4）尚未开始。
- i18n 词表未抽取。
- 平替 `from` 里混入免费软件（Chrome / Bridge / Fusion）——需明确"隐私替换也算平替"还是换掉。
- Capso 依赖第三方 tap，未在清单内标注。
