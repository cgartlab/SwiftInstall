# Round 08 · Windows 清单扩到 50 条

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 做法

沿用 Round 07 的规矩：**先核验 winget id 存在，再写进清单**，不凭印象填。

新增 19 条：WinSCP、PuTTY、Wireshark、Proton VPN、OpenVPN、CPU-Z、HWiNFO、CrystalDiskInfo、
Ventoy、Flow Launcher、AutoHotkey、SumatraPDF、calibre、Joplin、JabRef、ONLYOFFICE、Go、
balenaEtcher、TreeSize Free。

覆盖：网络与远程（4）、系统与硬件（4）、效率（2）、文档（4）、办公（1）、开发（1）、VPN（2）。

## 核验中被证伪 / 修正的

| 候选 | 结果 | 处理 |
|---|---|---|
| `Wireshark.Wireshark` | 404 | 实际是 `WiresharkFoundation.Wireshark` |
| `Zotero.Zotero` | 404 | 两轮复核都不存在 → 本轮不收 |
| `JAMSoftware.TreeSize.Free` | **存在**（`j/JAMSoftware/TreeSize/Free`） | 我先前单次探测失败就写成了 404，属误判；已补进清单 |
| `Balena.Etcher` | **存在**（`b/Balena/Etcher`） | 同上；已补进清单 |

**这一段本身出过错**：QA 复核发现 TreeSize Free 与 balenaEtcher 都存在，是我一次探测失败就当成了"证伪"。
规则已写进 `LESSONS.md`：一次探测失败不等于不存在，写"404"前必须复现或换方式确认。

写清单时还自查出一处重复：我新增的条目与清单里已有的一条用了同一个 winget id，已删掉新增那条。
当时我在记录里给它安了一个名字，实际没有核验过——所以这里只写"已有条目"，不写名字。

## 新增的闸门

`toollist verify` 现在会报**同一清单内安装标识重复**（brew 与 winget 分别检查）。
QA 用它复现过：把 VLC 的 winget 改成 `Git.Git`，立刻就报
`winget 安装标识 "Git.Git" 重复（Git 与 VLC）`。
在此之前"52 条 = 52 个唯一 id"只是人工结论，工具看不见。

## 验证

```
sis toollist verify --all --strict     13 份 0 问题
sis toollist tokens --platform windows 52 / 52 通过
go test ./...                          13 包全绿
regression                             PASS=28 FAIL=0
GOOS=windows GOARCH=amd64 build        通过
```

## 仍未验证

没有 Windows 机器，`winget install` 与 GUI 依旧没跑过。
"id 存在"不等于"装出来就是那款软件"——例如 `OpenJS.NodeJS` 装的是 Current 而非 LTS，
这类渠道语义只有真机能确认。
