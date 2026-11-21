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

## 更新流程

```bash
UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden
```

快照变更必须同时更新 `docs/JSON-CONTRACTS.md` 与 CHANGELOG（区分新增 / 破坏性）。
