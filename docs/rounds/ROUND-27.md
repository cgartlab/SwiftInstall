# Round 27 · 每条软件都有可核验的官方网站

> 日期：2026-11-21

## 为什么

用户最怕的不是装错软件，而是**点错链接装到盗版**。清单里的 `sources` 只用于核验，
界面上并没有一个明确的"官网"入口——用户只能自己去搜，搜到的第一条未必是官方。

## 数据

| 项 | 数量 | 来源 |
|---|---|---|
| macOS 条目 | 252 | Homebrew API 的 `homepage` 字段（cask 优先，回退 formula） |
| Windows 条目 | 52 | `microsoft/winget-pkgs` 最新版本 manifest 的 `PackageUrl` |
| 平替目标 | 55 | 同一套映射；tap 里的 Cask 读取其 `homepage` |

两条 manifest 没有 `PackageUrl`（Blender、AutoHotkey），按官方站点人工补齐；
`ente.io/auth/` 这类登录页已改为官网根域。

## 规则（写进校验器）

- 必填 `homepage`，必须 `https`，不能带用户名/密码；
- 禁止第三方下载站：MacUpdate、Softpedia、FileHippo、Uptodown、CNET、MajorGeeks、
  PortableApps、APKPure 等；
- 内置清单由 `TestBuiltinHomepageCoverage` 强制覆盖；用户导入的清单不强制（不阻塞导入）。

## 界面

- **GUI 详情面板**：显示「官网 + 域名」，链接 `target="_blank" rel="noopener noreferrer"`；
  官网来自清单本身，离线可用；`/api/info` 也会优先返回清单值，而不是包管理器的 homepage。
- **静态清单页**：每条软件与每个平替下都有「官网 · 域名」链接。

## 顺手修的 i18n 泄漏

英文模式截图发现两处中文残留：

- 详情列的 `aria-label` 写死「详情」，英文读屏会念中文 → 加 `detail.label` 键；
- 底部状态栏的「首次启动 · 环境体检」由服务端下发中文串 → 改为 `first_run: true`，
  前端用 `status.firstRun` 渲染（zh「首次启动 · 环境体检」/ en "First run · checkup"）。

实测 `?lang=en` 下 DOM 中已无该中文串。

## 链接健康度

新增 `scripts/check-homepages.py`（`make links`）：

```
检查 198 个官网（去重后）
可达 176 · 封爬虫 3 · 死链 0 · 未核实 21（网络超时，不算内容问题）· 可疑 0
```

判定原则：**超时不等于死链**——重试后仍失败记为"未核实"，只有 404/410 或跳转到
第三方下载站才算失败。新增每周 CI `links.yml`，失败只针对真实死链。

## 验证

```
go test ./internal/toollist ./internal/site ./internal/gui   通过
make verify                                                  全绿
make site-og                                                 页面含「官网 · 域名」
```

## QA 第二十八轮抽检

QA 独立解析 YAML 复核：**359/359 全部有官网、全 https、无凭据**；随机 15 条 + 定向 15 条
实际打开页面标题，全部落在本软件官方页；8 条与 Homebrew API 原文逐字一致。

它列出的三条"收尾项"已修：

| 原链接 | 问题 | 改为 |
|---|---|---|
| `element.io/get-started` | 指向注册流程 | `element.io/`（官网首页） |
| `docs.microsoft.com/windows/terminal` | 已迁移到 learn，旧地址 | `github.com/microsoft/terminal`（官方仓库） |
| `microsoft.com/PowerShell` | 301 到 docs | `github.com/PowerShell/PowerShell` |

三条新链接均实测 HTTP 200。

### 我自己改错的一处

我把 `ente.io/auth/` 当成"登录页"改成 `ente.io/`，结果指向了同厂商的 **Ente Photos**，
而 Ente Auth 的正确页面就是 `ente.io/auth/`（Homebrew 原值，页面标题已确认）。
已改回，并把教训写进 `LESSONS.md`：**判断链接看页面属于哪个产品，不看路径关键词**。

覆盖测试也改为直接枚举内嵌清单文件，未来新增 platform 取值不会静默跳过。

## 仍未验证

- 逆链：官网是否真的"官方"由 Homebrew/winget 清单背书，仍需人工抽检；
- 官网是否会随时间改版/转卖，靠每周 CI 与人工复核。
