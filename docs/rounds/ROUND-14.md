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

## 验证

```
make verify     build / vet / test -race / regression / verify / lint 全绿
```
