# Round 28 · 官网入口铺到列表行

> 日期：2026-11-21

## 为什么

Round 27 把官网放进了详情面板和静态页，但用户第一眼看到的是**列表**——在那里只有软件名，
想核对官网还得先点开详情。既然要求是"不让用户点到错的链接"，入口就应该在名字旁边。

## 实现

| 位置 | 变化 |
|---|---|
| `/api/state` | 每个 package 增加 `homepage`，服务端用内置清单查好（`curatedHomepage`） |
| 列表行 | 名称右侧出现 `↗`，链接到官网，`rel="noopener noreferrer"`，tooltip 显示「官网 · 域名」 |
| 交互 | 点 `↗` 不会触发行点击（`stopPropagation`），只在悬停/聚焦时提高不透明度 |
| 无障碍 | `aria-label="官网: <包名>"`，键盘可聚焦 |

## 一个被截图抓到的 bug

`.row` 是 **4 列 grid**（复选框 / 图标 / 名称 / 状态）。我一开始把 `↗` 作为第 5 个子元素加在
row 末尾，grid 自动把它挤到下一行，整张列表的状态 pill 全部错位。

截图一眼就看见了；改成放进 `row-main` 内部（`margin-left:auto` 推到右侧），布局恢复。
这再次说明：**列表类布局改动必须截图验证**，类型检查不会发现它。

## 测试

- `TestStatePackagesHaveHomepage`：`/api/state` 的每个包都带 https `homepage`；
- 既有 `TestToollistJSONHasHomepage` / `TestBuiltinHomepageCoverage` / `TestCatalogPageShowsHomepage` 继续覆盖其他入口。

## 验证

```
go test ./internal/gui/        通过
make verify                    全绿
截图（demo manifest）           行内 ↗ 与状态 pill 对齐
```

## 说明

搜索视图的结果来自 Homebrew/npm/GitHub 实时查询，不属于内置清单，暂不注入官网；
点开后仍可看到包管理器信息。若以后要加，应标注为"包页面"而不是"官网"。
