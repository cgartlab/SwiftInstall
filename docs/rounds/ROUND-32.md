# Round 32 · `sis update --download` 的失败路径

> 日期：2026-11-21

## 已有覆盖（不是从零开始）

`internal/update/download_test.go` 原本已覆盖：成功路径、SHA256 不匹配（并确认删除成品）、
缺 dmg 资产、缺 SHA256SUMS、校验和无记录、tag 带不带 v、大小写匹配、路径穿越资产名、
目标已存在、超过最大体积。

## 本轮补的四条

| 场景 | 断言 |
|---|---|
| 服务端中途断开（Content-Length 大于实际字节） | 报错、**不留 `.part`**、不留成品 |
| 下载目录不可创建（父路径是普通文件） | 错误指向「创建下载目录」而不是 panic |
| dmg 地址 302 到 `http://` | 拒绝非 https 重定向（可执行产物不能被明文地址替换） |
| 同名候选有两个匹配的 dmg | 报「无法确定」，不随便挑一个 |

四条全部通过，且都验证了失败后目录干净。

## 为什么这些值得单独测

- **中断**：慢网或用户 Ctrl+C 时最容易发生；半成品 `.part` 留在下载目录会让人以为下载成功。
  实现里 `copyErr`/`closeErr`/`rename` 失败都会 `os.Remove(part)`，测试把它钉住。
- **重定向**：`CheckRedirect` 只允许 https 或本机回环 http；这条规则如果没有测试，
  未来有人"为了兼容镜像"放宽时不会被发现。
- **歧义**：发布流水线出过同名多资产的情况，猜错就是给用户下错架构。

## 验证

```
go test -race ./internal/update/    全绿（含新增 4 条）
make verify                          全绿
```

## 仍未验证

真实 GitHub Release 上的下载（需要推 tag）；本地只用 httptest 假服务模拟。
