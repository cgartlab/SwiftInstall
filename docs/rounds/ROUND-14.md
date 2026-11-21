# Round 14 · 状态口径与一键门禁

> 日期：2026-11-21

## 为什么做

前面 13 轮留下了大量"已完成"的表述，但完成的标准并不一致：有的指代码写完，有的指测试通过，有的指端到端可用。
最典型的是 P2 与 P4——代码与内容都齐了，但**一个 dmg 没下载过、一台 Windows 没跑过**，文档里却容易出现"已完成"。

## 交付

| 项 | 说明 |
|---|---|
| `docs/STATUS.md` | 唯一的项目状态口径：每条状态都带证据命令与"缺什么条件" |
| `ROADMAP.md` 顶部 | 指向 STATUS.md，明确"路线图只写编排与验收标准" |
| `make verify` | 一次跑完本地可验证的全部门禁：build / vet / test -race / regression / verify / lint |

## 写进 STATUS 的"未验证"清单

1. macOS 真实安装/卸载（本轮次的测试都是只读或 dry-run）
2. dmg 下载→校验→落盘（只在本地假 release 上验证过）
3. release workflow 的 dmg 与 verify job（没在 GitHub 上跑过）
4. Windows 一切运行时行为
5. 47 + 8 组迁移指导的可执行性（没有一组在真机上走通过）
6. `cgartlab.com/catalog` 部署
7. 英文界面的母语校对与真实使用

## 一个自查

`docs/ROADMAP.md` 的 P3 是「商业化」，而我在前几轮口头把它说成「体验精修」——已在文档里核对，
没有残留的错误引用；体验类工作（i18n / 设计统一）在 STATUS 里作为横向项单列，不占用路线图阶段号。

## QA 第十四轮：我说改了、其实没改

QA 指出 ROADMAP.md **根本没被修改**：`git show --stat da4f441` 里没有它。
原因是我的替换锚点没匹配上，脚本静默跳过，而我还打印了"roadmap linked"。

已修：ROADMAP 顶部指向 STATUS；§0 的过期事实（5 份 / 100 项、27/27、缺 i18n）按实测重写；
P1 的"14 组待精修"删除（Round 04 已返工）；"自建 tap"明确标为不做（改走 dmg）。

新增闸门 `scripts/check-docs.sh`（已进 `make verify`）：

- ROADMAP 必须指向 STATUS；
- 过期表述（"5 份清单 / 100 项"、"27/27"）不许回流；
- STATUS 的条目数字必须与 `toollist list` 一致（macOS 与 Windows 分别核对；无 python3 时跳过数字项而不是报错）。

这样"文档说改了"以后有命令可查。

## 验证

```
make verify     build / vet / test -race / regression / verify / lint 全绿
```
