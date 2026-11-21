# Round 05 · 界面文案 i18n 机制与骨架抽取

> 日期：2026-11-21
> 分支：`feat/p1-content`

## 目标

把界面文案从组件里抽出来，建立"中文优先、英文可选"的机制；不碰内容数据（YAML）。

## 交付

| 项 | 说明 |
|---|---|
| `ui/i18n.js` | `MESSAGES`（zh-CN + en 两份同键表）、`t(key, vars)`、`apply(document)`、`setLang()`、缺键回退 |
| 静态节点 | `data-i18n` / `data-i18n-placeholder` / `data-i18n-title`，由 `apply()` 填充 |
| 已抽取 | 侧栏、视图标题/副标题、筛选与搜索、操作栏、空态、首启三步、计划抽屉、更新抽屉、宿主标识、安装状态徽标 |
| 文档 | `docs/I18N.md`（规则、键命名、覆盖面、验收命令） |

## 一个产品判断（不是技术细节）

**默认中文，不跟随浏览器语言。**

第一版实现跟随 `navigator.language`，结果在英文系统上得到"英文界面 + 中文内容"的混合体：侧栏是 Library/Discover，条目 why 与分类名仍是中文。这比全中文更难读。

产品定位与内容都是中文，所以：默认 `zh-CN`，`?lang=en` 显式切换，后续设置项再开放。已写入 `docs/I18N.md`。

## 验证

```
node --check i18n.js / shell.js         通过
中文页：与抽取前一致（43 个软件，徽标/按钮/空态均中文）
英文页：侧栏、标题、筛选、操作栏、状态徽标均为英文；无"作为文本显示的 key"
截图：docs/screenshots/web-library.png、web-library-en.png
go test ./...                            13 包全绿
regression                               PASS=28 FAIL=0
```

## 未完成（Round 06）

- 发现页卡片、导入流程、体检/决策/自检/分享正文、命令面板条目、toast、设置抽屉。
- 语言选择进设置（需要决定是否写 localStorage——本项目默认不写本地存储）。
- 内容层本地化（YAML 标题/why）另立方案，不混进界面词表。
