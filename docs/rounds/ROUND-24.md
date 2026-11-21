# Round 24 · 决策视图的安装标识

> 日期：2026-11-21

## 问题（QA 第二十五轮 P2）

决策视图「换掉」后保存清单，用的是**显示名**当安装 ID：

```js
S.decidedSwap.map((it) => ({ id: it.name, ... }))   // id = "Kdenlive"
```

`brew install "Kdenlive"` 必然失败——真实 token 是 `kdenlive`。
整份由决策视图生成的清单都装不上，而这是产品最核心的一条路径：**看到平替 → 决定换 → 保存 → 安装**。

## 修复

| 位置 | 变化 |
|---|---|
| `toollist.To` | 新增 `InstallIDFor(goos)`（与 `Item` 同一套规则）与只读 JSON 字段 `install_id` |
| `gui.withInstallIDs` | 除 `items[]` 外，`equivalences[].to` 也按平台填充 |
| `shell.js` | 决策卡构建时带上 `id: eq.to.install_id \|\| eq.to.name`；保存时用 `it.id \|\| it.name` |

## 测试

- `TestToInstallIDFor`：7 组，含空串与 `linux` 视作非 Windows；
- `TestToollistJSONEquivalencesHaveInstallID`：真实 HTTP 处理器，`av` 清单的每条平替都带正确 `install_id`；
- "Windows 只有 brew" 的用例显式标注为**已知限制**，不再当成期望行为。

## 文档

`JSON-CONTRACTS.md` 补 `GET /api/toollist` 段：`install_id` 只出现在这个接口，
CLI 与 YAML 导出都不含——避免把平台相关的值写进可分享清单。

## 验证

```
go test ./internal/toollist ./internal/gui   通过
make verify                                  全绿
```
