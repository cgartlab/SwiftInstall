# CLI 与数据层审计（只读）

审计对象：`cmd/sis/main.go`、`internal/cli/`（36 个文件 / 3902 行）、`internal/manifest/`、`internal/preset/`、`internal/toollist/`、`internal/pkgmeta/`。
方法：读全部源码 + 实际运行 `go build` 出的二进制（`go1.25.0 windows/amd64`），逐条核对 README / CLI_USAGE / CHANGELOG。**没有执行 install / uninstall / residue --purge 等会改动机器的命令**。

## 整体判断

交互体验是这套 CLI 的强项：中文报错带下一步、计划先于执行、危险操作要打字确认、进度与复核都做了。**但它作为脚本组件的契约是坏的**：退出码只有 0 和 1 两个值，失败原因全靠人去读中文句子；`--format json` 有 4 处会输出非 JSON 却照样 exit 0（`toollist verify/export`、`version`、`guide <未知名字>`），还有 2 处在无事可做时输出 0 字节；`--format silent` 在 `audit` 上完全失效、在 `status` 上失去唯一的语义（退出码恒 0）。安全默认值方面，`uninstall`/`install`/`update`/`residue --purge` 都守住了「非交互必须显式 `--yes`」这条规则，但 `preset delete` 是例外——它连确认都没有，删掉用户的预设是即时的、不可撤销的；`preset save` 同名静默覆盖；`mirror apply/restore` 直接改用户 shell 的 rc 文件。数据层（manifest / preset / toollist）结构清楚、告警设计（未知键 warn 不 fail、拼写建议、类型检查）比多数同类工具好，扣分主要在持久化：preset 用 `os.WriteFile` 直接覆盖，不是原子写。文档一致性问题集中在 README 的示例输出（仍是中文化之前 ≤0.4.x 的版本）和 CLI_USAGE 里一张被正文打断的表格。

共 20 条：**P0 = 0，P1 = 6，P2 = 8，P3 = 6**。

## 缺陷清单

| ID | 严重度 | 位置(file:line) | 问题 | 复现命令 | 用户后果 | 建议修法 |
|---|---|---|---|---|---|---|
| CLI-01 | P1 | `cmd/sis/main.go:33-38` | 退出码只有 0/1：参数错误、环境缺失、部分失败、全部失败全返回 1 | `sis list -f nope.yaml; echo $?` / `sis list --format xml; echo $?` | 脚本无法区分「3 项失败，重试这 3 项」与「参数打错了」，只能解析中文 | 定义并文档化退出码表（2=用法、3=环境、4=部分失败、5=全部失败），`main` 里按类型映射 |
| CLI-02 | P1 | `internal/cli/toollist.go:175-227`、`internal/cli/toollist.go:145-173`、`internal/cli/version.go:13-23` | `--format json` 输出非 JSON，退出码仍是 0 | `sis toollist verify --format json` / `sis toollist export --format json` / `sis version --format json` | `\| jq` 直接报解析错误，而 CI 看到 exit 0 认为成功 | 三个命令都补 json 分支（`version` 用 `Run` 且无条件 `Printf`，需改成读 format） |
| CLI-03 | P1 | `internal/cli/guide.go:35-47` | 未命中时把中文提示写进 stdout，然后紧接着输出 JSON | `sis guide NoSuchApp --format json` | stdout 变成「未找到 …」+ JSON，无法解析；`--format silent` 时这行也照样打印 | 提示改走 stderr；silent/json 分支放在未命中判断之前 |
| CLI-04 | P1 | `internal/cli/install.go:121-127`、`internal/cli/uninstall.go:85-90` | 「无事可做」时 JSON 模式 stdout 为 0 字节 | `sis install -f 已全装.yaml --skip-existing --yes --format json` | 空输入让 `jq` 报错；调用方分不清「没活干」与「进程没跑起来」 | 无事可做也输出一份 `{"total":N,"todo":0,"skipped":N,"items":[...]}` |
| CLI-05 | P1 | `internal/cli/residue.go:90-123` | `--purge` 与 `--format json/silent` 组合被静默丢弃：json 分支提前 return，永远走不到 `purgeResidue` | `sis residue -f x.yaml --purge --format json` | 用户以为删了（exit 0、无任何提示），实际一个目录都没删；反过来的情况更危险 | 参数冲突直接报错（「--purge 不支持 --format json」），或在 json 前先执行 purge 并输出结果 |
| CLI-06 | P1 | `internal/cli/preset.go:121-134`、`:80` | `preset delete` 无确认、无 `--yes`；`preset save` 同名静默覆盖 | `sis preset delete work` / `sis preset save work -f other.yaml` | 一条命令即时删掉用户保存的清单，不可撤销；同名保存悄悄替换旧预设 | delete 走 `askWord("删除预设")` 或要求 `--yes`；save 覆盖前提示并要 `--force` |
| CLI-07 | P2 | `internal/cli/status.go:127`、`:160` | 注释写「silent: no output — only the exit code matters」，但函数恒 `return nil` | `sis status -f 有缺项.yaml --format silent; echo $?` | 想用 status 做门禁的脚本永远拿到 0，「silent 只看退出码」是空承诺 | 有 missing/error 时返回非零（配合 CLI-01 的码表） |
| CLI-08 | P2 | `internal/cli/doctor.go:33-139` | 环境缺失（无 winget/brew）只打印 ✗，退出码仍 0 | `sis doctor; echo $?`（无包管理器时） | 唯一的环境自检命令不能当安装前置检查用 | 有 `✗` 段时返回非零；JSON 模式补顶层 `"ok"` 字段 |
| CLI-09 | P2 | `internal/cli/audit.go:50-51` | `printAudit(rep, !noColor && format != "silent")` 只关颜色，不关输出 | `sis audit --format silent` | 实测 stdout 1176 字节，`--format silent` 等于没实现 | silent 分支提前 return（与 `list`/`guide` 一致） |
| CLI-10 | P2 | `internal/cli/helpers.go:79-91`、`internal/cli/list.go:64-65`、`internal/cli/status.go:50-52` | 没有 TTY 检测：重定向/管道时照样输出 ANSI；`NO_COLOR` 环境变量不认 | `cmd /c "sis list -f x.yaml 2> l.txt"` → 2 个 ESC 字节；`NO_COLOR=1` 后仍 2 个 | 日志、CI 输出里全是转义码；用户按社区惯例设 NO_COLOR 无效 | 用 `os.Stdout.Stat()` 判 `ModeCharDevice`，非 TTY 默认无色；同时读 `NO_COLOR` |
| CLI-11 | P2 | `internal/cli/confirm.go:36-46`、`internal/cli/install.go:129-144` | 安装确认默认值是「是」（`[Y/n]`，回车即装），与卸载（必须打字「卸载」）、GUI（焦点放取消）两套标准 | `sis install` → 直接回车 | 手滑一次回车就装 18 个软件；产品自己的安全立场不统一 | 改成 `[y/N]`，或与卸载一样要求输入「安装」 |
| CLI-12 | P2 | `internal/cli/mirror.go:24-67` | `mirror apply/restore` 直接写/删用户 shell rc 的标记块，无确认、无 `--yes`、无 `--dry-run` | `sis mirror apply` | 用户 rc 文件被改动，事前没有任何「将要改哪个文件」的确认 | 先打印将改动的文件，交互确认；非交互要 `--yes`；补 `--dry-run` |
| CLI-13 | P2 | `internal/preset/preset.go:76-94` | 非原子写：`os.WriteFile` 直接覆盖，中途断电/崩溃留下半截 YAML | 写预设时强杀进程 → 下次 `sis preset show` 报解析错误 | 用户保存的清单损坏且无备份，只能手写回来 | 写临时文件 + `os.Rename`（同目录），`toollist.SaveFile` 同样处理 |
| CLI-14 | P2 | `internal/cli/preset.go:40-119` | 人类可读输出全部走 stderr；`preset list --format json` 无预设时是 `{"presets": null}` | `sis preset list \| xargs -n1 sis preset show` | 管道拿不到内容；JSON 消费方要额外处理 null | 结果输出走 stdout，提示走 stderr；空列表输出 `[]` |
| CLI-15 | P3 | `README.md:176-207`、`internal/cli/root.go:185`（`--file` 帮助文本） | 文档与真实 CLI 对不上（详见下方对照） | `sis --help` vs README「命令总览」 | 用户照文档找 `sis mirror`/`sis llm` 找不到；`-p` 不在全局选项里却在示例中使用 | 命令总览补 `mirror`、`llm`（`completion` 可注明自动生成）；全局选项补 `-p, --preset`；`--file` 帮助补 `sis.yml`/`packages.txt` |
| CLI-16 | P3 | `README.md:411-443` | list/status 示例输出是旧版英文，实际已中文化 | `sis list` / `sis status` | 用户按示例 grep `Total:` 会失败 | 用真实输出替换示例（见对照） |
| CLI-17 | P3 | `docs/CLI_USAGE.md:39-46` | 表格被正文打断，后 7 行 `\| sis preset \| …` 失去表头；命令表漏 residue/logs/shortcut/protocol/mirror/llm/update | 在 GitHub 上看该文件 | 表格渲染成裸文本；读者以为只有 20 条命令 | 把第 39 行正文移到表格之后，补齐缺的命令行 |
| CLI-18 | P3 | `internal/manifest/manifest.go:57-68`、`internal/cli/status.go:86` | 重复 ID 折叠大小写敏感，但已装匹配大小写不敏感 | 清单写 `git` + `Git` → `sis list` 显示 2 项 | 同一软件被当两项：install 会装两次或一条跳过一条不跳，与 LESSONS「折叠重复 ID」不符 | `Dedupe` 用 `strings.ToLower` 做键 |
| CLI-19 | P3 | `internal/manifest/validate.go:24-33` vs `internal/cli/list.go`、`status.go` | `kind`/`source` 非法值只在 install/uninstall/tui/gui 路径校验，list/status/audit 放行 | `sis list -f kind=bottle.yaml` 正常，`sis install --dry-run` 报错 | 同一份清单在不同命令下表现不同，用户改完清单不知道哪个命令是对的 | 校验抽成命令级共享步骤（或让 list/status 也调 `Validate`，仅告警不中断） |
| CLI-20 | P3 | `internal/cli/toollist.go:50-53`、`internal/toollist/toollist.go:145,162` | `toollist list` 静默 `continue` 跳过加载失败的内置清单；错误文案仍叫「书单」 | 内置 yaml 损坏时 `sis toollist list` 少一行且无提示；`sis audit --catalog 坏文件.yaml` 报「解析书单失败」 | 清单消失无迹可查；「书单」是 0.4.1 已声称改掉的旧词 | 跳过时往 stderr 打一行警告；`书单` → `软件清单` |

---

## 详情与证据

### CLI-01 退出码只有 0/1

`cmd/sis/main.go` 把 `cli.Execute` 的任何错误统一成 `os.Exit(1)`：

```go
err := cli.Execute(Version, Commit, Date)
if err != nil {
    bootlog.Mark("Execute returned error: %v", err)
    os.Stderr.WriteString(err.Error() + "\n")
    os.Exit(1)
}
```

实测（全部 exit 1，无法区分）：

```
sis list -f nope.yaml      → exit 1  解析清单文件失败: 读取清单失败: open nope.yaml: ...
sis list --format xml      → exit 1  无效的 --format "xml"（可选 table | json | silent）
sis install -f empty.yaml  → exit 1  清单文件校验失败: 清单里没有任何软件
sis install -f badkind.yaml→ exit 1  清单文件校验失败: 软件 "foo" 的 kind "bottle" 无效
```

唯一「非 0 之外」的语义是**用户主动取消 = exit 0**（`install.go:131-136`、`uninstall.go:94-99`），这个选择合理，但意味着 0 同时表示「全部成功」和「用户什么都没做」。

`install` 的部分失败走的是同一条出口（`install.go:184-186`：`summary.Failed > 0` → 返回错误），所以「3 项失败」与「flag 打错」在退出码上完全一样。README/CLI_USAGE/CHANGELOG 都没有退出码表（grep 只命中 `optional` 不影响退出码、winget HRESULT 十六进制显示这两处），`scripts/regression.sh` 也只断言 0/1。

建议：`main` 里按错误类型（用法/环境/部分失败/全部失败）映射到 2/3/4/5，在 `docs/CLI_USAGE.md` 加一张表，`regression.sh` 同步。

### CLI-02 `--format json` 输出非 JSON

三个命令完全忽略 `--format json`（`version` 连 `silent` 也不管）：

```
$ sis toollist verify --format json
项目                      类型  状态  距上次复核
Microsoft PowerToys     条目  新鲜  39 天前
...
exit=0        ← 表格进了 stdout

$ sis toollist export --format json -o w.yaml
已导出：…\w.yaml
分享给别人后，他们可运行：…
exit=0

$ sis version --format json
sis dev
exit=0
```

`toollist verify` 只判断了 `silent`（`toollist.go:190`），`export` 完全没读 format（`:145-173`），`version` 用 `Run` + 无条件 `fmt.Printf`（`version.go:13-23`）。同目录下 `list`、`status`、`audit`、`guide --list`、`doctor`、`mirror show`、`llm show`、`residue`、`search`、`logs` 的 JSON 都实测合法，所以这是遗漏而非设计。

### CLI-03 guide 未命中污染 stdout

```go
if eq == nil {
    fmt.Printf("未找到 %q 的迁移指导。可用的有：\n", name)   // stdout
    return listGuides(cat, format)                        // json 也写 stdout
}
```

```
$ sis guide NoSuchApp --format json
未找到 "NoSuchApp" 的迁移指导。可用的有：
[{"from":"WinRAR","to":"7-Zip",...}]
→ ConvertFrom-Json: Unexpected character … position 0
exit=0

$ sis guide NoSuchApp --format silent
未找到 "NoSuchApp" 的迁移指导。可用的有：   ← 27 字节，silent 也漏
```

### CLI-04 无事可做时 JSON 为空

`renderer.Plan` 只在 `p.DryRun` 时输出，非 dry-run 走 `Summary`；但 `plan.ToDo() == 0` 在两者之前就 return 了：

```
$ sis install -f inst.yaml --skip-existing --yes --format json
exit=0   stdout = 0 字节

$ sis uninstall -f fake.yaml --yes --format json
exit=0   stdout = 0 字节
```

同一份输入加 `--dry-run` 反而有 JSON（`{"todo":0,"skipped":1,...}`），即「预览有数据、真跑没数据」，对脚本最难解释。

### CLI-05 `residue --purge` 被 --format 吞掉

`residue.go` 的顺序是：`format == "json"` → 编码并 `return`（`:90-114`）；`format == "silent"` → `return`（`:115-117`）；然后才 `if purge { return purgeResidue(entries) }`（`:121-123`）。于是：

```
$ sis residue -f x.yaml --purge --format json
{ "source": "x.yaml", "scanned": 2, ... }     ← 只是报告
exit=0                                        ← 一个文件没删，也没提示
```

这是全套产品里唯一删用户数据的功能，却被一个输出格式开关静默关掉。建议改成参数冲突报错（`--purge` 需要交互确认，与 `--format json/silent` 互斥）。

### CLI-06 preset 删除/覆盖无防护

```go
// preset.go:121-134
RunE: func(cmd *cobra.Command, args []string) error {
    if err := preset.Delete(args[0]); err != nil { return err }
    fmt.Fprintf(os.Stderr, "  ✓ 已删除预设 “%s”\n", args[0])
```

```
$ sis preset delete work
✓ 已删除预设 “work”
exit=0        ← 无确认、无 --yes、无回收站
```

`preset.Save` 的注释直接写着「Existing presets with the same name are overwritten」，`sis preset save work -f other.yaml` 两次都返回 `✓ 已保存预设 “work”（2 个包）`，没有任何覆盖提示。这与 `AGENTS.md:151`「非交互执行必须显式 `--yes`」、`LESSONS.md` 危险操作默认「否」的规则不一致——它比 `uninstall` 更松。

### CLI-07 / CLI-08 status 与 doctor 的退出码恒 0

`status.go:127` 注释：「silent: no output — only the exit code matters」，`status.go:160` 是 `return nil`：

```
$ sis status -f dup.yaml --format silent; echo $?
0             ← 两个包都没装（JSON 里 missing=2）
```

`doctor` 同理：`winget` 缺失时只打印 `包管理器 ✗ …`，仍然 `return nil`（`doctor.go:33-139`）。JSON 模式有分段的 `"ok": false` 可判，但退出码不可用——而脚本最容易用的就是退出码。

### CLI-09 audit 的 silent 只关颜色

```go
printAudit(rep, !noColor && format != "silent")
```

颜色参数被关掉了，报告本身照打：`sis audit --format silent` 实测 stdout 1176 字节。`list`、`guide`、`toollist`、`mirror`、`llm` 都有真正的 silent 早退，`audit` 是唯一的例外。

### CLI-10 非 TTY 仍输出 ANSI，NO_COLOR 无效

`newRenderer` 只看 `--no-color`（`helpers.go:81`），不看 stdout/stderr 是不是终端：

```
$ cmd /c "sis list -f dup.yaml 2> l.txt"
l.txt = 75 字节，其中 ESC 0x1B 出现 2 次（"\033[1m(未分类)\033[0m"）

$ cmd /c "set NO_COLOR=1 && sis list -f dup.yaml 2> n.txt"
n.txt = 75 字节，ESC 仍出现 2 次
```

（注：PowerShell 7 的 `2>` 会自行剥掉控制符，必须用 `cmd /c` 才能看到真实字节，否则会误判为「没有颜色」。）影响面是 `list`、`status`、`search`、`install/uninstall` 的计划与汇总、`audit`。

### CLI-11 install 的确认默认是「是」

```go
// confirm.go:36-46
func askYes(question string) consent {
    fmt.Fprintf(os.Stderr, "%s [Y/n] ", question)
```

`install.go:129-144` 用 `askYes("按计划安装 N 个软件？")`，回车即同意；`uninstall` 用 `askWord(..., "卸载")`，必须打字；GUI 的 `askConfirm({danger:true})` 把焦点给取消（`AGENTS.md`「危险操作的默认焦点放在取消上」）。README:318 的示例也印着 `[Y/n]`，所以这是有意的，但它让「一次装 18 个软件」成为一次回车的事，与产品其他地方的安全立场相反。

### CLI-12 mirror 直接改 shell rc

`mirror.go` 的三个子命令都直接执行 `mirror.Apply()` / `mirror.Restore()`，无确认、无 `--yes`、无 `--dry-run`。按 AGENTS「一个受管理的 env 文件 + shell rc 里的标记块」，即 `~/.zshrc` / `~/.bashrc` 会被写入或删除标记块。`sis mirror show --format json` 的输出也证明它读的是真实环境：

```
{"lines":["— Homebrew 镜像环境：未配置（sis mirror apply）—","— npm registry: https://registry.npmjs.org/", ...]}
```

### CLI-13 preset 非原子写入

```go
// preset.go:86-93
buf.Write(data)
return os.WriteFile(p, []byte(buf.String()), 0o644)
```

直接覆盖目标文件。若在 `WriteFile` 中途断电/崩溃，得到半截 YAML，下次 `preset.Load` → `manifest.ParseManifest` 返回解析错误，用户的预设等于丢失且无备份。`toollist.SaveFile`（`toollist.go:177-183`）同样是裸 `os.WriteFile`。

### CLI-14 preset 的人类输出全在 stderr，空 JSON 是 null

```
$ sis preset list 2>/dev/null      → （空）
$ sis preset list 1>/dev/null      → "已保存 1 个预设：work"
$ sis preset list --format json    → {"presets": null}   ← 无预设时
```

`json.MarshalIndent(map[string]any{"presets": names})` 在 `names == nil` 时给出 `null`；`install`/`list`/`status`/`residue` 的空数组都是 `[]`（`manifest.Package` 初始化为空切片），所以这只是 `preset` 一处的不一致。

### CLI-15 文档 vs 实际：命令总览与全局选项

| 文档说的 | 实际的 |
|---|---|
| README:176-198「命令总览」列出 app/web/gui/tui/preset/search/audit/guide/toollist/explain/doctor/install/uninstall/list/status/residue/logs/shortcut/protocol/update/version —— **没有 `sis mirror`、没有 `sis llm`** | `sis --help` 的 Available Commands 里有 `mirror`、`llm`（`root.go:206-207`），README:186 自己还写着「需 sis llm set 配置」 |
| README:200-207「全局选项」= `-f/--file`、`--format`、`--no-color`、`-v/--verbose` —— **没有 `-p/--preset`** | `root.go:184` 注册了 `-p, --preset`；README:275-278 自己又在用 `sis install --preset work` |
| `sis --help` 里 `-f, --file` 说明：「清单文件路径 (默认自动查找 sis.yaml / software_list.txt)」 | `helpers.go:20-25` 实际自动查找 4 个名字：`sis.yaml`、`sis.yml`、`software_list.txt`、`packages.txt`（README:203 与 CLI_USAGE:52 写的是 4 个，帮助文本只写 2 个） |
| CLI_USAGE / README 都没有提到 cobra 自动挂上的 `sis completion` | `sis help` 里能看到 `completion  Generate the autocompletion script for the specified shell` |

### CLI-16 文档 vs 实际：list / status 示例输出

| 文档说的（README:411-422） | 实际的（`sis list -f dup.yaml`） |
|---|---|
| `Packages from packages.txt` | `清单 · dup.yaml` |
| `design` / `figma (optional)` | `(未分类)` / `git` |
| `Total: 3 packages` | `共 2 项` |

| 文档说的（README:435-443） | 实际的（`sis status -f dup.yaml --no-color`） |
|---|---|
| `Checking status of 3 packages from packages.txt` | `检查状态 · dup.yaml · 共 2 项` |
| `[3/3] ✗ figma` | `[1/2] ○ git`（未安装是 ○，不是 ✗） |
| `2 installed, 1 missing` | `已安装 0 项 · 未安装 2 项` |

CHANGELOG 0.5.0「修复」第 84 条已声称「`sis list` 的 `Packages from` / `(optional)` / `Total` 全部中文化」，README 的示例没跟着改。

### CLI-17 CLI_USAGE 表格断裂

`docs/CLI_USAGE.md` 第 26 行起是「| Command | Description |」表格，第 38 行 `sis doctor` 结束，第 39 行插入了一段正文：

> `Built-in toollists: mac-designers, developers, ... (default is chosen by the operating system: mac-designers on macOS, windows-essentials on Windows).`

第 40-46 行继续 `| sis preset | … |`、`| sis install --preset <name> | … |` 等 7 行。渲染时这 7 行失去表头、变成裸文本。此外整张表缺 `residue`、`logs`、`shortcut`、`protocol`、`mirror`、`llm`、`update`、`toollist verify`，而 README 的命令总览里有它们。

### CLI-18 重复 ID 折叠大小写敏感

`Dedupe`（`manifest.go:57-68`）用 `seen[p.ID]` 原样做键；而 `status.go:86` 用的是大小写不敏感的 `backend.IsInstalledIn`，注释明确说「Package managers treat IDs case-insensitively」。

```
清单: packages: [git, Git, git]
$ sis list  → 共 2 项（git、Git）
$ sis status → 两行都显示未安装
```

`LESSONS.md`「清单解析」第 3 条要求「解析时折叠重复 ID」，这里只折叠了完全相同的字符串。建议 `Dedupe` 用 `strings.ToLower`。

### CLI-19 kind/source 校验只覆盖一半命令

`validate.go` 会拒绝 `kind: bottle` 和 `source: apt`，但只有 `install`、`uninstall`、`tui`、`gui` 调了 `Validate`：

```
$ sis list -f badkind.yaml            → 正常列出 foo（exit 0）
$ sis status -f badkind.yaml --format json → 正常（exit 0）
$ sis install -f badkind.yaml --dry-run → 清单文件校验失败: 软件 "foo" 的 kind "bottle" 无效（exit 1）
```

对「改清单 → 先 list 看一眼 → 再 install」的人来说，前一步说没事、后一步报错。

### CLI-20 toollist 静默跳过 + 旧文案「书单」

`toollist list` 的循环：

```go
c, err := toollist.LoadBuiltinNamed(n)
if err != nil { continue }      // 少一行，无警告、无退出码
```

而 `internal/toollist/toollist.go` 里仍有 `读取内置书单失败`（:145）与 `解析书单失败`（:162）。CHANGELOG 0.4.1「文案与文档」条声称「`sis toollist show` 报错「书单」→「软件清单」」，`sis audit --catalog 坏文件.yaml` 仍会报「解析书单失败」，说明那次只改了一处。

---

## 已核对为正常的部分（避免重复排查）

- **非交互必须 `--yes`**：`install`（`install.go:137-143`）、`uninstall`（`uninstall.go:100-105`）、`update`（`update.go:116-132`）、`residue --purge`（`residue.go:177-182`）四条路径都拒绝并返回非零；实测 `$null | sis install -f x.yaml --format json` → exit 1、stdout 0 字节、stderr「非交互环境下安装需要 --yes」。
- **空回车与「没人能回答」是两件事**：`readConsent` 用 `canAsk()` 区分终端回车与 EOF（`confirm.go:60-88`），并有 `confirm_empty_test.go` 覆盖。
- **清单告警不 fail**：未知键、类型错误都进 `Manifest.Warnings` 并打到 stderr，实测 `settings.bogus_key`、`skip_existing: yes-please` 各一条，退出码 0。
- **`kind` 非法值**：`install` 路径下拒绝（`validate.go:24-28`），Homebrew 后端还有第二道 `未知的 Homebrew kind`（`homebrew.go:410`）。
- **linux 没有死路**：`ForCurrentOS` 对非 darwin/windows 直接返回中文错误（`registry.go:20-24`），`doctor` 会把它显示成 ✗ 而不崩；CLI_USAGE:12 与 README:151 的「linux 暂无可用的包后端」与实际一致。
- **toollist 平台过滤**：`sis toollist show mac-designers`（Windows）与 `sis audit --toollist mac-designers` 都返回「适用于 macos，当前平台为 windows，已按平台过滤」，exit 1；`AvailableFor` 对非 macos/windows 平台一律放行，保证 CI 上不空转。
- **preset 名称净化**：`validName` 拒绝空名、`../../evil`、首尾空格与连续空格，实测都 exit 1；`withTempHome` 同时设置 `HOME`/`XDG_CONFIG_HOME`/`APPDATA` 并断言 `UserConfigDir()` 落在临时目录内（`preset_test.go:14`），隔离是真的。
- **日志脱敏**：`internal/log/redact.go` 在唯一文本出口做 `Redact`，`--api-key` 不会进日志与反馈包（`redact_test.go` 覆盖）；`sis llm set --api-key` 仍会在进程列表/命令历史里可见，属可接受的权衡。
- **重试为负值不会跳过安装**：`engine.retry` 把 `maxAttempts` 夹到 ≥1（`engine.go`），`--retry -1` 安全。
- **多数命令的 JSON 合法**：`list`、`status`、`audit`、`guide --list`、`doctor`、`mirror show`、`llm show`、`residue`、`search`、`logs`、`toollist list/show`、`preset list/show` 逐个用 `ConvertFrom-Json` 验证通过（例外见 CLI-02/03/04）。
