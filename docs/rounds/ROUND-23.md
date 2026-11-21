# Round 23 · 安装标识按平台解析

> 日期：2026-11-21

## 问题

QA 第二十四轮指出：`Item.InstallID()` 没有生产调用方，GUI「设为安装清单」用的是 `shell.js` 里
另一份实现，回退顺序 `brew > winget > name`；而 `install_id` 字段根本不存在，第一个分支永远 `undefined`。

内置清单里没有条目同时带 brew 与 winget，所以线上暂时无感。但**不写 platform 的导入清单在所有平台可见**：
Windows 用户对这类条目会拿到 brew token（如 `git`），`winget --id git` 必然装不上。

更糟的是我上一轮补的测试把"brew 优先"写成了 `want`——等于把这个错误语义固化成契约。

## 修复

| 位置 | 变化 |
|---|---|
| `toollist.Item` | 新增 `InstallIDFor(goos)`：Windows 优先 winget，其余优先 brew；`homebrew` 例外保留 |
| `toollist.Item` | 新增 `InstallIDValue`（`yaml:"-"`，只出现在 JSON），由服务端按平台填好 |
| `gui.handleToollist` | 返回清单前复制一份并填 `install_id`，前端不再自己猜 |
| `shell.js` | 改为 `it.install_id \|\| it.name`；删掉 `kind: it.brew ? "" : ""` 这句死逻辑 |

## 测试

- `TestInstallIDFor`：7 组，含**关键用例**"Windows 两者都有 → winget"；
- `TestToollistJSONHasInstallID`：真实 HTTP 处理器返回的每个条目都带正确 `install_id`；
- `TestWingetArgsReachExecAsSeparateArgv`：用真实 `exec.Command` 断言 argv 为 8 个元素，
  ID 是独立一项（补上上一轮"同义反复"的测试强度）；
- `TestValidateWindowsRequiresWinget` 保留。

## 验证

```
go test ./internal/toollist ./internal/gui ./internal/backend   通过
make verify                                                    全绿（含 JSON 快照）
```

## 仍未验证

Windows 上真实执行 `winget install` 的行为不变——这轮修的是"把哪个 ID 交给 winget"，
不是"winget 能不能装"。
