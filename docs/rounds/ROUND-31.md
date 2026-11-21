# Round 31 · 首启引导的状态收口

> 日期：2026-11-21

## 原计划与一个反例

原计划把"0 个包"拆成三种状态：真首次启动 / 用户清空清单 / 清单加载失败。

先验证前提，发现后两种**今天不可达**：

- `manifest.Validate` 直接拒绝 `packages: []`（报 `manifest contains no packages`），
  所以"清单在但为空"根本无法进入 GUI；
- 清单解析失败时 `runGUI` 直接返回错误，GUI 不会启动。

我把刚写好的"空清单"分支撤掉了——为一个不可达状态维护一套 UI 与文案只会变成死代码。

**教训：先确认状态是否可达，再为它写分支。**

## 真正找到的问题

`first_run` 只在启动时计算（没有清单 → true），之后**永远不会变**。
用户保存并切换到自己的清单后：

- 列表已经出现、引导已经消失（因为 `packages.length > 0`），
- 但底栏仍然写着「首次启动 · 环境体检」。

修复：`loadPreset`（保存并切换到预设）时把 `opts.FirstRun` 置为 false。
底栏随之显示真实来源（`preset: demo`）。

## 端到端验证（真实进程）

```
HOME=临时目录 sis gui --port 7838
→ 首页：三步引导 + 底栏「首次启动 · 环境体检」
→ POST /api/preset?action=save {"name":"demo","packages":[git, raycast]}
→ /api/state：first_run=false, source=preset: demo, packages=2
→ 刷新：列表出现 git（已安装）/ raycast，底栏显示 preset: demo，引导消失
```

新增 `TestStateFirstRunClearedAfterPreset` 锁住该行为。

## QA 第三十三轮

| 级别 | 问题 | 处理 |
|---|---|---|
| **P1** | 本轮引入了 data race：`FirstRun` 在 `loadPreset` 里持锁写、`handleState` 里裸读 | 新增 `currentFirstRun()`（RLock），`handleState` 改用；新增并发测试在 `-race` 下锁住 |
| P3 | `preset.Save` 允许空清单，写出一个**启动器自己会拒绝**的预设 | `Save` 拒绝空预设，与 `manifest.Validate` 对齐 |
| P3 | `--preset work` 启动时底栏显示绝对路径 | 显示 `preset: work`，与 session 内切换一致 |

## QA 第三十四轮

上一轮修完后 QA 继续加压，确认 race 修掉了，同时提出三条 P3 与一个建议：

| 级别 | 问题 | 处理 |
|---|---|---|
| P3 | `--preset X -f Y` 同时给出时，`-f` 被静默忽略，来源又退回路径 | 直接报错「只能指定一个清单来源」；补测试 |
| P3 | `handleState` 分三次加锁读，切预设瞬间可能出现「旧清单 + 新来源」 | 新增 `snapshot()`，一次 RLock 取全 `{manifest, source, firstRun}` |
| P3 | 注释错位（`currentSource` 的注释挂在了 `currentFirstRun` 上） | 归位 |
| 建议 | 把 QA 的并发测试收进仓库 | 加强为 8 写（保存/切换/大清单替换）× 8 读（state/presets）；**已用父提交反向验证会报 DATA RACE**，修复后归零 |

## 未做

- 清单加载失败的错误页：GUI 根本不会启动，属于 CLI 启动期错误，不在 GUI 状态里。
