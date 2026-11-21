# Round 25 · 文档数字自动化核对

> 日期：2026-11-21

## 为什么

`check-docs.sh` 之前只核对条目数（252 / 52）。但文档里还有一批同样会漂移的数字：
平替组数、playbook 数、i18n 键数、站点文件数、带测试的包数。任何一处改了清单或界面，
文档就会悄悄过期，而这些数字正是发布说明里最容易被用户逐句核对的部分。

## 交付

`scripts/docs-stats.py`（独立脚本，避免 heredoc 里嵌套转义）：

| 输出 | 含义 |
|---|---|
| `12 1` | macOS / Windows 清单份数 |
| `47 8` | 平替组数 |
| `47 8` | playbook 数 |
| `270 270` | zh / en 键数 |
| `32` | `docs/catalog` 文件数 |
| `14 17` | 含测试的包数 / 总包数 |

`check-docs.sh` 用它核对 STATUS：

- `${mac_eq} 组平替`、`${mac_pb} + ${win_pb}` 组 playbook；
- `各 ${zh} 键`，并断言 zh/en 键数相等；
- `${site_files} 个文件`；
- `含测试的 14 个包` 与 `共 17 个包`。

## 顺手纠正一处不准确

STATUS 原文写「`go test ./...` 14 包全绿」——实际跑的是 17 个包，其中 14 个含测试。
已改为「含测试的 14 个包全绿（共 17 个包）」，并让检查器同时核对两个数字。

## 验证

```
./scripts/docs-stats.py     12 1 47 8 47 8 270 270 32 14 17
bash scripts/check-docs.sh  docs: OK
负例：STATUS 改 99 组平替 → exit 1，点名实际 47
make verify                 全绿
```
