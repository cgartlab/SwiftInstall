# SwiftInstall

<p align="center">
  <b>macOS 与 Windows 的批量软件安装工具</b><br>
  <sub>一条命令装好一整台新机器 — macOS 用 Homebrew，Windows 用 winget</sub>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows-blue?style=flat-square" alt="Platform">
  <img src="https://img.shields.io/badge/backend-Homebrew%20%7C%20winget-orange?style=flat-square" alt="Backend">
  <img src="https://img.shields.io/badge/license-GPL--3.0-green?style=flat-square" alt="License">
  <img src="https://img.shields.io/badge/language-Go-00ADD8?style=flat-square" alt="Language">
</p>

---

## 目录

- [项目概述](#项目概述)
- [核心特性](#核心特性)
- [快速开始](#快速开始)
  - [环境要求](#环境要求)
  - [一键安装](#一键安装)
  - [手动安装](#手动安装)
- [使用指南](#使用指南)
  - [命令总览](#命令总览)
  - [gui — 图形界面](#gui--图形界面)
  - [tui — 交互式终端界面](#tui--交互式终端界面)
  - [install — 批量安装](#install--批量安装)
  - [uninstall — 批量卸载](#uninstall--批量卸载)
  - [list — 查看软件清单](#list--查看软件清单)
  - [status — 检查安装状态](#status--检查安装状态)
  - [version — 版本信息](#version--版本信息)
- [Homebrew 后端与 formula / cask](#homebrew-后端与-formula--cask)
- [Manifest 文件格式](#manifest-文件格式)
- [项目结构](#项目结构)
- [贡献指南](#贡献指南)
- [许可证](#许可证)

---

## 项目概述

**SwiftInstall** 是一个开源的批量软件安装工具。核心是一个现代化的 Go CLI —— `sis`，按清单文件把新系统所需的软件一次装好。

> **第一次用？** 把它想成一份「软件清单」：我们只收免费或开源、免费版就够用的工具，并告诉你每款适不适合你——帮你把新电脑一次配好，不装用不上的收费软件。

- **macOS** 是一等公民：基于 [Homebrew](https://brew.sh/)，同时支持 **formula** 与 **cask**（GUI 应用）。
- **Windows** 继续支持：基于原生 `winget`。
- 后端按操作系统**自动选择**，同一份清单在两端都能用（包 ID 各自适配）。
- 竞争定位与差异化（我们赢在哪、还差在哪）：[docs/POSITIONING.md](docs/POSITIONING.md)
- 交互体验与样式设计方案（含平替滑卡原型）：[docs/INTERACTION-DESIGN.md](docs/INTERACTION-DESIGN.md)
- 设计系统（token + 组件规范 + 无障碍门槛）：[docs/DESIGN-SYSTEM.md](docs/DESIGN-SYSTEM.md)
- 发布就绪清单（版本/回归/发布步骤）：[docs/RELEASE-CHECKLIST.md](docs/RELEASE-CHECKLIST.md)
- 增长与获客（GTM：渠道矩阵/发布清单/漏斗）：[docs/GTM.md](docs/GTM.md)

设计上追求**简单、克制、可预期**：一个二进制、一份清单、几条命令，没有配置文件，没有隐藏状态。

---

## 核心特性

| 特性 | 说明 |
|------|------|
| **macOS 完整支持** | Homebrew 后端，formula 与 cask 双通道 |
| **Windows 支持** | 原生 `winget` 后端，覆盖安装 / 卸载 / 查询 |
| **后端自动选择** | 按操作系统自动选用 Homebrew 或 winget，无需手动切换 |
| **桌面窗口 (`sis app`)** | 在自己的窗口里可视化浏览、勾选并一键安装/卸载，实时状态与进度。窗口用系统自带的 WebView2 渲染，不额外打包浏览器。**目前只有 Windows 版带窗口**；macOS / Linux 上 `sis app` 会在浏览器里打开同一套界面 |
| **浏览器界面 (`sis web`)** | 同一套界面的浏览器版本，适合 WSL、服务器或局域网预览 |
| **交互式 TUI** | `sis tui` 在终端内提供可视化的清单浏览与安装界面 |
| **环境体检 (`sis audit`)** | 扫描已装软件，按可核验维度给出评价，并指出可替换为免费/开源平替的项（只给建议，不自动安装/卸载） |
| **软件清单 (`sis toollist`)** | 新手/设计/开发/创作者/隐私 5 份 macOS 清单 + Windows 新手清单（共 6 份），只收免费或开源、免费版够用；按系统自动呈现、可导出分享/导入加载 |
| **迁移指导 (`sis guide`)** | 从付费软件换到免费/开源平替的分步手册，带版本日期与来源（只读不代办） |
| **AI 补全 (`sis explain` / GUI)** | 对清单外的软件用 LLM 给出简介与免费平替建议（可选，需配置 LLM） |
| **自检 (`sis doctor`)** | 一键检查包管理器、已装扫描、清单新鲜度、LLM 配置 |
| **批量安装 / 卸载** | 遍历清单逐条执行，单个失败不中断整批 |
| **多格式输出** | `table` / `json` / `silent`，适配脚本与人读 |
| **去重与跳过** | 自动去重重复包，可跳过已安装软件 |
| **重试机制** | 失败自动重试，可配置次数与间隔 |
| **镜像加速** | 安装脚本与下载支持 `SIS_MIRROR` 镜像 |
| **零配置** | 纯 flag 驱动，无配置文件、无持久化 |

---

## 快速开始

### 环境要求

#### macOS

- **操作系统**：macOS 11 (Big Sur) 或更高版本
- **依赖工具**：[Homebrew](https://brew.sh/)
- 未安装 Homebrew？执行 `sis install` 时会提示；也可先用官方脚本安装：

  ```sh
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
  ```

#### Windows

- **操作系统**：Windows 10 1809+ / Windows 11
- **依赖工具**：[Windows Package Manager (winget)](https://learn.microsoft.com/zh-cn/windows/package-manager/winget/)（Windows 11 已预装）

---

### 一键安装

#### macOS

```sh
curl -fsSL https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.sh | sh
```

中国大陆网络可加镜像加速（任选其一）：

```sh
# 通过 ghproxy 镜像
SIS_MIRROR=https://ghproxy.com sh -c "$(curl -fsSL https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.sh)"

# 指定版本安装
SIS_VERSION=v0.2.3 sh -c "$(curl -fsSL https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.sh)"
```

安装脚本会自动检测 Apple Silicon / Intel 架构，下载对应的 `sis-darwin-<arch>`，安装到 `/usr/local/bin`（不可写时回退到 `~/bin`），并验证 `sis version`。

#### Windows（PowerShell）

```powershell
irm https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.ps1 | iex
```

中国大陆用户可设置镜像：

```powershell
$env:SIS_MIRROR='ghproxy.com'; irm https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.ps1 | iex
```

---

### 手动安装

#### 方式一：下载预编译二进制

从 [Releases](https://github.com/cgartlab/SwiftInstall/releases) 下载对应平台的文件，放入 `PATH`：

| 平台 | 文件 |
|------|------|
| macOS (Apple Silicon) | `sis-darwin-arm64` |
| macOS (Intel) | `sis-darwin-amd64` |
| Windows | `sis-windows-amd64.exe` |
| Linux | `sis-linux-amd64`（暂无可用的包后端，仅供构建/试用） |

#### 方式二：从源码编译

```bash
git clone https://github.com/cgartlab/SwiftInstall.git
cd SwiftInstall
go build -ldflags "-X main.Version=$(cat VERSION)" -o sis ./cmd/sis/
```

#### 方式三：传统脚本（遗留方案）

项目仍保留原始脚本，适用于不想安装 CLI 的场景：

- **macOS**：`macOS/install_packages.sh`（读取同目录 `packages.txt`）
- **Windows**：`Windows/software_install.bat`（读取同目录 `software_list.txt`）

两个脚本同时接受 YAML 清单与纯 TXT 列表。

---

## 使用指南

### 命令总览

```text
sis app        桌面窗口（原生窗口，不是浏览器标签页）
sis web        在浏览器中打开图形界面（本机回环地址）
sis gui        图形界面（有桌面窗口则开窗口，否则开浏览器）
sis tui        交互式终端界面（浏览清单、选择并安装）
sis preset     保存 / 列出 / 切换 / 删除软件清单预设
sis search     在软件仓库中搜索（winget / Homebrew）
sis audit      体检已装软件：可核验评价 + 免费/开源平替建议（--toollist 选内置软件清单）
sis guide      查看迁移指导（从软件换到免费/开源平替的步骤，只读）
sis toollist    查看 / 导出软件清单（导出 YAML 分享，别人可 sis audit --catalog 加载）
sis explain    用 AI 简介某软件并找免费/开源平替（需 sis llm set 配置）
sis doctor     自检：包管理器 / 已装扫描 / 软件清单新鲜度 / LLM 配置 / 运行日志
sis install    按清单批量安装（先给计划，确认后执行）
sis uninstall  按清单批量卸载（需输入「卸载」确认）
sis list       查看清单中的软件
sis status     检查各软件的安装状态
sis residue    查找已卸载软件留下的目录（默认只报告，--purge 可删）
sis logs       查看运行日志；--bundle 打包一份用于反馈
sis shortcut    创建开始菜单与桌面快捷方式
sis protocol   注册 sis:// 链接协议（网页一键导入清单）
sis update     检查并升级 sis 自身（--check 只看不改）
sis version    显示版本信息
```

全局选项：

```text
-f, --file string   清单文件路径（默认自动查找 sis.yaml / sis.yml / software_list.txt / packages.txt）
    --format string 输出格式：table, json, silent（默认 table）
    --no-color      禁用彩色输出
-v, --verbose       在终端显示详细日志（同时写入日志文件）
```

---

### app / web — 图形界面（桌面窗口与浏览器）

```bash
sis app                        # 打开桌面窗口：自己的窗口，没有地址栏、不占浏览器标签
sis web                        # 在浏览器中打开（仅本机 127.0.0.1）
sis web --no-open              # 只启动服务，不自动开浏览器
sis web -f macOS/packages.txt
sis web --lan --port 8787      # 局域网预览：同网段设备可浏览（只读；要远程写入加 --lan-write）
sis gui                        # 二选一：有桌面窗口就开窗口，否则开浏览器
```

**桌面窗口**（`sis app`）是这个产品自己的窗口：有标题栏、任务栏、Alt-Tab，没有地址栏。它不打包浏览器，而是用操作系统已有的内核渲染——Windows 上的 WebView2、macOS 上的 WKWebView——所以体积只比命令行版大几 MB，而不是像 Electron 那样大一百多 MB。双击启动时附带的控制台窗口会自动隐藏；从终端启动则保留，终端输出照常。

> **目前只有 Windows 版带桌面窗口。** macOS 上 Wails 的平台层需要 cgo，`-tags gui` 交叉编译编不过，所以发行矩阵里没有 macOS 桌面产物；在 macOS 上 `sis app` / `sis gui` 会退回浏览器，打开的是完全同一套界面和接口。补 macOS 窗口要单独立项（cgo + macOS runner + 图标格式改造）。

**浏览器模式**（`sis web`）服务同一套页面，适合 WSL、服务器，或想在另一台设备上预览时使用。`--lan` 会把监听地址从 `127.0.0.1` 改为 `0.0.0.0`，并在启动时打印本机所有可访问的 URL（含局域网 IP）。局域网访问**默认只读**：别的设备能浏览，但不能发起安装或卸载——这个接口没有身份校验，开放写入等于把整台机器的安装权限交给整个网段。确实需要远程写入时加 `--lan-write`，并且只在完全可信的网络里用。

两种模式共用**同一个 `http.Handler`**（`internal/gui.NewHandler`），页面、接口、行为完全一致，不会出现"桌面版和网页版功能不同步"。

![桌面窗口](docs/screenshots/desktop-window.png)

界面资源（HTML/CSS/JS）通过 `go:embed` 内嵌在二进制里，运行时不依赖外部文件；发布构建可以把它们打成 zip 进一步压缩体积。状态探测对 Homebrew 走一次性批量查询，数十个包也能秒级完成。技术栈为零依赖的原生 Web（无前端框架）。

![SwiftInstall 图形界面](docs/screenshots/gui-main.png)

![安装进度](docs/screenshots/gui-progress.png)

---

### tui — 交互式终端界面

```bash
sis tui
```

打开终端交互界面，直接浏览清单、勾选软件并执行安装，适合纯终端环境或 SSH 场景。基于 [Bubble Tea](https://github.com/charmbracelet/bubbletea) 构建。

---

### search — 搜索当前后端的软件仓库

```bash
sis search figma            # 搜索全部 formula / cask（macOS / Homebrew）
sis search python --format json
```

在当前后端的软件仓库中搜索。**macOS** 上走 Homebrew：在全仓库（所有 tap 的 formula 与 cask）中搜索，结果标注频道与是否已安装；GUI 里点顶部「搜索」按钮可在浏览器中实时搜索，结果可一键加入清单再安装。**Windows** 上 winget 后端暂未实现仓库搜索，`sis search` 会提示「当前后端 (winget) 不支持仓库搜索」。

---

## 预设（Presets）：按你的习惯保存软件清单

可以把当前软件清单（含搜索添加的包）保存成**预设**，随时切换加载。预设是普通的 manifest YAML，存在系统配置目录（macOS: `~/Library/Application Support/sis/presets`），方便备份与同步。

![预设与搜索](docs/screenshots/gui-presets.png)

**GUI**：顶部预设栏可「加载 / 另存为 / 删除」预设；切换后界面立即换成该预设的软件列表。

**CLI**：

```bash
sis preset save work -f macOS/packages.txt   # 把某清单另存为预设 work
sis preset list                               # 列出预设
sis preset show work                          # 查看预设内容
sis preset delete work                        # 删除预设

# 用预设直接安装 / 查看 / 启动界面（--preset / -p）
sis install --preset work
sis list --preset work
sis gui --preset work
```

---

### install — 批量安装

```bash
# 使用默认清单（自动查找 sis.yaml / sis.yml / software_list.txt / packages.txt）
sis install

# 指定清单文件
sis install -f packages.txt

# 仅预览，不实际安装
sis install --dry-run

# 跳过已安装软件
sis install --skip-existing

# 使用代理
sis install --proxy http://127.0.0.1:10809

# 失败重试 3 次，间隔 5 秒
sis install --retry 3 --retry-delay 5
```

安装前先给计划，确认后才动手；过程中逐条输出进度，最后汇总并复核：

```text
  安装计划 · packages.txt
  ────────────────────────────────────────────────────────
   将安装 3 项    跳过·已装 1 项    共 4 项

    #  软件                    动作
    1  git                     安装
    2  python@3.12             安装
    3  visual-studio-code      跳过·已装
    4  figma                   安装

  按计划安装 3 个软件？ [Y/n]

  正在安装
  [1/3] ✓ git  dev
            ↳ Downloading 47% of 210 MB
  [2/3] ✓ python@3.12  dev
  [3/3] ✗ figma  design — 找不到与输入条件匹配的程序包（退出码 894）

  ────────────────────────────────────────────────────────
   共 3 项 · 成功 2 · 失败 1 · 用时 38.1 秒

   失败明细
     ✗ figma — 找不到与输入条件匹配的程序包（退出码 894）

   用 `sis logs` 查看完整日志。
  复核：2 项确认已安装。
```

要点：

| 行为 | 说明 |
|---|---|
| 先计划后执行 | `--dry-run` 只出计划；交互时询问确认；`--yes` 供脚本跳过 |
| 单个失败不中断 | 最后汇总，并把失败项单独列出 |
| 只重试失败 | 有失败时询问「只重试这 N 项」，不必整批重来 |
| 需重启单列 | 包管理器返回「需要重启」不算失败，汇总里单列一段 |
| 装完复核 | 重新读一次已装列表，报出「报告成功但查不到」的项 |
| `optional: true` | 标记为可选的包失败时计入跳过，不影响退出码 |

---

### uninstall — 批量卸载

```bash
# 交互式：会先给计划，然后要求输入「卸载」二字确认
sis uninstall -f packages.txt

# 脚本里用 --yes 跳过询问
sis uninstall -f packages.txt --yes

# 只看计划
sis uninstall -f packages.txt --dry-run
```

  > 卸载不可撤销，所以确认不是回车而是一个词。非交互环境（管道、CI）且没有 `--yes` 时会**直接拒绝并以退出码 2 结束**，避免无人值守机器被误删。
> 个人文件与配置默认保留；已卸载软件留下的目录可用 `sis residue` 查看。

---

### residue — 残留检查（默认只报告，--purge 可删）

```bash
sis residue                      # 清单里已卸载的软件，数据目录还在不在
sis residue --all                # 清单里所有软件的目录占用
sis residue --format json        # 机器可读：路径、字节数
sis residue --purge              # 确认后删除这些目录（需输入「删除残留」）
```

按目录名匹配出可能属于该软件的路径与占用大小，并明确标注「可能属于别的软件」。**默认不动任何文件**：匹配依据只有名字，同名目录可能属于另一个软件。

要真的删，加 `--purge`，并且要输入「删除残留」四个字确认。删除范围被限制在本次扫描的目录内部：扫描根目录本身、路径里带上级引用、以及桌面/文档/下载这类受保护目录一律拒绝；非交互环境（没有人能确认）不动手。

---

### logs — 运行日志

```bash
sis logs                 # 最近 30 行 + 文件位置
sis logs --tail 200      # 看更多
sis logs --path          # 只要路径
sis logs --bundle        # 打包日志 + 环境信息，便于反馈
```

日志分级写入、按大小轮转、每次运行一个 run id；凭据在写入时就已脱敏。写入失败不影响任何功能。`sis doctor` 会显示本次运行的错误数与日志位置。

### list — 查看软件清单

```bash
# 表格形式列出所有软件
sis list

# 指定清单
sis list -f packages.txt

# 按分类过滤
sis list --category dev

# JSON 输出
sis list --format json
```

示例输出：

```text
Packages from packages.txt

  dev
    git
    python@3.12

  design
    figma (optional)

  Total: 3 packages
```

---

### status — 检查安装状态

```bash
sis status
sis status -f packages.txt
```

示例输出：

```text
Checking status of 3 packages from packages.txt

  [1/3] ✓ git
  [2/3] ✓ python@3.12
  [3/3] ✗ figma

  2 installed, 1 missing
```

---

### version — 版本信息

```bash
sis version
```

示例输出：

```text
sis 0.2.3 (a1b2c3d, 2026-11-03)
```

---

## 退出码（脚本集成）

`sis` 的退出码是脚本和它之间的契约。写自动化时按码判断，不要去解析中文输出——那些文案随时会改。

| 退出码 | 含义 | 典型场景 | 脚本该怎么办 |
|---|---|---|---|
| `0` | 成功 | 全部装好 / 全部卸载 / 查询有结果 | 继续 |
| `1` | 失败（未归类） | 安装过程中出现未预期的错误 | 看 `sis logs`，可重试 |
| `2` | 用法错误 | 参数拼错、`--format` 非法、清单格式不合法、参数个数不对、非交互环境缺少 `--yes` | **不要重试**，改命令 |
| `3` | 环境缺失 | 没找到清单文件、这台机器没有 winget / Homebrew | 装依赖或补文件，重试有意义 |
| `4` | 部分失败 | 批量里有成功的也有失败的 | 重试失败的项 |
| `5` | 全部失败 | 一项都没成功 | 通常是环境或权限问题，先修环境 |

例：

```bash
sis install -f software_list.txt --yes
case $? in
  0) echo "装好了" ;;
  2) echo "命令写错了，检查参数" ;;
  3) echo "没装 winget，或清单路径不对" ;;
  4) echo "部分失败，再跑一次会只重试失败的项" ;;
  5) echo "全部失败，先看 sis doctor" ;;
  *) echo "看 sis logs" ;;
esac
```

机器可读的版本信息：`sis version --format json`。

---

## Homebrew 后端与 formula / cask

macOS 上 `sis` 使用 Homebrew。Homebrew 有两类包，通过清单里的 `kind` 字段区分：

| `kind` | 说明 | 例子 |
|--------|------|------|
| `formula` | 命令行工具、语言、库 | `git`、`python@3.12`、`oh-my-posh` |
| `cask` | GUI 应用与字体（`.app` / 字体） | `visual-studio-code`、`figma`、`font-hack-nerd-font` |
| 留空 | 自动探测：先按 formula，找不到再按 cask | 大多数情况可直接留空 |

> GUI 应用与字体请显式标注 `kind: cask`，避免与同名 formula 混淆或探测失败。

macOS 示例清单见 [`macOS/packages.txt`](macOS/packages.txt)，其中使用真实的 Homebrew 小写 token，并为 GUI 应用标注 `kind: cask`。可直接：

```bash
sis install -f macOS/packages.txt
```

---

## Manifest 文件格式

`sis` 支持 **YAML** 与 **TXT** 两种清单，默认按以下顺序自动查找：

1. `sis.yaml`
2. `sis.yml`
3. `software_list.txt`
4. `packages.txt`

格式以**内容**为准：含 `packages:` 或 `settings:` 键即按 YAML 解析，否则按 TXT 列表解析（所以 YAML 内容可以叫 `.txt`）。重复包 ID 会自动去重。

### YAML 格式

```yaml
settings:
  proxy: http://127.0.0.1:7890   # HTTPS 代理（可选）
  skip_existing: true            # 跳过已安装软件
  retry_count: 2                 # 失败重试次数
  retry_delay: 3                 # 重试间隔（秒）

packages:
  - id: git
    category: Dev
  - id: python@3.12
    category: Dev
  - id: visual-studio-code
    category: Dev
    kind: cask                   # macOS GUI 应用
  - id: figma
    category: Design
    kind: cask
    optional: true               # 失败不计入 failed
```

包级字段：

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | 包 ID / Homebrew token（必填） |
| `category` | string | 分类，仅用于 `sis list` 分组展示 |
| `kind` | string | `formula` 或 `cask`；留空自动探测（仅 Homebrew 后端使用） |
| `optional` | bool | `true` 时安装失败不计入 `failed`，不影响退出码 |

### TXT 格式

兼容传统脚本，每行一个包 ID，`#` 开头的行为注释（可作分类标题）：

```text
# dev
git
python@3.12

# design
figma
```

---

## 项目结构

```text
SwiftInstall/
├── cmd/sis/
│   └── main.go                     # CLI 入口（ldflags 注入版本）
├── internal/
│   ├── cli/                        # Cobra 命令
│   │   ├── root.go                 # 根命令与全局标志
│   │   ├── install.go / uninstall.go / list.go / status.go
│   │   ├── gui.go / tui.go         # 图形 / 终端界面
│   │   ├── audit.go                # 环境体检（sis audit）
│   │   ├── guide.go                # 迁移指导（sis guide）
│   │   ├── toollist.go             # 软件清单 list/show/export/verify
│   │   ├── explain.go              # AI 补全（sis explain）
│   │   ├── doctor.go               # 自检（sis doctor）
│   │   ├── preset.go / mirror.go / llm.go / search.go
│   │   └── helpers.go / version.go
│   ├── audit/                      # 已装扫描 + 名称归一 + 报告
│   ├── toollist/                   # 软件清单/平替/迁移指导 + builtin/*.yaml
│   ├── advice/                     # AI 补全 Explain（可注入 Chatter）
│   ├── llm/                        # OpenAI 兼容客户端 + 配置
│   ├── engine/                     # 批量安装/卸载编排（跳过、干跑、重试）
│   ├── manifest/                   # YAML/TXT 解析、去重、校验
│   ├── backend/                    # 后端接口 + 平台注册 + 实现（homebrew/winget/npm/github）
│   ├── gui/                        # 本地 Web GUI：HTTP + SSE API + 内嵌前端（index/audit/toollists）
│   ├── tui/                        # 终端界面（bubbletea/lipgloss）
│   ├── preset/ / mirror/           # 预设 / 国内镜像配置
│   └── ui/                         # terminal / json / silent 渲染器
├── Windows/                        # 遗留 .bat 安装器 + 清单示例
├── macOS/                          # 遗留 .sh 安装器 + 清单示例
├── install.sh                      # macOS 一键安装脚本
├── install.ps1                     # Windows 一键安装脚本
├── VERSION                         # 当前产品版本
├── README.md
├── LICENSE
└── AGENTS.md
```

---

## 贡献指南

欢迎提交 Issue 与 Pull Request。

1. Fork 本仓库。
2. 新建分支：`git checkout -b feature/YourFeature`。
3. 提交改动：`git commit -m 'Add some feature'`。
4. 推送：`git push origin feature/YourFeature`。
5. 新建 Pull Request。

### 提交规范

- 保持代码简洁，遵循 Go 官方规范。
- 修改 CLI 命令或清单字段时，同步更新 `README.md` 与 `docs/CLI_USAGE.md`。
- 新增功能请补充必要的测试与文档。
- 安全问题**不要开公开 issue**，走 [SECURITY.md](SECURITY.md) 里的私有渠道；
  那里也写清了这个程序的信任边界（含「发布产物目前没有代码签名」）。

---

## 许可证

本项目采用 [GNU General Public License v3.0](LICENSE)。

```text
SwiftInstall — Cross-platform batch software installer
Copyright (C) 2024 cgartlab

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
```

---

<p align="center">如果本项目对你有帮助，欢迎点亮 ⭐ Star 支持。</p>
