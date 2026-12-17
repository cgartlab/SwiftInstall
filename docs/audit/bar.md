# 商用验收标准：SwiftInstall 要打磨到什么程度才敢收钱

> **查证时间：2026-12-16（「截至 2026-12 查证」）**
> 价格、政策、平台行为都会变。凡标注「时间敏感」的段落，读之前请重新核对来源页。
>
> 证据等级标注：
> - **［官方］** 厂商/标准组织的一手文档（Microsoft Learn、Apple Developer/Support、W3C、OWASP、项目官方 docs）。
> - **［社区］** 厂商博客、CA 市场页、GitHub issue、行业开发者文章。方向可信，细节可能滞后。
> - **［推断］** 由已证实的机制推导出的结论，没有逐字文档支撑。**这类结论在决策前必须实测。**
> - **［查不到］** 明确写出来，不编。

---

## 一、结论：可商用的最小门槛

### 硬阻塞（不做就不能叫商用，做了才谈得上「卖」）

| # | 要求 | 一句话 | 谁负责 |
|---|------|--------|--------|
| 1 | Windows 产物有 Authenticode 签名 | 不签名的 exe 每次下载都会被 SmartScreen 拦一次「未知发布者」，企业策略会直接禁止运行 | 证书（需企业主体）+ 账号 |
| 2 | macOS `.app` 走 Developer ID 签名 + 公证 | 未签名未公证的 app 在默认 Gatekeeper 下**根本打不开**，用户得自己去系统设置里放行 | 证书/账号（Apple Developer Program） |
| 3 | 删掉或加固 `sis web --lan` | 现在 `--lan` 把装卸接口暴露到整个局域网且**无任何鉴权**，同网段任何人都能让那台机器装/卸软件 | 代码 |
| 4 | 状态变更接口改成 POST + 一次性 token | `/api/run` 现在是 GET，靠 Host/Origin 检查兜底；纵深防御要求写操作不可被 GET 触发 | 代码 |
| 5 | `SECURITY.md` + 漏洞报告渠道 | 采购方和安全扫描第一眼看有没有这个；`CONTRIBUTING.md` 里只写了「不要在公开 issue 报告」，等于没有渠道 | 运营（+ 代码，仓库根目录） |
| 6 | 发布物可验证来源 | `SHA256SUMS` 已有（好）；还需对校验和本身签名（minisign/cosign），否则被篡改的下载页无法自证 | 代码/运营 |

### 应该做（用户会明确感觉到缺失，直接掉口碑）

| # | 要求 | 一句话 | 谁负责 |
|---|------|--------|--------|
| 1 | 自动更新：签名校验 + 原子替换 + 回滚 | 现在完全没有自动更新（`AGENTS.md` 自认「signing and updates」未做）；一旦做，第四节那几条不变量必须同时成立（最低：验签、原子替换、回滚） | 代码 |
| 2 | 失败必须说人话 | 十六进制错误码已经有了（`0x8A150014`），还差「这意味着什么 + 下一步做什么」的一句话映射 | 代码 |
| 3 | 未签名/未公证时的正规引导 | 不教 `xattr -d com.apple.quarantine`，教 Apple 官方的「系统设置 → 隐私与安全性 → 仍要打开」 | 运营 + 代码 |
| 4 | 无障碍 AA 最小集 | 焦点可见、对比度 4.5:1、全流程键盘可达、24×24 点击目标、表单 label | 代码 |
| 5 | 隐私说明（哪怕没有遥测） | 要写清「数据写在哪」：`%APPDATA%\sis\gui.json`、日志目录、`sis residue` 扫描范围 | 运营 |
| 6 | 权限提升的真实流程 | winget 里需要管理员的包（VS Code、驱动类）会卡在 UAC，批量安装器必须预判并解释，而不是中途弹一个框 | 代码 |
| 7 | 中国网络下的可达性 | 镜像切换已有（`sis mirror`），但要在安装失败时**主动提示**换镜像，而不是等用户自己查 | 代码 |

### 加分（同行里做得好的才有，不影响「能不能卖」）

| # | 要求 | 一句话 | 谁负责 |
|---|------|--------|--------|
| 1 | 增量更新 | 差量下载把更新体积从 15MB 压到几百 KB（Velopack 用 Zstandard 做文件级 patch） | 代码 |
| 2 | Microsoft Store（MSIX）分发 | Store 免费重新签名，用户**永远看不到 SmartScreen**；代价是 MSIX 打包 + Store 政策风险 | 运营/账号 |
| 3 | CLI 二进制也签名+公证 | Homebrew 用户和 MDM 白名单认 Team ID；不加分也能用，加了显专业 | 证书 |
| 4 | 无障碍声明 + 自动化检查 | axe-core 进 CI、键盘走查脚本（`test/browser/` 已有基础） | 代码 |
| 5 | 可选的匿名遥测（默认关） | 只报「哪个包失败、什么码」，不报路径和用户名；默认关是底线 | 代码 + 运营 |
| 6 | 灰度/分渠道发布 | 先 5% 用户，再全量；更新事故的影响面差一个数量级 | 运营 |
| 7 | SBOM + 可复现构建 | 企业采购要；个人产品可以往后放 | 代码 |

---

## 二、Windows：「不签名」到底有多致命

### 事实

**SmartScreen 的行为（官方定义）**：SmartScreen 对下载的程序做「声誉检查」——检查文件哈希与**签名证书**的声誉。**「如果 URL、文件、应用或证书有既有声誉，用户看不到任何警告；没有声誉，就标记为更高风险并弹出警告。」**［官方］
<https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/>

**2024 年后的证书政策（关键变化，时间敏感）**：Microsoft 官方对比表已经把这件事写死了：

| 方案 | 成本 | 可用地区 | SmartScreen 行为 |
|------|------|----------|------------------|
| Microsoft Store（MSIX） | 免费（Store 重新签名） | 全球 | ✅ 无警告 |
| Azure Artifact Signing（原 Trusted Signing） | 约 $9.99/月 | 组织：美/加/欧盟/英；**个人：仅美国、加拿大** | ⚠️ 声誉逐步累积，初期仍会警告 |
| OV 证书 | $150–300/年 | 全球 | ⚠️ 同上 |
| EV 证书 | $400+/年 | 全球 | ⚠️ **自 2024 年起与 OV 相同，不再即时绕过** |
| 自签名 | 免费 | — | ❌ 对公众用户直接阻断 |
| 不签名 | 免费 | — | ❌ SmartScreen 强阻断；企业可能整体封禁 |

［官方］<https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options>

同一页明确写：**「EV 证书过去能在首次下载时完全绕过 SmartScreen，该行为已于 2024 年移除。」**［官方］

**但社区在 2026 年仍然看到 EV 被拦**：ToDesktop（2026-05-10）报告 EV 签名的新版本照样触发「Windows protected your PC」，原因是 SmartScreen 变成了**按文件哈希算声誉**——新构建 = 声誉从零开始；同时 2026-03-26 前后 Microsoft 静默轮换了中间 CA（`Microsoft ID Verified CS OC CA 03`），换了链的老客户也被打回。［社区］
<https://www.todesktop.com/blog/posts/windows-apps-psa-ev-certs-do-not-grant-immediate-reputation-anymore>
关联 issue：<https://github.com/Azure/artifact-signing-action/issues/128>

> **冲突要说明**：Velopack 的官方文档至今仍写「EV 证书获得即时 SmartScreen 声誉」［社区］<https://docs.velopack.io/packaging/signing>。这与 Microsoft Learn（2024 年移除）和 2026 年的实测报告矛盾。**以 Microsoft Learn 为准**，Velopack 那段是没更新的旧文案。

**Azure Artifact Signing（原 Azure Trusted Signing）的真实门槛（时间敏感）**：

- 价格：Basic **$9.99/月，含 5,000 次签名**，超出 $0.005/次［官方产品页］<https://azure.microsoft.com/en-us/products/artifact-signing>；定价页价格由 JS 渲染，抓取时显示为 `$-`，以产品页数字为准 <https://azure.microsoft.com/en-us/pricing/details/artifact-signing/>。
- **不再需要硬件令牌**：密钥在 Microsoft 托管的 FIPS 140-3 Level 3 HSM 里，签名走 API，CI 里直接集成。［官方］<https://learn.microsoft.com/en-us/azure/artifact-signing/overview>
- **地理限制是硬门槛**：「Public Trust 证书面向美国、加拿大、欧盟、英国、澳大利亚、新西兰、日本、韩国、新加坡、瑞士、挪威、以色列的组织；**个人开发者必须位于美国或加拿大**。」［官方］<https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart>
- 个人身份验证还要求：Azure 账单账户类型必须是 Individual，法定姓名与账单地址必须与政府身份证件一致。［官方］同上。
- 处理时长：身份验证 **1–30 个工作日**，材料须为 12 个月内签发、有效期至少还剩 2 个月。［官方］同上。

**传统 CA 的硬件要求（时间敏感）**：自 **2023 年 6 月** 起，CA/Browser Forum 要求 OV/EV 代码签名私钥必须存放在 HSM 或硬件令牌里，证书不再可下载。［官方（Microsoft 转述）］<https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options>；［社区（DigiCert 政策页，Velopack 引用）］<https://knowledge.digicert.com/general-information/new-private-key-storage-requirement-for-standard-code-signing-certificates-november-2022>

### 对 SwiftInstall 的含义

1. **现状：完全没签名。** 发布走 GitHub Release，用户下载 `sis-desktop.exe` 双击 → SmartScreen「Windows 已保护你的电脑 / 未知发布者」。对免费开源项目这是常态，**对「可商用」是硬阻塞**。
2. **作者是中国个人开发者 → Azure Artifact Signing 这条路直接堵死**（个人仅美/加）。［官方］
3. 剩下的路只有两条，都不便宜：
   - **注册企业主体（个体户/公司）→ 买 OV**：$150–300/年，全球可签发，但需要营业执照等资质 + 硬件令牌或云 HSM 流程。［官方 + 社区］
   - **Microsoft Store（MSIX）**：免费签名，用户无警告。**但「安装别的软件」这类应用是否被 Store 政策接受，我查不到明确条款**［查不到］，需要提交前在 Partner Center 政策里确认。
4. **签名 ≠ 无警告**。2026 年的现实是：签名解决「未知发布者」和「企业封禁」，但新文件哈希仍要攒声誉。**别把「买了证书」当成验收项，验收项是「连续用同一个签名身份发版」**——证书轮换会让声誉归零。
5. 短期可做的诚实做法：发布页显著位置写清「本程序未签名，SmartScreen 会提示未知发布者，这是正常的」+ 提供 `SHA256SUMS` 与签名校验和。这不解决拦截，但把「被骗感」降下来。

---

## 三、macOS：公证、Gatekeeper 与 CLI 分发的真实边界

### 事实

**默认策略（官方原文）**：「在 macOS 10.15 及更高版本的设备上，**所有在 App Store 之外分发的 app 都必须由开发者使用 Apple 签发的 Developer ID 证书签名，并由 Apple 公证**，才能在默认 Gatekeeper 设置下运行。」［官方］
<https://support.apple.com/guide/security/app-code-signing-process-sec3ad8e6e53/web>

**Gatekeeper 做什么（官方原文）**：「当用户从 App Store 之外**下载并打开** app、插件或安装包时，Gatekeeper 会验证该软件来自已识别开发者、已被 Apple 公证为无已知恶意内容、且未被篡改。」［官方］
<https://support.apple.com/guide/security/gatekeeper-and-runtime-protection-sec5599b66df/web>

**用户被拦时看到什么、正规出路是什么**（官方）：未公证 / 开发者无法验证时，系统提示「Apple 无法检查其是否含恶意软件」或「无法验证开发者」。正规路径是：**先尝试打开一次 → 打开「系统设置」→「隐私与安全性」→ 点「仍要打开」→ 再确认一次**。［官方］<https://support.apple.com/en-us/102445>

**Developer ID 的门票**：Apple Developer Program **99 美元/会员年**。［官方］<https://developer.apple.com/programs/enroll/>

**公证的流程与硬性要求（官方）**：
- 自 **2023-11-01** 起，Apple 公证服务**不再接受 `altool` 或 Xcode 13 及更早版本的上传**，必须用 `notarytool` 或 Xcode 14+。［官方］
- 提交前必须：用 **Developer ID 证书**签名（不能用 Mac Distribution / ad hoc / Apple Development）、**开启 Hardened Runtime（对 app 和命令行目标都要求）**、带**安全时间戳**、不能带 `get-task-allow=true`、链接 10.9+ SDK、entitlements 为规范 XML。［官方］
- 通过后 Apple 生成 ticket：可 staple 到软件上，同时在线发布供 Gatekeeper 查询。［官方］
<https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution>

典型命令（组合自上述官方要求，非 Apple 原文逐字给出）：

```bash
codesign --force --options runtime --timestamp \
  --sign "Developer ID Application: <名字> (<TEAMID>)" sis-desktop
ditto -c -k --keepParent sis-desktop sis-desktop.zip
xcrun notarytool submit sis-desktop.zip --keychain-profile "AC_PASSWORD" --wait
spctl --assess --type execute -vv sis-desktop    # 验证
```

### CLI 二进制通过 `curl | sh` 分发，需要签名吗？

**结论：Gatekeeper 不会拦它；Apple Silicon 上仍需要「某种签名」，但 ad-hoc 就够。** 分三层说清：

1. **Gatekeeper 的触发条件是「下载并打开」**——它检查的是带 `com.apple.quarantine` 扩展属性的文件。`curl` 不是「隔离感知」的下载器，写出来的文件**没有这个属性**，所以不走首次打开审批。［推断］（Apple 官方文档描述了 Gatekeeper 的检查时机与 quarantine 概念，但没有一句「curl 下载不隔离」的明文；这一条要自己实测：`curl -L -o sis <url> && xattr -l sis` 应无输出。）
2. **Apple Silicon 的内核要求可执行文件有签名**——至少 ad-hoc。Go 在 `darwin/arm64` 上默认给二进制做 ad-hoc 签名，所以 `sis` 在 M 系列 Mac 上能跑。［推断，需实测：`codesign -dv sis` 应显示 `Signature=adhoc`］
3. **公证只对「app」是硬要求**。`sis` 是裸命令行二进制，不是 `.app`。**但桌面版如果打包成 `.app`（`sis app` 现在是单个 exe，还没打 bundle），就必须签名 + 公证**。［官方 + 推断］

所以现实的分发矩阵是：

| 产物 | 分发方式 | 签名/公证是否硬要求 |
|------|----------|---------------------|
| `sis`（CLI） | `install.sh`（curl\|sh）、Homebrew formula | **否**（但 Homebrew 会校验公式里的 sha256，这一条必须做对） |
| `sis-desktop`（GUI） | `.app` / `.dmg` | **是**（签名 + 公证，否则打不开） |
| 任意 | `brew install --cask` | cask 默认带 quarantine；`--no-quarantine` 是逃生门，**不能教用户用** |

> 关于 cask 的 quarantine 默认行为：Homebrew 有 `--no-quarantine` 开关［社区］<https://docs.brew.sh/Manpage>，说明 quarantine 是默认路径；但「默认是否强制」我没在官方文档找到明文［查不到］，发布前实测一次。

**另外一个容易漏的事实**：Homebrew 已不支持旧 macOS——brew.sh 现在写的是「supports macOS (Sequoia 15 and newer)」［官方］<https://brew.sh/>。这直接影响你的兼容性声明：**在 macOS 14 及更早上，`brew` 这条路对用户已经不存在了**。

### 对 SwiftInstall 的含义

1. **CLI + Homebrew tap 这条路现在就能走，不卡签名**。这解释了为什么 Homebrew 生态里大量工具没签名也没人抱怨——用户根本碰不到 Gatekeeper。
2. **一旦你把桌面窗口打成 `.app` 发布，就必须买 $99/年 并走公证**。在此之前，桌面版只能通过 `install.sh` 装 CLI 再用 `sis app` 拉起窗口——这不是商用体验。
3. **不要教用户 `xattr -d com.apple.quarantine`**。Apple 官方给的路径是「系统设置 → 隐私与安全性 → 仍要打开」；教 xattr 的命令行会让「企业 IT 采购」这一关直接挂掉。
4. Go 二进制做公证的坑：裸二进制**无法 staple**（staple 只对 `.app`/`.dmg`/`.pkg` 生效），ticket 只能靠在线查询。所以给 CLI 做公证的收益主要是「`spctl` 能过、MDM 能白名单」，不是「离线也能验」。

---

## 四、自动更新：行业做法与最小不变量

### 各家怎么保证「更新不会把用户搞坏」

| 方案 | 签名/完整性 | 原子性与回滚 | 增量 | 状态 |
|------|-------------|--------------|------|------|
| **Sparkle**（macOS 事实标准） | 更新包、delta、pkg 全部用 **EdDSA (ed25519)** 签名；HTTPS + 公证；签名密钥不得放在托管更新的服务器上 | 由 Sparkle 负责替换 app 并重启；不自己做回滚 | 支持 binary delta | 活跃 |
| **Velopack**（Squirrel 的继任者） | 走 Authenticode / Azure Artifact Signing | 全量包 + delta 落到 `%LocalAppData%\{packId}\packages`，按顺序应用，失败时保留旧版本 | **Zstandard 文件级 patch**，跨版本可串多个 delta | 活跃 |
| **Tauri updater** | 配置里必须给 `pubkey`，更新包必须签名验证 | Windows 上安装前**自动退出应用**（安装器限制）；可用 `version_comparator` 控制是否允许降级 | 文档未提供 delta 支持 | 活跃 |
| **Squirrel.Windows** | — | — | — | 上游基本停滞；Velopack 文档专门提供「From Squirrel」迁移指南［社区］ |
| **WinSparkle** | Sparkle 的 Windows 移植，同样依赖签名 | 同 Sparkle 思路 | 无 | 本次未核对维护状态［查不到］ |

来源：［官方］<https://sparkle-project.org/documentation/>、<https://docs.velopack.io/packaging/deltas>、<https://docs.velopack.io/packaging/overview>、<https://v2.tauri.app/plugin/updater/>、<https://docs.velopack.io/migrating/squirrel>

Velopack 的两个细节值得抄：**delta 会按版本顺序串联**（用户从 1.0.0 跳到 1.0.3 会下 3 个 delta），并且有一个启发式判断「下 N 个 delta 还是直接下全量更划算」；**更新索引是静态 JSON（`releases.{channel}.json`）**，可以放在 GitHub Releases 或任意静态存储上。［官方］

### 最小可靠实现必须有的不变量（5–8 条）

1. **更新包必须验签，验不过就中止**——Ed25519（Sparkle 做法）或 minisign/cosign 都行，公钥编译进二进制，私钥离线。没有这一条，更新通道就是最高权限的远程代码执行入口。
2. **清单与包都走 HTTPS，且校验哈希**——HTTPS 只保护传输；如果清单被改指向旧版本或错误架构，照样出事。
3. **原子替换**：新版本落到独立目录（`app-1.2.3/`），用指针/符号链接切换；切换前旧版本必须完整可用。**不能就地覆盖文件**。
4. **保留 N-1 并支持回滚**：更新后首次启动失败（崩溃、`--version` 对不上）要能自动或一键退回上一版。
5. **更新失败不阻断启动**：任何更新错误（网络、磁盘、权限）都要落到日志 + UI 可见，主程序照常运行。
6. **版本单调 + 语义化 + 显式降级策略**：默认只升不降；降级必须是用户显式动作（Tauri 用 `version_comparator` 显式放开）。
7. **程序目录与用户数据目录分离**：更新只碰程序目录；manifest、preset、日志、`gui.json` 不动。
8. **更新前处理运行中实例**：Windows 上安装器需要旧进程退出（Tauri 直接自动退出）；要么先退出再更新，要么提示用户重启完成。

### 对 SwiftInstall 的含义

- **现在没有自动更新**（`AGENTS.md` 明说「signing and updates」未做）。这是「应该做」，不是「硬阻塞」——第一版可以靠用户手动下载。
- 但**一旦开始做，上面 8 条就是硬要求**，尤其是 1、3、4。半吊子的更新器比没有更新器更危险：用户会以为自己是安全的。
- 现成的路：Velopack 没有 Go SDK（官方语言支持表里 Go 标为 Planned）［官方］<https://docs.velopack.io/>，所以要么自己实现上面 8 条，要么用 Sparkle 那套「Ed25519 签名的更新清单 + 自己换二进制」的最小方案。
- 有一个已经具备的优势：`release.yml` 已产出 `SHA256SUMS`，签名校验和（minisign）可以直接加在这上面，改动很小。

---

## 五、本地 web UI 的安全基线

### 漏洞类别（按对本项目的真实威胁排序）

| 类别 | 机制 | 真实案例 |
|------|------|----------|
| **DNS rebinding** | 攻击者域名先解析到自己的 IP，再改解析到 `127.0.0.1`；浏览器认为仍是同源，请求就带着 `Host: evil.example` 打到本机服务 | Ollama：**CVE-2024-28224，CWE-346 Origin 校验错误**，0.1.29 之前可被任意网页远程调用完整 API［社区/官方漏洞库］<https://nvd.nist.gov/vuln/detail/CVE-2024-28224> |
| **CSRF / 跨站表单** | 用户浏览器里另一个标签页向 `http://127.0.0.1:PORT/api/run` 发 POST | 2025 年 Chrome 专门为此推 Local Network Access 权限 |
| **缺 CSP** | 一旦有 XSS（包括来自包名、清单文件、包管理器输出），脚本可以调用本机接口 | Electron 官方安全清单把 CSP 列为必做项 |
| **端口扫描 / 本机其他进程** | 任何本机程序都能扫到监听端口并直接调 API | 这是「localhost 不是安全边界」的常识 |

**2025–2026 的新变化（时间敏感）**：Chrome 从 **142** 起对「公网页面 → 本地网络/回环地址」的请求弹出权限提示（`Look for and connect to any device on your local network`），这是浏览器侧对 DNS rebinding 的系统性缓解。［官方］<https://developer.chrome.com/blog/local-network-access>（2025-06-09 发布，2025-09-29 更新）
Microsoft Learn 另称自 **2025 年 12 月** 起 Chrome 与 Edge 默认阻止「公网源 → 本地端点」的请求［官方］<https://learn.microsoft.com/en-us/microsoft-365/copilot-managed-runtime/developer/apps/quickstart-managed-apps-cli>。
**但这只是浏览器单方面的保护，服务端该做的 Host/Origin 校验一条都不能省**：非浏览器客户端（脚本、恶意软件）根本不受这些限制。

### 业界标准防御（最小集）

1. **只绑 `127.0.0.1`**，默认端口随机（`127.0.0.1:0`），启动时打印实际地址。
2. **Host 白名单**：只接受 `127.0.0.1`、`localhost`、`::1`（桌面 WebView 额外一个 `wails.localhost`）。
3. **Origin 严格校验**：带了 `Origin` 就必须与当前 `Host` 一致；`Origin: null` 一律拒。
4. **Fetch Metadata**：`Sec-Fetch-Site: cross-site|same-site` 直接 403。
5. **写操作必须是 POST + 一次性 token**（token 放 URL fragment 或自定义头），并且不可被 GET 触发。
6. **CSP**：`default-src 'self'`、`object-src 'none'`、`frame-ancestors 'none'`、`form-action 'self'`、`base-uri 'none'`；脚本尽量用 nonce/hash 而不是 `'unsafe-inline'`。
7. **响应头**：`X-Frame-Options: DENY`、`X-Content-Type-Options: nosniff`、`Referrer-Policy: no-referrer`、`Cross-Origin-Opener-Policy: same-origin`。
8. **破坏性操作二次确认**，且默认焦点在「取消」（已做）。
9. **不做 `0.0.0.0` 监听**，或做了就必须有鉴权。

参考实现：Electron 官方安全清单（CSP、禁用 `nodeIntegration`、校验 IPC 发送方、不加载远程代码）［官方］<https://www.electronjs.org/docs/latest/tutorial/security>；Tauri 的 CSP 配置项［官方］<https://v2.tauri.app/security/csp/>；OWASP CSP 与 CSRF 两张 Cheat Sheet［官方］<https://cheatsheetseries.owasp.org/cheatsheets/Content_Security_Policy_Cheat_Sheet.html>、<https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html>。

> VS Code 与 Portainer 的具体做法我没能拿到可引用的一手文档［查不到］。上面四条已经覆盖了同类防御的全部要素，不再硬凑。

### 对 SwiftInstall 的含义：现状核查（读了代码，不是猜）

`internal/gui/guard.go` **已经实现了第 2、3、4、6、7 条的大部分**，这在同类个人项目里相当少见：

- ✅ Host 白名单（`127.0.0.1` / `localhost` / `::1`，桌面模式加 `wails.localhost`），并按 hostname 判断而不是端口——理由写在注释里（DNS rebinding 只能换域名）
- ✅ `Origin` 与 `Host` 比对，`Origin: null` 拒
- ✅ `Sec-Fetch-Site` 为 `cross-site`/`same-site` 直接 403
- ✅ 完整 CSP（含 `frame-ancestors 'none'`、`base-uri 'none'`、`form-action 'self'`）
- ✅ `X-Frame-Options`、`nosniff`、`no-referrer`、COOP、`Permissions-Policy`
- ✅ 默认 `127.0.0.1:0`（回环 + 随机端口）
- ✅ `guard_test.go` 有对应测试（含「带 `Origin: https://evil.example` 的 `GET /api/run` 曾经一路跑到 winget」这个真实缺陷的回归测试）

**仍然存在的缺口（按优先级）**：

1. **`--lan` 是硬伤**：`isExposed()` 为真时把局域网 IP 加进 Host 白名单，**但没有 token、没有认证**——同网段任何人都能 `POST /api/run` 装卸软件。要么删掉 `--lan`，要么加一次性 token（URL 里带 `?token=...`，页面自己再写进请求头）。
2. **写操作走 GET**：`/api/run` 注册为普通 `HandleFunc`，测试里也用 `GET`。即使 guard 挡得住浏览器，GET 仍可能被预取器、代理缓存、`<img>`/`<link>` 触发。**改成 POST**，代价很小，纵深防御收益明确。
3. **CSP 允许 `'unsafe-inline'`**：因为页面里确实有内联 `<script>` 与内联事件属性。这一条可以接受，但要知道它的含义——**CSP 挡不住 XSS**，只能挡远程脚本。想真正收紧，就把内联脚本挪进 `app.js`、内联事件改成 `addEventListener`，然后用 nonce。
4. **没有 token，只有「不像浏览器」就放行**：注释里的理由是「本地进程本来就能直接跑 winget，绕不到额外权限」。这个论证对**同一用户**成立，对**同一台机器上的其他用户/其他应用**不成立（尤其多用户 Mac/Windows）。给一个最小 token 成本很低。
5. **没有速率限制**：`/api/search`、`/api/icon` 这类接口可被本机进程刷。

---

## 六、无障碍：WCAG 2.2 AA 对桌面应用意味着什么

### 标准事实

- WCAG 2.2 于 **2023-10-05** 成为 W3C Recommendation；2.2 相比 2.1 新增 9 条，**4.1.1 Parsing 已被移除**。［官方］<https://www.w3.org/WAI/standards-guidelines/wcag/new-in-22/>
- 桌面应用不是网页，映射关系有官方指南：**WCAG2ICT（Guidance on Applying WCAG 2 to Non-Web ICT）**。［官方］<https://www.w3.org/WAI/standards-guidelines/wcag/non-web-ict/>

### AA 最小必须项（对本项目逐条落点）

| SC | 级别 | 要求 | 在 SwiftInstall 的落点 |
|----|------|------|------------------------|
| 1.4.3 对比度（最低） | AA | 正文 4.5:1，大字 3:1 | 深/浅两套主题都要过；状态色（成功/失败/需重启）最容易不达标 |
| 1.4.11 非文本对比度 | AA | UI 组件与图形 3:1 | 进度条、勾选框、开关、图标按钮 |
| 2.1.1 键盘 | A | 全部功能可键盘完成 | 搜索 → 选包 → 安装 → 确认弹层 → 进度 → 汇总，一条不漏 |
| 2.1.2 无键盘陷阱 | A | 焦点不能被困住 | 弹层关闭后焦点必须回到触发元素 |
| 2.4.3 焦点顺序 | A | 顺序有意义 | 列表与工具栏的 DOM 顺序 |
| 2.4.7 焦点可见 | AA | 焦点必须有可见指示 | 不能只靠浏览器默认 outline，暗色下要够亮 |
| **2.4.11 焦点不被遮挡（最低）** | AA（2.2 新增） | 聚焦元素至少部分可见 | 固定底栏/粘性表头不能盖住正在聚焦的行 |
| **2.5.8 目标尺寸（最低）** | AA（2.2 新增） | 点击目标 ≥ 24×24 CSS px | 小图标按钮（清空搜索、关闭标签） |
| 3.3.1 错误识别 | A | 错误要说明是什么 | 「安装失败」必须带原因，不能只有一个红点 |
| 3.3.2 标签或说明 | A | 输入要有 label | 搜索框、镜像地址、代理、清单路径 |
| 3.2.6 一致的帮助 | A（2.2 新增） | 帮助入口位置一致 | 设置页/关于页/快捷键帮助的相对位置 |
| 3.3.7 冗余输入 | A（2.2 新增） | 不要求重复输入已知信息 | 卸载确认输入「卸载」两字——**这一条要小心**：它是防误触的有意设计，属于「必要」例外，但要在文案里解释为什么 |
| 4.1.2 名称/角色/值 | A | 自定义控件要有语义 | 自定义开关、自绘滚动条、下拉 |

### 关于 `prefers-reduced-motion`

**它不是 AA 要求**。WCAG 里对应的是 **2.3.3 Animation from Interactions，级别 AAA**。［官方］<https://www.w3.org/WAI/WCAG22/quickref/>

所以：
- **必须做**：上面 AA 那几条。
- **应该做（加分）**：尊重 `prefers-reduced-motion`，把所有过渡/位移动画降到 0 或淡入。理由不是合规，是**前庭功能障碍用户会真的不适**，而实现成本只有几行 CSS。
- 本项目已经在做大量动效（玻璃折射、滚动条淡出、进度条合成层），这一条对它是**高性价比加分项**，不是必答项。

---

## 七、同类产品用户最常抱怨的 Top 10

数据来源：**winget-cli 官方 issue 按 👍 排序**（2026-12-16 抓取）与 **UniGetUI（最接近本项目的竞品：winget/choco/scoop 的 GUI，27.8k star）** 的 bug 标题。这些是「包管理器/批量安装器」这一类的真实痛点，不是猜的。

| # | 抱怨 | 证据 | SwiftInstall 现状 |
|---|------|------|-------------------|
| 1 | **不能选安装目录 / 不知道装到哪** | winget #201「Add option to specify winget install directory」123👍；#210 PATH 未更新 20👍 <https://github.com/microsoft/winget-cli/issues/201> | ❌ 完全依赖包管理器，无任何「装到哪」信息 |
| 2 | **失败没有可用的原因** | UniGetUI #5865「Update failure provides no useful error logs」<https://github.com/Devolutions/UniGetUI/issues/5865>；#4751「Quite many updates fails with same error message」 | 🟡 有十六进制码与运行日志，但缺「这个码意味着什么 + 怎么办」 |
| 3 | **卡住没有进度** | winget #3306「stuck at Extracting archive…」36👍；UniGetUI #1355「Constantly freezes while installing」 | 🟡 已有流式进度（按行切分），但「包管理器不输出」时仍是空白 |
| 4 | **要管理员权限，批量装到一半弹 UAC** | winget #2740「Unable to install programs which require Admin」；#2706「upgrade all packages requiring admin privileges at once」 | ❌ 无预判、无提示，只能中途失败 |
| 5 | **源/索引更新失败，整个工具不可用** | winget #2666「Failed in attempting to update the source: winget」65👍（195 条评论）；#3687 至今 open <https://github.com/microsoft/winget-cli/issues/2666> | 🟡 无「源坏了怎么办」的自救流程（`sis mirror` 是镜像，不是修复） |
| 6 | **慢：串行安装** | winget #2824「Winget - parallel Installation of packages」17👍 | 🟡 引擎是串行的；并行有风险（锁、UAC），但至少要能解释为什么慢 |
| 7 | **杀软/SmartScreen 误报** | Velopack FAQ 明说「未签名的应用更容易被杀软和 SmartScreen 拦」［官方］<https://docs.velopack.io/troubleshooting/faq> | ❌ 未签名 → 必然遇到；见第二节 |
| 8 | **已装仍重装 / 重复安装** | winget #929「winget should not install an already installed package」15👍 | ✅ 已有 skip-existing + dry-run 区分 |
| 9 | **更新时先卸载再装，结果「程序找不到」；失败后条目消失** | UniGetUI #5875、#5744 | 🟡 卸载是独立命令、不隐式发生（好）；但「失败后状态不可恢复」这类问题值得自查 |
| 10 | **装了但找不到入口** | winget #210（PATH）20👍；本项目已踩过并修了（`sis shortcut`） | ✅ 已解决 |

补充两条只有中国市场才有的（**无权威单一来源，属于社区共识**，标注清楚）：
- **下载慢/源不可达**：Homebrew、GitHub Release 在国内经常超时。本项目已有 `sis mirror` + `GOPROXY` 回退，是**已经领先竞品的一项**。
- **杀软把安装器当木马**：批量调用 `winget`/`msiexec` 的行为模式容易被启发式规则命中。签名能显著改善，但不保证。

**排序含义**：1、2、4 是「用户第一次用就会撞上」的，6、10 是「用久了才烦」的。SwiftInstall 现在 2、3、5 是半成品，1、4 是完全没做——**如果要选两个先修，选 2（失败说人话）和 4（权限预判）**。

---

## 八、仓库层面的可信度信号

### 清单与现状（2026-12-16 核对本仓库）

| 信号 | 行业要求 | SwiftInstall 现状 |
|------|----------|-------------------|
| LICENSE 明确 | 必须有，且与分发方式一致 | ✅ GPL-3.0（完整文本，35KB） |
| CHANGELOG | Keep a Changelog 格式 | ✅ 已在用，且是**中文详述型**（比多数项目好） |
| 语义化版本 | SemVer | ✅ `VERSION` = 0.5.0，CHANGELOG 遵循 |
| SECURITY.md | 漏洞报告渠道 + 响应承诺 | ❌ **缺失**。`CONTRIBUTING.md` 只写「不要在公开 issue 报告漏洞」，没给渠道 |
| 贡献指南 | CONTRIBUTING | ✅ 有（Go 版本、提交规范、PR 前置条件） |
| Issue 模板 | bug/feature 模板 | ✅ 有（`bug_report`、`feature_request`、`task`，含 `.md` 与 `.yml` 两套） |
| PR 模板 | 有 | ✅ `PULL_REQUEST_TEMPLATE.md` |
| 依赖更新 | Dependabot | ✅ `.github/dependabot.yml` |
| 隐私政策 | 有数据就要写 | ❌ 缺失。虽然**无遥测**，但确实写了：`%APPDATA%\sis\gui.json`、OS 日志目录下的运行日志、预设文件、`sis residue` 扫描用户目录 |
| 遥测开关 | 默认关 | ✅ 无遥测（比「有但默认开」好）；应在 README 明确写「本程序不收集任何数据」 |
| 代码行为准则 | 可选 | ❌ 无（个人项目可接受） |
| 仓库整洁度 | 构建产物不入库 | ⚠️ **根目录躺着 11 个 `.exe`**（`_cli2.exe`、`chk.exe`、`sis_app.exe`…合计约 145 MB）。`git ls-files` 显示它们**没被跟踪**（`.gitignore` 生效），但物理存在且极易误提交；另有 8 个 `test_manifest_*`（7 个 yaml + 1 个 txt）被**跟踪**在根目录 |

补充说明：**GPL-3.0 是「可商用」的**（GPL 允许收费），但它要求分发时提供源码。如果未来想做闭源商业版，这是必须提前决定的产品决策，不是法律瑕疵。［官方］<https://www.gnu.org/licenses/gpl-3.0.html>

### 还缺的「发布可信度」细节

- **签名校验和**：`SHA256SUMS` 有，但没有对它的签名（minisign / cosign / `gpg --detach-sign`）。
- **发布说明与 CHANGELOG 一致**：`release.yml` 是 tag 触发 + 自动生成，需要人工确认 release notes 不是空的。
- **可复现构建**：Go 用 `-trimpath -ldflags "-s -w"`，方向对；但没有 `CGO_ENABLED=0` 与固定 Go 版本的显式声明。
- **SBOM**：无（加分项）。

---

## 九、如果只能做 5 件事

按「影响面 × 修复成本 × 是否阻塞收钱」排，前两件是**硬阻塞**，后三件是**花小钱换口碑**。

**1. 买证书：Windows OV + Apple Developer ID（预算约 ¥2,000–4,000/年）**
理由：这两条不做，「可商用」就不成立——Windows 每次下载都被拦一次，macOS 桌面版根本打不开。**注意先决条件**：Azure Artifact Signing 对个人开发者只开放美/加［官方］，中国个人只能走「注册企业主体 → OV」或「Microsoft Store（MSIX）」。这是**唯一一条必须花钱、且周期最长（身份验证 1–30 个工作日）的事**，所以排第一。

**2. 堵住 `--lan` 与写操作的 GET 入口（约 1 天）**
理由：这是「已上线但可被攻击」的真实缺陷，且**修起来最便宜**。`--lan` 直接把装卸能力交给整个局域网，`/api/run` 是 GET。这两处改动都在 `internal/gui/`，有现成的 `guard_test.go` 可以扩。**在拿到证书之前，这是唯一能立刻降低风险的动作。**

**3. 把「失败」翻译成人话 + 一键诊断包（约 2 天）**
理由：Top 10 里 2、3、5 全部指向这里，而且它**不依赖任何外部账号**。已有基础很好：`backend.codeText` 已经把 `0x8A150014` 转成十六进制、`sis logs --bundle` 已经能打包。缺的是把「码 → 含义 → 下一步」做成一张表，并在 UI 里直接显示。

**4. 无障碍 AA 最小集（约 3 天）**
理由：这是唯一一条**做了之后所有用户都受益、但不做也没人立刻骂**的事——正因如此才容易永远排在最后。实际只需要四件事：焦点可见样式、对比度过 4.5:1、全流程键盘可达、24×24 点击目标。`test/browser/ui-check.mjs` 已经能驱动真实浏览器验证焦点落点，把它扩成 CI 的一部分即可。

**5. 自动更新（签名校验 + 原子替换 + 回滚）（约 1 周）**
理由：排最后不是因为不重要，而是因为它**依赖第 1 件（签名）先完成**——没有签名的更新器是在分发未签名代码，比不更新更糟。8 条不变量里，1（验签）、3（原子替换）、4（回滚）必须一次做对。

> 如果只有 3 天：做 2 和 3。它们不花钱、不等外部流程，且直接对应最高频的用户抱怨。
> 如果预算为 0：把「未签名」当成显式产品声明写进 README 和发布页，并给 `SHA256SUMS` 加签名——诚实比假装安全更值钱。

---

## 附：本文的证据边界

- **没查到的**：Microsoft Store 是否接受「安装其他软件」类应用（需查 Partner Center 政策原文）；Homebrew cask 的 quarantine 默认行为是否有官方明文；VS Code / Portainer 的具体防御实现；中国个人购买 OV 证书的完整资质清单（只有社区转述的价格）。
- **需要实测的**：`curl` 下载的二进制是否真的没有 `com.apple.quarantine`（`xattr -l`）；Go 在 `darwin/arm64` 上产出的二进制是否为 ad-hoc 签名（`codesign -dv`）。
- **会过期的**：所有价格（Azure $9.99/月、OV $150–300/年、EV $400+/年、Apple $99/年）、SmartScreen 的声誉规则、Chrome LNA 的默认行为、Apple 公证的硬性要求。**复核日期：2026-12**。
