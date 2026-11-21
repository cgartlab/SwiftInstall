# Round 33 · 改动之后重跑干净环境演练

> 日期：2026-11-21

## 为什么现在重跑

Round 26 首次跑通 `make rehearse` 之后，仓库又改了：官网字段（304 条 + 55 组）、
分享物料与 i18n（275 键）、`FirstRun` 并发修复、下载失败路径测试。

这些改动都可能影响"新 clone 从零到发布前"这条链路——比如站点产物是否与清单同步、
`preflight` 是否仍能通过、`docs/catalog` 是否需要重新生成。只在累积过产物的工作区里能跑，
不算数。

## 结果

```
make rehearse VERSION_OVERRIDE=0.5.0
  1/3 make verify                通过（build / vet / test -race / regression / verify / lint / docs）
  2/3 make simulate-release      通过（4 平台交叉编译 + dmg + SHA256SUMS 格式 + 用户校验命令）
  3/3 preflight-release 0.5.0    7 项通过（含 dmg 5.8M、plist 0.5.0、ad-hoc 签名、
                                 站点与清单一致、发布说明存在）
```

## 同时复核

- `docs-stats.py`：`12 1 47 8 47 8 275 275 32 14 17`，与 STATUS 一致；
- `make links`：可达 178 · 封爬虫 3 · **死链 0 · 可疑 0** · 未核实 19（GitHub 等站点超时，
  按设计记为"未核实"而不是死链，退出码 2）。

## 结论

改动没有破坏发布链路。**0.5.0 仍然只差一条 `git tag`。**

## 说明

`links` 退出码 2 是预期：本机网络下部分站点超时。CI 里若出现真实死链会是退出码 1。
