# Round 18 · JSON 契约加固（黄金快照）

> 日期：2026-11-21

## 问题

Round 17 的契约文档写了"字段只增不改"，但这只是**文档承诺**：没有任何测试会因为改字段名而失败。
`audit.installed_count`、`doctor.toollists`、`update.latest` 任一处改名，全绿通过、下游静默炸掉。

## 做法

`internal/cli/json_golden_test.go`：对 7 条命令捕获真实 stdout，把 JSON 折叠成**字段树 + 类型**，
与签入的快照（`internal/cli/testdata/json/*.json`）比对。

- 只比形状，不比具体值——换机器、换清单内容不会误报；
- 数组取首元素形状，空数组记为 `[]`；
- 覆盖：`toollist list/show/verify/lint`、`audit`、`doctor`、`preset list`；
- `search` / `update` / `tokens` 需要联网，不做快照，靠形状测试与人工核对（文档已注明）。

## 验证

反例实测：把 `toollist list` 的 `playbooks` 字段改名为 `playbook_count` →

```
--- 期望 ---
"playbooks": "number"
--- 实际 ---
"playbook_count": "number"
FAIL
```

改回后立刻恢复通过。说明这道闸门真的会拦，不是摆设。

## 一个被发现的小坑

写快照用例时我给 `audit` 传了 `-f macOS/packages.txt`——它其实**不吃这个 flag**（那是 install 系的持久参数，会被静默忽略），
命令仍然跑通了，用的是默认内置清单。

已在测试里改成 `--toollist essentials`，结果才确定。这类"参数被忽略但命令不报错"的行为，
值得后续在 CLI 层加一条：未知但已注册的 flag 与命令不匹配时给出提示。

## QA 第十八轮：这道闸门自己有三个洞

| 级别 | 问题 | 处理 |
|---|---|---|
| **P0** | 快照绑定本机环境：`audit` 的 `keeps` 在无 `/Applications` 的 runner 上是 `[]`，`doctor` 在 Linux 上多出 `package_manager.error` → **ubuntu CI 必红** | `audit`/`doctor` 改为**浅层校验**（只看顶层字段，数组记 `"array"`），与宿主解耦 |
| P1 | `UPDATE_GOLDEN=1` 可静默重写快照并放行，契约破坏被"更新"掉 | 在 `CI` / `GITHUB_ACTIONS` 下拒绝执行；CI 增加 `git diff --exit-code internal/cli/testdata/json` |
| P1 | 数组只采样首元素：清单加一条缺可选字段的条目就误报 | 改为**合并所有元素的键并集**；实测插入新条目不再误报 |
| P2 | 空数组只记 `"[]"`，元素类型永久失守 | 文档写明这是已知盲区，关键数组靠非空用例兜底 |
| P2 | `preset` 的 HOME 隔离不完整（Linux 看 `XDG_CONFIG_HOME`、Windows 看 `USERPROFILE`） | 三个环境变量都隔离 |
| P2 | 硬编码 `essentials`（macOS 清单）在 Windows 上会被过滤掉 | 按 `runtime.GOOS` 选 `essentials` / `windows-essentials` |

三条负面验证：CI 下重写 → 失败；字段改名 → 失败；清单加条目 → 通过。

## 更新流程

```bash
UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden
```

快照变更必须同时更新 `docs/JSON-CONTRACTS.md` 与 CHANGELOG（区分新增 / 破坏性）。
