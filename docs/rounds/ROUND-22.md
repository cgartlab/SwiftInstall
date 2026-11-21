# Round 22 · Windows 侧本地可验证部分

> 日期：2026-11-21

## 背景

Windows 真机仍然没有（`STATUS.md` 里「Windows 一切运行时行为」仍是未验证项）。
但"命令拼错"、"ID 解析错"这类问题不需要真机就能测——以前 `winget.go` 把参数字面量
散落在三个方法里，参数拼装没有任何测试。

## 做了什么

**`internal/backend/winget.go`**：把参数拼装抽成三个纯函数

```go
wingetListArgs(id)
wingetInstallArgs(id, opts)   // 含 --proxy 追加
wingetUninstallArgs(id)
```

`Install` / `Uninstall` / `IsInstalled` 只负责调用与错误处理。

**测试（`winget_test.go`，4 组）**

1. `list` 参数精确匹配；
2. `install` 参数精确匹配（`--exact --silent --accept-*`）；
3. 有代理时 `--proxy <value>` 追加在末尾；
4. **ID 永远是单个参数**：用 `Foo; rm -rf /` 这种值验证它不会被拆开——`exec.Command` 不经过 shell，
   所以不存在注入面，但这条测试把"必须传单个参数"锁住。

**`InstallID` 测试（4 组）**：只有 brew / 只有 winget / 两者都有时优先 brew / `brew: homebrew` 例外。

**`Validate` 测试**：Windows 清单的条目缺 `winget` 必须报错（以前只有代码、没有测试）。

## 验证

```
go test ./internal/backend/ ./internal/toollist/   通过
GOOS=windows go build ./...                        通过
GOOS=windows go vet ./internal/backend/            通过
make verify                                        全绿
```

## 仍然未验证

- `winget install/uninstall` 的真实执行与退出码；
- 已装扫描在真实 Windows 上的输出格式；
- WebView2 窗口与 Windows GUI；
- 这些必须等 Windows 机器，已写在 `STATUS.md` §2。
