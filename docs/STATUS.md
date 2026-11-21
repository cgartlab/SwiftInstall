# 项目状态（唯一口径）

> 最后核对：2026-11-21 · 分支 `feat/p1-content` · 当前版本 **0.5.0**（已满足本地前置检查，只差推 tag）
> 规则：**"完成"必须能指向证据；"未验证"必须写清缺什么条件。** 不把"代码写完"说成"功能可用"。

## 一、总表

| 线 | 状态 | 证据 | 缺什么 |
|---|---|---|---|
| P0 地基（CLI / 引擎 / 后端） | ✅ 完成 | `go test ./...` 含测试的 14 个包全绿（共 17 个包）；`regression.sh` PASS=28 | — |
| P1 内容可信化 | ✅ 完成 | macOS 12 份 / 252 条 + Windows 1 份 / 52 条（共 13 份）/ macOS 47 组平替 + Windows 8 组（共 55 组）；`verify --all --strict` 0 问题；`tokens` brew 253/253 真实核验（含平替目标）（支持 `kind: cask` 精确匹配，避免同名 formula 假绿灯）；winget 52 需 `GITHUB_TOKEN`（未认证时退出码 2，不冒充通过）；`lint` 0/0；抽样 10 组 Playbook 按官方文档核对并修正 8 处事实错误（Round 40）；304 条 + 55 组平替均有官网（覆盖测试 + `make links`，检查器同时扫平替）；分享海报 / 分享图 / 静态页都标「每条附官网」，导入清单降级为弱措辞 | — |
| P2 分发闭环（dmg / SHA256 / 更新 / 首启） | ⚠️ 代码完成，**端到端未验证** | `make dmg` 产出约 5.8 MB dmg；`verify-release.sh` 正负路径实测；`sis update` 真实查询通过；下载失败路径 15+ 条测试（中断清理 `.part`、校验和 404、非 https 重定向、歧义资产、ctx 取消等）；首启 `first_run` 在保存预设后正确落地；**干净环境演练**（`make rehearse`，2026-11-21）从新 clone 跑通 verify → simulate-release → preflight，站点过期现在会**阻塞** preflight | **需要一个含 dmg 的 release**（现有 v0.4.0 早于 dmg 流水线） |
| P2 自建 Homebrew tap | ⬜ 不做 | — | 分发改为 dmg + GitHub Releases（见 ROADMAP P2 表） |
| P2 发布说明 | ✅ 草稿就绪 | `docs/RELEASE-NOTES-0.5.0.md`（preflight 会检查存在） | 推 tag 时贴进 GitHub Release |
| P3 商业化（账号 / 云端 / 买断） | ⬜ 未开始 | — | 等 P2 收敛后排期 |
| P4 Windows | ⚠️ 内容完成，**真机未验证** | 52 条 + 52 个唯一 winget id；8 组迁移指导；`GOOS=windows` 编译通过 | **需要一台 Windows 机器/虚拟机**跑安装、卸载、GUI |
| P5 增长（公开清单页） | ⚠️ 产物完成，**未部署** | 32 个文件（13 页 + 索引 + 404 + sitemap + feed + robots + 14 张分享图）；`make site-og` 可复现；`scripts/check-site.py` 校验内部链接/sitemap/feed/分享图，已进门禁 | **需要决定部署方式**（Pages / Cloudflare） |
| 体验：i18n | ✅ 完成 | zh/en 各 279 键、键集一致；`?lang=en` 下无残留中文界面串 | 语言切换进设置项未做 |
| 体验：设计统一 | ✅ 完成 | 单一外壳 + 设计令牌；`web-*.png` 截图；浅色/深色各 15 对配色对比度 ≥ 4.5:1（`make verify` 门禁） | — |
| 体验：窄屏 / 键盘 / 暗色 | ✅ 完成 | ≤640px 断点（375 实测无横向溢出）；抽屉焦点循环、详情键盘焦点、`aria-current`/`aria-pressed`；主题三态（跟随系统/浅色/深色）持久化，首屏无闪白；暗色下分享海报仍为白底 | 屏幕阅读器实机验证未做 |

## 二、明确"未验证"的清单

这些不是 bug，是**没有被证据覆盖**的部分，不要当成已完成：

1. **macOS 真实安装/卸载**：从未在真实机器上执行过 `brew install/uninstall`——仓库里的测试全部走只读或 dry-run，或注入的假 `execPath`。
2. **dmg 下载→校验→落盘**：`sis update --download` 只在本地假 release 上验证过；真实 GitHub release 还没有 dmg。
3. **发布流水线的 dmg 任务**：`release.yml` 的 `macos-app` 与 `verify` job 未在 GitHub 上真实跑过。
4. **Windows 一切运行时行为**：`winget install`、已装扫描、GUI、WebView2、原生窗口。
5. **迁移指导的可执行性**：47 + 8 组 playbook 全部按官方文档写，没有一组在真机上按步骤走通过。
6. **`cgartlab.com/catalog` 部署**：产物在仓库里，线上还没有。
7. **英文界面**：键表齐全，但没有母语者校对，也没有在英文系统上实际使用过。

## 三、怎么复现验证

```bash
# 一键：build / vet / test -race / regression / toollist verify / lint / docs / i18n
make verify

# 发布前置（干净环境）：verify → simulate-release → preflight 七项
make rehearse

# 官网可达性（0 死链；超时记为未核实，退出码 2）
make links

# 结构 + 内容质量 + 安装标识
go run ./cmd/sis toollist verify --all --strict
go run ./cmd/sis toollist lint --all
GITHUB_TOKEN=$(gh auth token) go run ./cmd/sis toollist tokens

# 工程门禁
go build ./... && go vet ./... && go test -race ./...
bash scripts/regression.sh

# 产物
make dmg                        # .app + dmg
./scripts/verify-release.sh v0.4.0   # 历史版本，会明确报"缺 dmg"（早于 dmg 流水线）
./scripts/preflight-release.sh 0.5.0 # 发布前 7 项本地检查
make site-og CHROME=/path/to/chrome  # 静态站 + 分享图
```

## 四、更新规则

- 每轮结束前更新本文件；状态变化必须同时更新证据命令。
- 新增"完成"项时，必须在 `docs/rounds/` 有对应记录。
- 阻塞项必须写清"缺什么条件"，不写"待定"。
