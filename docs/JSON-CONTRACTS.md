# JSON 输出契约

> 所有 `--format json` 输出都**只有 JSON**（无日志、无颜色），失败走 stderr + 退出码。
> 本文件与 `internal/cli/json_contract_test.go` 同步；改形状必须同时改测试。

## 退出码约定

| 码 | 含义 |
|---|---|
| 0 | 成功（或有内容问题但未加 `--strict`） |
| 1 | 内容问题（清单有错、标识不可用） |
| 2 | 核验未完成（网络/限流，不代表内容有问题） |

各命令的细节：

- **`toollist verify`**：**默认即使有问题也返回 0**（它是一份报告）；加 `--strict` 才以 1 退出。
  CI 闸门必须写 `verify --all --strict`。
- **`toollist lint`**：只有 `level: "error"` 触发 1；仅 warn 时返回 0。
- **`toollist tokens`**：内容问题 1；网络/限流 2。
- **`sis update`**：查询失败（含限流）一律 1——它没有"未完成"这一态。

## 命令

### `sis toollist list --format json`

**裸数组**（没有外层包裹）：

```json
[{"id":"av","title":"音视频工作流的 Mac 软件清单","items":20,"equivalences":5,"playbooks":5}]
```

注意：CLI 按当前平台过滤；HTTP `GET /api/toollists` 返回的是
`{"toollists":[{"id","title","audience","items","equivalences","playbooks"}]}`（多 `audience` 字段）。
**两者形状不同是有意的**：CLI 只给当前平台，API 给前端渲染用。

### `sis toollist show <id> --format json`

完整清单对象：`id / title / audience / curator / updated / platform / standard / items / equivalences`。
条目的 `homepage` 是逐条核验过的官方站点（https）；`equivalences[].to.homepage` 同理。
空数组一律输出 `[]`，不会是 `null`。

### `sis toollist verify --all --format json`

```json
{"catalogs":[{"catalog":"av","problems":[]}]}
```

`problems[].where` + `msg`。**退出码：默认 0，加 `--strict` 才在有问题时返回 1。**

### `sis toollist lint --all --format json`

```json
{"issues":[{"catalog":"...","where":"...","level":"error|warn","msg":"..."}]}
```

### `sis toollist tokens --format json`

```json
{"brew":{"checked":252,"issues":[]},"winget":{"checked":52,"issues":[]}}
```

单平台（`--platform macos|windows`）只输出对应键。`issues[]` 含
`status`: `missing|disabled|deprecated|error|rate-limited`。

### `sis audit --format json`

```json
{"catalog_id":"essentials","catalog_title":"…","installed_count":234,
 "replaces":[],"adds":[{"name":"…","homepage":"https://…"}]}
```

`catalog_id` 是**示例值**：实际由 `-f` 传入的清单内容匹配到最接近的内置清单，可能与文件名不同。

### `sis doctor --format json`

```json
{"arch":"arm64","os":"darwin",
 "package_manager":{"name":"homebrew","ok":true},
 "installed":{"count":234,"ok":true},
 "llm":{"configured":false,"model":""},
 "toollists":{"aging":0,"fresh":299,"items":299,"lists":13,"ok":true,"stale":0}}
```

### `sis search <q> --format json`

```json
{"query":"git","total":60,"hits":[{"name":"git","installed":true}]}
```

### `sis preset list --format json`

```json
{"presets":["AI与智能体","编程开发"]}
```

### `sis update --format json`

```json
{"current":"0.5.0","latest":"v0.4.0","has_update":false,"url":"…","published":"…","notes":"…"}
```


### `GET /api/toollist?toollist=<id>`（GUI 用，不是 CLI）

返回完整清单对象，**每条的 `items[]` 与 `equivalences[].to` 都多一个 `install_id`**，
由服务端按当前平台算好：Windows 优先 `winget`，其余优先 `brew`。

```json
{"items":[{"name":"…","brew":"kdenlive","install_id":"kdenlive"}],
 "equivalences":[{"to":{"name":"Kdenlive","brew":"kdenlive","install_id":"kdenlive"}}]}
```

约定：

- 该字段**只出现在这个 HTTP 接口**；`sis toollist show --format json` 与 YAML 导出都不含，
  避免把"平台相关"的值写进可分享的清单文件；
- 前端保存安装清单时直接用它，不再自己判断 `brew`/`winget`；
- 条目与平替目标的 `kind`（`formula` | `cask`）会原样出现在 JSON 里；未声明则省略
  （`sis toollist show --format json` 同样如此，不只这个 HTTP 接口）。


### `GET /api/health`（GUI 自检页用，不是 CLI）

```json
{"goos":"darwin","goarch":"arm64",
 "package_manager":{"name":"homebrew","ok":true},
 "installed":{"ok":true,"count":231},
 "toollists":[{"id":"av","title":"…","total":25,"fresh":25,"aging":0,"stale":0}],
 "toollists_total":{"lists":12,"items":299,"apps":252,"equivalences":47,
                    "fresh":299,"stale":0},
 "llm":{"configured":false,"model":""}}
```

约定：**`items = apps + equivalences`**（`items` 是条目与平替的总量，界面上拆开显示，
避免把 252 条软件读成 299 个）。字段只增不改。

## 稳定性（有测试保证）

`internal/cli/json_golden_test.go` 对 7 条命令做**黄金快照**：只比对"字段树 + 类型"，不比对具体值。

- 数组取**所有元素的键并集**，所以清单增删条目、调整顺序不会误报；
- **删字段、改字段名、改类型会立刻失败**（含 `audit` 的 `adds[]`/`replaces[]` 元素字段）；
- `doctor` 的子对象键已固定（取不到值也输出 `error: ""` 与零值），换机器不变形；
- `UPDATE_GOLDEN=1` 在 `CI` / `GITHUB_ACTIONS` 下**拒绝执行**；CI 另跑
  `git status --porcelain internal/cli/testdata/json`，改动或新增都算失败；
- 覆盖：`toollist list/show/verify/lint`、`audit`、`doctor`、`preset list`；
- 空数组的元素形状由单测 `TestShapeMatchEmptyArrays` 兜底（快照侧无法表达）。

**空数组是通配的**：空数组记作 `"[]"`，比对时**任一侧为空都视为"元素形状未知"并放行**。
这是为了兼容 CI runner（没有已装软件、没有包管理器，数组天然为空）；
代价是"元素类型"在空数组上无法校验（`preset list` 的 `presets` 就是永久盲区）。
非空数组仍取所有元素的键并集，元素字段改名/改类型会失败。

**空数组一定是 `[]`，不会是 `null`**：仓库里只有 `audit` 的 `unmatched_sample` 曾因 `omitempty`
+ nil slice 输出 `null`，已修并由 `TestRunEmptyEnvironmentArrays` 锁住。

**平台快照**：Windows 的清单多 `winget` 字段，快照按平台分文件（`*.windows.json`）。
Windows 快照尚未提供——在 Windows 上跑测试会**显式 skip 并提示原因**（需要 Windows 机器生成），不会让开发者撞红。

**`doctor` 的键已固定**：`package_manager` / `installed` / `toollists` 即使取不到值也输出
`error: ""` 与零值，所以换机器不会改变形状。

改了字段之后：

```bash
UPDATE_GOLDEN=1 go test ./internal/cli/ -run TestJSONGolden
# 然后同步本文件，并在 CHANGELOG 说明是新增还是破坏性变更
```

未覆盖：`search`、`update`、`toollist tokens`（需要网络，不适合做快照）；它们靠形状测试与人工核对。

## 版本规则

- 字段**只增不改**；删字段或改类型视为破坏性变更，需要主版本号。
- 新增可选字段时调用方可忽略。
- 本文件与测试是契约的唯一来源；`CLI_USAGE.md` 只写用法，不重复字段表。
