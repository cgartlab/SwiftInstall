# LESSONS — SwiftInstall

> 跨平台批量软件安装器：Go CLI `sis`（Cobra，flag-driven，无配置文件）逐步取代遗留 winget/brew 脚本；macOS（Homebrew，formula+cask）与 Windows（winget）双后端，按 OS 自动选择；release 矩阵发布 darwin/arm64·amd64、windows/amd64、linux/amd64。
> 本仓库从真实失误沉淀的「教训→规则」清单。**会话开始先全文阅读并遵循其中所有规则**；出现新失误按 §维护 追加。
> 权威依据：Anthropic Claude Code memory/best practices（<200 行、具体可验证、第二次犯同样错即写入）；社区 lessons.md 惯例（Boris Cherny，Anthropic）。
> 来源：本仓库 AGENTS.md 的 Gotchas + 已验证 fix 提交；预填为种子，后续由 Agent 在真实工作中增长。

## 维护
- **触发**：用户纠正 / Agent 自查到的失误 / 非显而易见的 gotcha。
- **格式**：`### <主题>` 下，每条 = 失误（具体场景）→ 规则（最小可执行指令），一行可验证。
- **只记项目特有、不可从代码推断的**；通用最佳实践不写；含糊措辞（"小心""注意"）删掉。
- **重复出现** → 升级进 `AGENTS.md` 硬规则；**月度审阅**裁剪过期项；目标 < 200 行。


### 内容与链接

- **不要用路径关键词否定官网**：我把 `ente.io/auth/` 当成"登录页"改成 `ente.io/`，结果指向了同厂商的
  另一个产品（Ente Photos）。规则：判断链接看**页面属于哪个产品**，`/auth`、`/download` 都可能是正确的
  产品页；改之前先打开看标题。
- **官网来源优先包管理器清单**：Homebrew `homepage` / winget `PackageUrl` 是人工维护的，
  比搜索结果可信；要用脚本全量比对，而不是抽样。


### 工具与命令

- **不要在双引号里写含反引号的 `python -c`**：`python3 -c "... \`id\` ..."` 会被 shell 先做命令替换，
  文档里写进了 `uid=501(...)`，而且不报错。规则：多行改动用 `python3 - <<'PY'`（引号 heredoc），
  或把脚本写进文件再执行。
- **文档改动后要回读**：这次是 `grep` 回读才发现内容被替换；只看命令退出码发现不了。

## 清单解析

- 失误：按扩展名判定 manifest 格式（`.txt` 清单其实是 YAML）→ 规则：格式由内容决定，`manifest.ParseManifest` 嗅探 `packages:`/`settings:` 键；不要"修正"改名而不同步遗留脚本期望（见 AGENTS.md「Gotchas」）
- 失误：遗留安装器只解析 TXT，读不到 YAML 清单 → 规则：遗留脚本必须保持格式无关，同时接受 `- id:` 行与纯 TXT 列表（commit d401bc7；见 AGENTS.md「Gotchas」）
- 失误：重复 id 被当成两个独立包 → 规则：解析时折叠重复 ID；改解析器必须过根目录 `test_manifest_*.yaml` 回归样本（commit 0550216）

## 架构边界

- 失误：重新引入 config/mirror/proxy/log 子命令 → 规则：已作为死重删除，`sis` 是纯 flag-driven，无配置文件无持久化；无具体需求不要复活（见 AGENTS.md「Architecture」）
- 失误：把 `bin/` 预编译二进制当源码保留 → 规则：`bin/` 已删除（无源可溯），`.gitignore` 覆盖 `*.exe`；不要重新提交二进制（见 AGENTS.md「Gotchas」）
- 失误：DESIGN_ISSUES.md / TEST_REPORT.md 声称有 preflight/admin 检测 → 规则：实际不存在，唯一环境检查是 `backend.Detect()` 选择包管理器（winget / brew）；两份文档视为历史（见 AGENTS.md「Gotchas」）
- 失误：给 sis 加配置文件 → 规则：flags 优先于 manifest 设置，优先于内置默认值（`cmd.Flags().Changed`），没有 config 文件（见 AGENTS.md「Config precedence」）
- 失误：list/status 忽略 `--no-color` 与 `--format silent` → 规则：所有命令都要尊重输出开关（commit ca07283）

## CI 与发布

- 失误：CI runner 名 / argus review label 写错 → 规则：核对 GitHub Actions 允许的 runner 名与 composite action label（commit 2887604、6425663）
- 失误：install.ps1 指向旧仓库名 → 规则：改名后同步 install 脚本的仓库 URL（commit 750126a）
- 失误：README / AGENTS.md / CLI_USAGE 与实际 CLI 脱节 → 规则：文档必须与真实 CLI 命令同步（commit cab23d7）
- 失误：CI 里 git 身份未配 + CRLF 损坏 → 规则：Actions 显式配 git identity 并处理行尾（commit 29683cf）
- 失误：构建产物与死配置文件入库 → 规则：清理 tracked 构建产物与死配置（commit d95abf3）
- 失误：假设 push 触发 CI 已覆盖 vet/测试 → 规则：`ci.yml` 在 `ubuntu-latest` 跑 `go build ./...` + `go vet ./...` + `go test ./...` + version/help 冒烟，`windows-latest` 只验证 winget 路径可编译；不要再写成 Windows-only（见 AGENTS.md「CI/CD」）
- 失误：默认 Go 模块代理 proxy.golang.org 在本环境超时导致 `go mod download` 卡死 → 规则：CI 与本地构建统一 `GOPROXY=https://goproxy.cn,direct`
- 失误：文档漏掉新命令 `tui` 或清单 `kind` 字段 → 规则：命令/清单字段变更时同步 README + `docs/CLI_USAGE.md`，必须包含 `sis tui` 与 `kind: formula|cask`
- 失误：跳过本地校验 → 规则：改 Go 代码后 `go build -o sis.exe ./cmd/sis/` + `go vet ./...` 双跑（见 AGENTS.md「Build」）

## macOS / Homebrew

- 失误：macOS 清单用显示名/大写 token（如 `Visual-Studio-Code`）导致 `brew` 找不到包 → 规则：`macOS/packages.txt` 必须用真实小写 Homebrew token（`git`、`python@3.12`、`font-hack-nerd-font`）
- 失误：GUI 应用按 formula 安装失败 → 规则：GUI 应用在清单标 `kind: cask`；`kind` 留空时后端按 formula 优先、再 cask 自动探测
- 失误：发布只产出 Windows amd64 → 规则：release 矩阵覆盖 darwin/arm64、darwin/amd64、windows/amd64、linux/amd64，产物命名 `sis-<os>-<arch>[.exe]`，并校验 `sis version` 含 tag

## GUI / 测试

- 失误：给只读 handler 批量加 GET 守卫时误伤了 `/api/preset`（它支持 POST 保存预设），且只跑了单测没跑全量，导致回归入库 → 规则：改 HTTP 方法校验前先确认该 handler 是否 GET+POST；提交前必须跑 `go test ./...`（不仅目标用例）。
- 失误：`/api/toollist/export` 用清单 id 直接拼 `Content-Disposition` 文件名 → 规则：输出文件名统一走 `safeFilename()` 净化（防头注入/路径字符）。

## 内容核验（2026-11 起）

- 失误：单次 `gh api` 探测失败（限流/瞬时错误）就断言 "winget id 不存在"，把 `JAMSoftware.TreeSize.Free`、`Balena.Etcher` 写进"证伪"表 → 规则：**一次探测失败不等于不存在**。写"证伪/404"前必须换一种方式或隔一段时间复现一次；否则只能写"未确认"。
- 失误：把"我删掉了自己新加的重复条目"叙述成"与清单里已有的 X 重复"，其中 X 是猜的名字 → 规则：过程记录只写能当场复现的事实（同 id 出现次数、删了哪几行），**不补全自己没看到的名称**。
- 失误：verify 只校验格式，`davinci-resolve` / `obs-studio` / `darktable` 这类"token 真实但装不了"一路绿灯 → 规则：内容条目必须跑 `sis toollist tokens`（brew + winget），格式 0 问题不代表能装。
