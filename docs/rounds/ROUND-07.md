# Round 07 · P4 Windows 第一刀：winget id 可核验 + 清单 33 条

> 日期：2026-11-21
> 分支：`feat/p1-content`（Windows 线先就地推进，稳定后再开 `feat/windows-native`）

## 为什么先做这个

Windows 线上最容易出错、也最难在本机发现的是：**清单里的 winget id 是不是真的存在**。
它和 macOS 的 brew token 一样，字段校验管不了——格式合规、id 写着，但 `winget install` 会失败。

macOS 上无法运行 `winget search`，但 winget 的清单都在 `microsoft/winget-pkgs` 仓库里，
所以"id 是否存在"可以在任何系统上**证伪**。

## 交付

| 项 | 说明 |
|---|---|
| `internal/toollist/winget.go` | `CheckWingetTokens`：把 `Publisher.Package[.Sub]` 映射成 `manifests/<首字母>/<Publisher>/<Package>/<Sub>`，并发查询 GitHub contents API |
| CLI | `sis toollist tokens --platform all\|macos\|windows`；JSON 输出 `{"brew":{...},"winget":{...}}` |
| 错误分类 | `missing`（两个候选路径都 404）/ `error`（网络失败、5xx、非限流 403）/ `rate-limited`（403 额度为 0 或 429）/ `invalid`（不是 Publisher.Package 形式） |
| 测试 | 路径映射、缺失、限流、平台过滤、无 winget 字段不计入 |
| CI | `tokens.yml` 的检查步骤注入 `GITHUB_TOKEN`，每周一自动跑 brew + winget |
| 清单 | `windows-essentials.yaml` **19 → 33 条**，新增 14 条全部先核验存在再写入 |

新增条目：PowerShell 7、VSCodium、Node.js、WinMerge、ShareX、Rufus、Notepad++、Sublime Text 4、
LibreOffice、qBittorrent、WireGuard、Tailscale、Google Chrome、Python 3.12。

**核验过程中被证伪并放弃的 id**（写下来避免以后重犯）：

| 候选 | 结果 | 处理 |
|---|---|---|
| `LibreOffice.LibreOffice` | 404 | 改用 `TheDocumentFoundation.LibreOffice` |
| `Signal.Signal` | 404 | 本轮不收 |
| `Python.Python.3.12` | 404 | 本轮不收 |
| `SublimeHQ.SublimeText.4` | 目录为 `SublimeHQ/SublimeText/4` | 保留（映射规则已覆盖多段 id） |

## 验证

```
go test ./...                          13 包全绿
regression                             PASS=28 FAIL=0
sis toollist verify --all --strict     13 份 0 问题
sis toollist tokens（带 token；退出码 0=全通过 / 1=有不可用 / 2=核验未完成）
  brew token：检查 252 个，问题 0 个
  winget id ：检查  33 个，问题 0 个
GOOS=windows GOARCH=amd64 go build ./...  通过
```

**退出码语义**：`0` 全部通过；`1` 有 id/token 不存在（内容问题）；`2` 核验没做完（网络/限流，不代表内容有问题）。
`--format json` 按平台裁剪：`--platform all` 输出 `{"brew":{...},"winget":{...}}`，单平台只输出对应键。

## 这轮**没有**验证的（不要当成已完成）

- **没有 Windows 机器**：`winget install` / 卸载 / 已装扫描都没实际执行过。
- **Windows 上的 GUI 没跑过**：只保证 `GOOS=windows` 能编译，WebView2 / 浏览器打开路径未实测。
- 原生 Windows 窗口（Wails）未开始；当前 Windows 上可用的是 `sis gui` + 浏览器。

## 下一轮

1. Windows GUI 适配与验收（需要一台 Windows 或虚拟机）。
2. `feat/windows-native` 分支：Wails WebView2 窗口。
3. 清单继续扩到 50 条（同样先核验后写入）。
