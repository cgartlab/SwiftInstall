# Round 17 · JSON 输出契约

> 日期：2026-11-21

## 问题

`sis toollist list --format json` 返回裸数组，`GET /api/toollists` 返回 `{"toollists":[...]}`；
两处都没写进文档。下游脚本只能猜，或者写 defensive 解析。

## 交付

- `docs/JSON-CONTRACTS.md`：逐命令字段表、退出码差异、空数组约定；
- `internal/cli/json_contract_test.go`：执行真实命令、捕获 stdout、断言形状。

## QA 第十七轮：文档与实现的三处不一致

| 级别 | 问题 | 处理 |
|---|---|---|
| P1 | 契约写"有问题退出 1"，但 `verify` 默认总是 0，只有 `--strict` 才 1 | 文档写明差异，并点明 CI 必须用 `--strict` |
| P2 | `preset list` 空列表输出 `null` | 代码补 `[]`（与 `search.hits` 一致） |
| P2 | 新测试没断言 `problems` 非 null | 补断言；破坏性验证确认会失败 |
| P3 | `doctor` 示例不是合法 JSON、漏三个字段 | 补全 `lists/ok/stale` |
| P3 | `lint` 仅 warn 时退出 0 未记录 | 写进退出码说明 |
| P3 | `update` 失败返回 1 而非 2 | 写进退出码说明 |

## 遗留（已记入 ROADMAP）

"字段只增不改"仍只是文档承诺：没有 golden 快照，show / tokens / audit / doctor / search / preset / update
七条命令也没有形状测试。下一轮做契约加固。
