# Windows 功能测试方案与执行结果

> 日期：2026-11-30 · 平台：Windows/amd64 · 版本：v0.4.1 · winget v1.29.380
> 原则：**不真正安装/卸载任何软件**，安装/卸载类一律 `--dry-run`；“更新/可获取性”类只用 `winget show --exact` 确认**可获取 = 可安装**即算通过（用户口径：只要能下载，就等于可以安装）。

## 一、测试方案全表（覆盖全部功能）

| 编号 | 模块 | 用例 | 步骤 | 判定标准 |
|---|---|---|---|---|
| A01–A04 | 构建 | 编译/全量/vet/单测 | `go build ./...`、`go vet ./...`、`go test ./...` | 退出码 0、无 FAIL |
| A05–A06 | 环境 | winget 可用/源可用 | `winget --version`、`winget search --exact Git.Git` | 退出码 0 |
| A07–A10 | 基础 | version/help/子命令可达/未知命令 | `sis version`、`sis --help`、各 `--help`、`sis foo` | 正常/未知命令非 0 |
| A11–A12 | doctor | 自检 / JSON | `sis doctor`、`--format json` | 退出码 0、JSON 合法 |
| A13–A17 | toollist | list/show(存在/不存在)/export/verify | 对应命令 | 正常；不存在非 0 |
| A18–A19 | audit | 体检 / JSON | `sis audit`、`--format json` | 分组合理、JSON 合法 |
| A20–A22 | guide | --list / 指定 / 无匹配 | `sis guide …` | 正常、无匹配给可用列表 |
| A23–A26 | list/status | 读清单/JSON/category/status | `-f Windows/software_list.txt` 等 | 数量正确、退出码 0 |
| A27–A29 | install/uninstall | dry-run / dry-run / 缺 --yes | 对应命令 | dry-run 无副作用；缺 --yes 非 0 |
| A30–A31 | search | winget 后端 / 空参 | `sis search python` / `sis search` | 明确提示；缺参非 0 |
| A32–A34 | preset/mirror/llm | list / show / show | 只读命令 | 退出码 0、key 脱敏 |
| A35–A36 | 更新/可获取 | `winget show --exact <id>` ×若干 / 不存在 | 只读查询 | 存在=0 可获取；不存在非 0 不崩 |
| A37–A42 | 错误路径 | 缺清单/无默认清单/非法 format/非法 YAML/空 packages/空 id | 构造临时清单 | 均清晰报错、非 0 |
| A43–A46 | 平台/编码 | 中文乱码/退出码语义/--no-color/非 TTY 颜色 | 字节比对/重定向 | 不乱码、语义一致、非 TTY 无颜色 |
| A47–A50 | 交互/真机 | GUI/TUI 启动、真实安装/卸载、mirror apply | — | **本轮未执行**（交互式或会改系统/装软件，需真机手测） |

## 二、已执行结果（52 个判定点）

- **通过：47**（其中 8 项“通过⚠”= 功能正确但有缺陷，见下）
- **失败：3** —— A42 `list` 不校验空 id、A43 中文在 cp936 控制台乱码、A46 非 TTY 仍输出 ANSI 颜色
- **未执行/需真机：8+** —— GUI/TUI 启动、真实安装、真实卸载、mirror apply/restore、explain 实联、winget 实际下载、断网压测

要点：构建/单测全绿；doctor/audit/toollist/guide/list/status 在 UTF-8 终端下功能与中文内容正确；错误路径退出码规范；`winget show` 抽查 Git/7-Zip/PowerToys/VSCode/Obsidian 等均可获取。

## 三、真实发现的问题

| # | 严重度 | 模块 | 现象 | 证据 |
|---|---|---|---|---|
| D1 | 中（Windows 特有） | 编码 | CLI 输出 UTF-8 但**未设控制台代码页**，默认 cp936 下中文乱码（遗留 .bat 有 `chcp 65001`，新 CLI 没有） | 原始字节 `E8 BD AF E4 BB B6…`；GBK 解码得乱码；全仓无 `SetConsoleOutputCP/chcp`（除 .bat） |
| D2 | 中 | status/winget | `status` 对 53 包逐包 `winget list`，实测 >120s；**winget 后端未实现 `InstalledSet`**，走了逐包回退（CHANGELOG 的“批量 43→3s”对 Windows 不成立） | 耗时 >120s；`winget.go` 无 InstalledSet；`status.go` 断言失败后逐包 |
| D3 | 中 | uninstall dry-run | 把全部 53 包标 `✓ succeeded`，实际只 24 已装 → **预览不反映“未装将跳过”**，误导 | dry-run `Total:53 53 succeeded`；status `24 installed` |
| D4 | 低-中 | install dry-run | 不显示 `skip_existing` 将跳过的包 | dry-run 53 全 ✓；engine 的 skip 判定在 DryRun 时被绕过 |
| D5 | 低 | 颜色 | 非 TTY（管道/CI）默认仍输出 ANSI，需手动 `--no-color` | `audit` 重定向 ESC=10 |
| D6 | 低 | list 校验 | `list` 不做 Validate，空 id 清单仍 exit 0 打印空行（install/uninstall 会报错） | 临时 emptyid 清单：list exit 0，install exit 1 |
| D7 | 低 | doctor/LLM | 仅凭“配置存在”打绿 ✓，不校验连通性（端点 `127.0.0.1:9` 不可达仍 ✓） | doctor `✓ 已配置`；`llm test` 实测 refused |
| D8 | 低 | search | 后端不支持却用**退出码 1**，脚本易误判为故障 | `sis search python` exit 1 |
| D9 | 低 | version | 本地默认 `0.2.3`，与 tag v0.4.1 脱节 | `main.go:13` |
| D10 | 信息 | preset | 存在历史测试残留预设 `bad`（非法 YAML），`preset show bad` 抛原始 parse 错 | 数据残留非代码 bug |

## 四、建议后续真机验证

1. 真实安装闭环（挑 `7zip.7zip`，验证进度/重试/汇总与退出码解析）
2. 真实卸载闭环（`--yes`），确认 D3 的“跳过未装”在生产路径成立
3. Windows 中文编码真机（默认 cmd cp936 与 Windows Terminal 分别验证；修复方向：程序内 `SetConsoleOutputCP(65001)`）
4. `status` 性能：为 winget 补 `InstalledSet`（一次全量 `winget list` 解析）
5. GUI/TUI 手测；6. mirror apply/restore 幂等与回滚；7. LLM 实联；8. 断网/源不可达的错误友好度；9. dry-run 预览一致性回归；10. CI 上非 TTY 默认无颜色
