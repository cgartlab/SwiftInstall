# Round 08 · Windows 清单扩到 50 条

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 做法

沿用 Round 07 的规矩：**先核验 winget id 存在，再写进清单**，不凭印象填。

新增 17 条：WinSCP、PuTTY、Wireshark、Proton VPN、OpenVPN、CPU-Z、HWiNFO、CrystalDiskInfo、
Ventoy、Flow Launcher、AutoHotkey、SumatraPDF、calibre、Joplin、JabRef、ONLYOFFICE、Go。

覆盖：网络与远程（4）、系统与硬件（4）、效率（2）、文档（4）、办公（1）、开发（1）、VPN（2）。

## 核验中被证伪 / 修正的

| 候选 | 结果 | 处理 |
|---|---|---|
| `Wireshark.Wireshark` | 404 | 实际是 `WiresharkFoundation.Wireshark` |
| `JAMSoftware.TreeSize.Free` | 404 | 免费版没有独立 id，免费包是付费版的一部分 → 不收 |
| `Zotero.Zotero` | 404 | 未找到可信 id → 不收（不用猜） |
| `Balena.Etcher` | 404 | 同上 → 不收 |

写清单时还自查出一处**重复**：我新增的 API 调试条目与已有的 Bruno 用了同一个 winget id，已删掉重复项。
最终 50 条对应 50 个唯一 id。

## 验证

```
sis toollist verify --all --strict     13 份 0 问题
sis toollist tokens --platform windows 50 / 50 通过
go test ./...                          13 包全绿
regression                             PASS=28 FAIL=0
GOOS=windows GOARCH=amd64 build        通过
```

## 仍未验证

没有 Windows 机器，`winget install` 与 GUI 依旧没跑过。
"id 存在"不等于"装出来就是那款软件"——例如 `OpenJS.NodeJS` 装的是 Current 而非 LTS，
这类渠道语义只有真机能确认。
