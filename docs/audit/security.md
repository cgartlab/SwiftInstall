# 安全审计 — SwiftInstall（GUI / HTTP 攻击面）

**审计基线**：`HEAD bb839e7` + 工作区未提交改动（`internal/gui/guard.go`、`handler.go`、`gui.go` 的 `Embedded`、`desktop/run_gui.go`）。
**审计方式**：只读。`go build ./...`、`go vet ./...`、`go test ./internal/gui ./internal/update ./internal/log ./internal/toollist` 全部通过（未改任何源码）。
**行号说明**：审计期间仓库有其他改动在并行落盘（`guard.go`、`settings.go`、`app.js`、CI workflow 等），本文行号是审计时刻的快照；结论按代码语义写，不依赖行号。

## 整体判断

**默认回环模式下的最危险一层（跨站请求伪造 → 真实装卸 → 代码执行）正在被工作区里的 `guard.go` 关掉，那批问题不再重复报；剩下真正开着的口子是"接口不认调用方身份"：`--lan` 模式与同机其他用户的进程都能直接驱动 `/api/run`，而 `/api/run` 本身接受清单外的任意包 ID 与任意后端（含 npm），所以一次 curl 就是一次任意代码执行。** 其余 P1 是三个可落地、可验证的具体缺陷：AI 缓存路径穿越、清单导入的 SSRF、精选清单页的 XSS。

### 已在工作区修复、本报告不重复的项（仅作基线说明）

| 项 | 状态 | 证据 |
|---|---|---|
| 跨站 GET/POST 触发 `/api/run`（CSRF） | 已由未提交的 `guard.go` 挡住：`Sec-Fetch-Site: cross-site/same-site`、外部 `Origin`、rebinding 的 Host 全部 403 | `internal/gui/guard.go:112-133`，`guard_test.go:69-93` |
| DNS rebinding（无 Host 校验） | 同上：`browserish(r) && !allowed[hostnameOf(r.Host)]` 拒绝 | `internal/gui/guard.go:129-131` |
| 安全响应头（CSP / nosniff / XFO / Referrer-Policy）全缺 | 已补 | `internal/gui/guard.go:54-60` |

以上三项在 `guard.go` 合入前是 P0，本次审计按"当前工作区"计。**如果 `guard.go` 被回退，SEC-01 的严重度会立刻扩散到所有浏览器场景。**

---

## 清单

| ID | 严重度 | 位置 | 问题 |
|---|---|---|---|
| SEC-01 | **P0** | `internal/gui/guard.go:104-131`、`internal/gui/gui.go:189-234`、`internal/cli/gui.go:73-77` | `--lan` 与同机其他用户进程都没有身份校验；守卫对"不带浏览器头"的请求直接放行，`curl` 可装卸软件 |
| SEC-02 | **P1** | `internal/gui/gui.go:688-699`、`823-880` | `/api/info?name=` 直接拼进 AI 缓存文件名，只替换了 `/`，Windows 上可穿越读任意 `.txt`、写任意 `.txt` |
| SEC-03 | **P1** | `internal/gui/import_url.go:53-72`、`113-131` | `import-url` 的 SSRF 防护可绕过：重定向不复查、`[::1]` 判断是死代码、DNS 解析后不再校验 |
| SEC-04 | **P1** | `internal/gui/assets/toollists.html:290,309`、`assets/audit.html:379,400` | 精选清单的 `license` 字段未转义就进 `innerHTML`：导入一份清单即可 XSS，同源可直接调 `/api/run` |
| SEC-05 | **P2** | `internal/gui/gui.go:1302-1330` | 服务端没有 CLI 那条「非交互执行必须显式 `--yes`」的等价守卫，确认只在前端；SEC-01/SEC-04 因此一步到位 |
| SEC-06 | **P2** | `internal/update/apply.go:44-73`、`download.go:133-173` | 自更新只有同通道的 SHA256SUMS，无签名；下载地址来自 API 响应且未限定 github.com 主机 |
| SEC-07 | **P2** | `internal/gui/gui.go:204`、`785`、`1126` | 请求体上限缺两处（`/api/llm`、`/api/preset`），`http.Server` 无读头/空闲/写超时 |
| SEC-08 | **P2** | `internal/gui/gui.go:1349-1372`、`900-1020`、`icons.go:89-186` | 昂贵操作（搜索/图标/解释）无速率与并发上限；SSE 运行持全局锁且 `WithoutCancel` 不可取消 |
| SEC-09 | **P2** | `internal/residue/residue.go:48-87`、`remove.go:18-23,100-106` | `sis residue --purge` 的保护名单不覆盖 `%PROGRAMDATA%` 下的厂商公共目录（Microsoft / Package Cache 等） |
| SEC-10 | **P3** | `internal/llm/llm.go:61-71`、`internal/gui/gui.go:760-765` | `llm.json` 的 `0600` 在 Windows 上不生效；`/api/llm` 回传 key 前 4 后 4 位 |
| SEC-11 | **P3** | `internal/manifest/write.go:48-56`、`internal/gui/manifest_add.go:37-41` | 纯 TXT 清单追加时 ID 未净化，带换行的 ID 可注入额外条目 |

---

## 详情

### SEC-01 [P0] `--lan` 与同机其他用户都没有身份校验；守卫放行"非浏览器"请求

**位置**：`internal/gui/guard.go:104-109`、`:129-131`；`internal/gui/gui.go:199-224`；`internal/cli/gui.go:73-77`

**代码证据**

```go
// guard.go:104 —— 判断"是不是浏览器"
func browserish(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Site") != "" ||
		r.Header.Get("Sec-Fetch-Mode") != "" ||
		r.Header.Get("Sec-Fetch-Dest") != "" ||
		r.Header.Get("Origin") != ""
}
// guard.go:129 —— 只有"像浏览器"的请求才校验 Host
	if browserish(r) && !allowed[hostnameOf(r.Host)] {
		return "Host 不是本机地址"
	}
	return ""
```

```go
// guard_test.go:113-118 —— 明确断言这条放行规则
func TestGuardAllowsLocalProcess(t *testing.T) {
	if rec := do(h, http.MethodGet, "/api/state", "example.com", nil); rec.Code != http.StatusOK {
```

```go
// cli/gui.go:73-77 —— --lan 直接绑 0.0.0.0
	host := "127.0.0.1"
	if lan {
		host = "0.0.0.0"
	}
```

```go
// gui.go:199-223 —— 监听之后只有一行提示，没有任何认证
	ln, err := net.Listen("tcp", addr)
	...
	if exposed {
		fmt.Fprintf(os.Stderr, "\n  注意：已监听非回环地址，同一局域网内的设备均可访问；\n"+
			"  安装/卸载会真实修改本机软件，请仅在可信网络中使用。\n")
	}
```

**触发条件 / 利用路径**

1. `sis web --lan`（帮助文本就在推荐这个用法："供同一局域网内的设备预览"）。`allowedHosts` 此时会把本机 LAN IP 加进白名单（`guard.go:93-97`），所以浏览器访问是**合法**的；攻击者打开页面就能点安装。
2. 更省事的一条：`curl` 不带任何 `Sec-Fetch-*` / `Origin`，`browserish()` 为 false，Host 校验整段跳过 —— `guard.go` 完全不起作用。
   `curl "http://192.168.1.9:8080/api/run?action=install&ids=evil-pkg&sources=npm"` → `npm install -g evil-pkg`（`internal/backend/npm.go:91`），npm 会执行包的 lifecycle 脚本 → **任意代码执行**。
3. 卸载同理：`/api/run?action=uninstall&ids=<任意已装 winget id>`，ID 不要求出现在清单里（`gui.go:1311-1330`）。
4. 同一台机器上的**另一个登录用户 / 沙箱进程**同样可以打 `127.0.0.1:<随机端口>`：Windows 的 loopback 是全机器共享的，服务以本用户权限运行，等于标准用户能借管理员的 `sis web` 装卸软件。随机端口不构成屏障，本地扫 16k 个端口是秒级的事。

**影响**：局域网内任意主机（或同机任意用户）可安装任意 npm 包 → 代码执行；可卸载任意软件；可读 `/api/llm`（key 的前 4 后 4 位）、`/api/settings`（本机绝对路径）、`/api/state`；可通过 `/api/toollist/import` 塞入清单再触发 SEC-04。

**建议修法**（一次改动，三个场景一起关）
1. `Run` 启动时生成 32 字节随机 token：`/` 页面跳转带 `?t=<token>`，首屏 JS 换成一个 `HttpOnly; SameSite=Strict; Path=/` 的 cookie；`guard` 对 `/api/*` 校验 cookie，缺失即 403。
2. `--lan` 时**必须**有这个 token（打印的 URL 里就带），并把当前"不带浏览器头 = 放行"的规则改成"仅当 `r.RemoteAddr` 是回环地址时放行"。
3. 桌面窗口（`Embedded`）不需要 token，但同样要收紧为"仅 wails.localhost + 回环"。

**严重度理由**：远程、无需认证、直接执行代码；唯一前提是用户主动开了 `--lan`，而帮助文本在鼓励这件事。

---

### SEC-02 [P1] `/api/info?name=` 的 AI 缓存路径可穿越（Windows 任意 `.txt` 读写）

**位置**：`internal/gui/gui.go:688-699`（读写），`gui.go:827`（入口），`gui.go:869`（触发）

**代码证据**

```go
func readAICache(name string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(aiCacheDir(), strings.ReplaceAll(name, "/", "_")+".txt"))
```

```go
func writeAICache(name, desc string) error {
	p := filepath.Join(aiCacheDir(), strings.ReplaceAll(name, "/", "_")+".txt")
	return os.WriteFile(p, []byte(desc), 0o644)
}
```

```go
	name := strings.TrimSpace(r.URL.Query().Get("name"))   // gui.go:827，唯一的"处理"
	...
	if desc, ok := aiDescription(r.Context(), name, info.Kind); ok {   // gui.go:869
		info.Desc = desc
```

**触发条件 / 利用路径**
- 只替换了 `/`。Windows 上 `\` 与 `..` 都是合法路径字符：`name=..\..\..\Desktop\notes` → `<APPDATA>\sis\ai-cache\..\..\..\Desktop\notes.txt` = `C:\Users\<user>\Desktop\notes.txt`。
- 读：`aiDescription` **先查缓存再判断 LLM 是否配置**（`gui.go:656-663`），所以**不需要配 LLM**；命中后内容直接进 `/api/info` 的 `desc` 字段返回。`/api/info` 对任意 `name` 都会走到这条分支（`pkgmeta.Purpose` 为空、`winget show` 失败 → `Desc` 为空）。
- 写：缓存未命中且 LLM 已配置时，`writeAICache` 会把模型输出写进同一个穿越路径（`.txt`）。文件名来自 `name`，内容来自模型，prompt 里带 `name` 的 `%q` 原文（`gui.go:664-669`），存在 prompt 注入的空间，但**内容不可精确控制**。
- 前置：需要一个能发同源请求的通道 —— 局域网（SEC-01）或同源 XSS（SEC-04）。这也是为什么它单列 P1 而不是 P0。
- **未实测**：我只做了代码路径推演（Linux 上因 `/` 被替换而不可穿越，所以这是 Windows 专属问题）。

**影响**：以本用户权限读取任意 `.txt` 文件内容（配置、笔记、导出的凭据）；写入同后缀文件。

**建议修法**：缓存键改成 `sha1(name)`（和 `icons.go:297-300` 的做法一致），或直接复用 `sanitizeFileName(name)`；顺带把 `name` 长度限制在 128 字符内。三行改动。

---

### SEC-03 [P1] `import-url` 的 SSRF 防护可绕过：重定向不复查、`[::1]` 是死代码

**位置**：`internal/gui/import_url.go:44-72`（URL 检查与抓取）、`:113-131`（`isPrivateHost`）

**代码证据**

```go
	if u.Scheme != "https" { ... }
	if isPrivateHost(u.Hostname()) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "不支持内网地址"})
		return
	}
	resp, err := (&http.Client{Timeout: importURLTimeout}).Do(req)   // 默认 client：自动跟随重定向
```

```go
	if strings.HasPrefix(h, "169.254.") || h == "0.0.0.0" || h == "[::1]" {
		return true
	}
```

**触发条件 / 利用路径**
1. **重定向**：`http.Client` 默认跟 10 跳且**不复查**目标。`https://attacker.example/r` 返回 `302 Location: http://127.0.0.1:8080/api/state`（或 `http://169.254.169.254/latest/meta-data/`），协议从 https 降到 http 也不会被拦 —— 直接打到本机/内网任意 HTTP 服务。
2. **`[::1]` 死代码**：`url.Hostname()` 会去掉方括号，返回 `::1`，所以 `h == "[::1]"` 永远不成立。`https://[::1]:8443/x` 被放行（`::`、`fc00::/7`、`fe80::/10` 也都没覆盖）。
3. **解析后不校验**：只看了主机名字符串，没看真实解析出来的 IP，所以 `https://rebind.attacker.example/x`（A 记录指向 127.0.0.1 / 192.168.x.x）也能过。同形还有 `2130706433`、`0x7f000001`、`127.1`（这几条是否真的连得上取决于 Go/系统解析器，**未实测**）。
4. 前置同样是同源通道（SEC-01 / SEC-04），或用户自己点了一个 `sis://import?url=...` 链接。

**影响**：盲 SSRF —— 可探测/触发内网与本机服务的 GET 接口（包括本 GUI 自己的 `/api/run`，`gui.go:1302` 正是 GET）；错误信息只回"不是有效清单"，不回响应体，所以主要危害是内网探测与对本机其它服务发请求。

**建议修法**：给 `http.Client` 加 `CheckRedirect`，每一跳都要求 `https` 且 `isPrivateHost(newHost)` 为假；`isPrivateHost` 改成对 `net.ParseIP` 结果判 `IsPrivate()/IsLoopback()/IsLinkLocalUnicast()/IsUnspecified()`，并在 `DialContext` 里对解析后的 IP 再判一次；`[::1]` 那条删掉。

---

### SEC-04 [P1] 精选清单的 `license` 字段未转义 → 导入清单即可 XSS → 同源装卸

**位置**：`internal/gui/assets/toollists.html:290`、`:309`；`internal/gui/assets/audit.html:379`、`:400`

**代码证据**

```html
<!-- toollists.html:290 -->
<span class="chip ${esc(it.license)}">${LIC[it.license]||it.license}</span>
<!-- toollists.html:309 -->
<span class="chip ${esc(eq.to.license)}">${LIC[eq.to.license]||eq.to.license}</span>
<!-- audit.html:379 / :400 同一写法 -->
<span class="b">${esc(r.name)}</span> <span class="chip ${esc(r.license)}">${LIC[r.license]||r.license}</span>
```

`esc()` 只作用于 `class` 属性；`||` 的**回退分支直接把原值拼进 HTML**。`LIC` 只有 `oss/free/freemium/paid` 四个键（`toollists.html:163`），其余值原样输出。

**触发条件 / 利用路径**
1. 导入一份 YAML 清单（`/api/toollist/import` 或 `/api/toollist/import-url`；后者可由网页上的 `sis://import?url=...` 触发，`app.js:139-160` 会把它直接喂给接口），其中某一项写 `license: "<img src=x onerror=fetch('/api/run?action=install&ids=evil&sources=npm')>"`。
2. 打开「精选清单」页并选中这份清单（`render()` 在 `toollists.html:249-332`）→ `onerror` 执行 → 同源 fetch → 真实 `npm install -g`。
3. CSP 拦不住：`script-src 'self' 'unsafe-inline'`（`guard.go:22`）允许内联事件属性，且这是同源请求，`guard` 放行。

**影响**：一份被导入的清单即可在本机界面里执行脚本，进而装卸软件（代码执行）、读取 `/api/llm`、把页面内容发到外站。`store.html:820` 与 `share.html:91` 已正确 `esc`，说明这是遗漏而非设计。

**建议修法**：4 处全部改成 `${esc(LIC[...]||...)}`；顺带把 `esc` 增加 `'` 的转义，并在 `toollist.Parse` 里把 `license` 白名单化成四个值（未知值按空处理）。

---

### SEC-05 [P2] 服务端没有等价于 `--yes` 的确认守卫，确认只存在于前端

**位置**：`internal/gui/gui.go:1302-1330`（`/api/run` 直接执行）

**代码证据**

```go
func (s *server) handleRun(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	switch action {
	case "install", "uninstall", "upgrade":
	default: ...
	}
	ids := map[string]bool{}
	for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
```

**触发条件 / 利用路径**
AGENTS.md 的硬规则是「非交互执行必须显式 `--yes`」，CLI 侧由 `install.go` 强制；HTTP 侧只有前端 `askConfirm` 弹层（`assets/app.js:730`）这一层**客户端约定**。任何能发请求的同源脚本（SEC-04）或局域网客户端（SEC-01）都跳过弹层直接执行。`ids` 也不要求属于当前清单：清单外的 ID 会被 `selectPackages` 合成一条 `manifest.Package{ID, Source}`（`gui.go:1219-1238`）。

**影响**：把"用户点了确认"从执行路径里彻底移除，SEC-01/SEC-04 因此都是**一步到位**，不需要骗用户点按钮。

**建议修法**：`/api/plan` 生成一次性 nonce（绑定 `action+ids+到期时间`，存在 `server` 上、用一次即失效），`/api/run` 必须带上；这样即便同源脚本拿到 API 也仍要"先 plan 再 run"，同时把 CLI 的 `--yes` 语义在服务端对齐（没有 nonce = 非交互 = 拒绝）。

---

### SEC-06 [P2] 自更新只信任同通道的 SHA256SUMS，无签名；下载地址未限定主机

**位置**：`internal/update/apply.go:44-73`、`download.go:133-173`、`check.go:94-96`

**代码证据**

```go
	sums, err := fetchChecksums(ctx, client, checksumAsset.URL)      // 与二进制同一个 HTTPS 通道
	want, ok := sums[strings.ToLower(asset.Name)]
	if !ok { ... "已拒绝自动升级" }
	local := filepath.Join(dir, safeLocalName(asset.Name))
	written, err := downloadTo(ctx, client, asset.URL, local, opts.maxDownloadBytes())
	if err := verifySHA256(local, want); err != nil { ... }
```

**已确认做对的部分**（不是问题，记下来免得重复报）：哈希**确实在验**，缺 `SHA256SUMS` 或缺条目时**拒绝**升级；下载走 `.part` + `Sync` + `Rename`；`replaceExecutable` 失败会回滚（`replace.go:35-66`）；还有可执行文件魔数校验（`download.go:216-239`）。

**问题**：`SHA256SUMS` 与二进制来自同一次 TLS 会话、同一信任根，没有签名（minisign/cosign）也没有把摘要编进二进制。因此它防的是"下载被截断/被代理换包"，防不了"发布账户被接管"或"证书链被绕过"。另外 `asset.URL` / `checksumAsset.URL` 直接取自 API 响应（`check.go:94-96`），没有校验 host 必须是 `github.com`/`objects.githubusercontent.com`。

**触发/影响**：中间人或发布账户被接管后，可让本机把攻击者的二进制替换成正在运行的程序（用户级代码执行，持久）。**未实测**（需要证书或 GitHub 侧失守，属于信任边界之外）。

**建议修法**：发布时对 `SHA256SUMS` 做签名（cosign/minisign，公钥编进二进制），`Apply` 里先验签再比对摘要；`Apply` 里加一条 host 白名单断言。

---

### SEC-07 [P2] 请求体上限缺两处，`http.Server` 无超时

**位置**：`internal/gui/gui.go:204`、`:785`、`:1126`

**代码证据**

```go
	httpSrv := &http.Server{Handler: mux}          // 204：无 ReadHeaderTimeout / ReadTimeout / IdleTimeout / WriteTimeout
```

```go
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {   // 785  (/api/llm POST)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {   // 1126 (/api/preset POST)
```

其它写接口都用了 `http.MaxBytesReader`（`settings.go:238`、`manifest_add.go:33`、`import_url.go:35`），`/api/toollist/import` 用了 `io.LimitReader(r.Body, 1<<20)`（`gui.go:593`）—— 只有这两个漏了。

**触发/影响**：局域网客户端可 POST 无上限 JSON 撑爆内存；慢速发头可长期占住连接（`--lan` 时是真正的 Slowloris 面；回环模式影响小）。

**建议修法**：两处套 `http.MaxBytesReader(w, r.Body, 32<<10)`；`http.Server` 加 `ReadHeaderTimeout: 10*time.Second, IdleTimeout: 60*time.Second`。

---

### SEC-08 [P2] 昂贵操作无速率/并发上限；SSE 运行持全局锁且不可取消

**位置**：`internal/gui/gui.go:1349-1372`、`:900-1020`（搜索）、`icons.go:89-186`（图标）

**代码证据**

```go
	s.mu.Lock()                 // 1349：整个 run 期间持有
	defer s.mu.Unlock()
	...
	runCtx := context.WithoutCancel(r.Context())   // 1372：页面关了也不停
```

```go
	for _, c := range candidates { ... go func(...) { sr.Search(r.Context(), q) }(...) }   // 每次搜索最多 3 个子进程
```

**触发/影响**
- 一条卡住的 `npm install`（网络阻塞）会永久占住 `s.mu`，之后所有装卸请求排队，界面停在"已完成 0 / 共 N 项"，且**没有任何取消入口**（`WithoutCancel` 是刻意的可靠性设计，但没有配套的停止按钮/接口）。
- `/api/search` 每个请求最多起 3 个 `winget/npm/gh` 子进程（`winget search` 本身 5-13 秒）；`/api/icon` 每个请求最多几十次外网抓取（`iconSlugs` 约 6 个候选 × 3 个图标源，再加 Iconify 搜索与候选下载，`icons.go:130-169`、`icons_search.go:109-130`）+ 落盘；`/api/explain` 每次是一次计费 LLM 调用；`/api/health` 每次拉起 `winget list`。都没有速率限制。
- 图标缓存目录会随请求增长：`markIconMiss` 对每个候选 slug 写一个文件（`icons.go:331-336`），`searchIconMarkerPath` 又按 `id` 写一个（`icons_search.go:297-302`）—— 一个不断换 `id` 的客户端可以无上限地造小文件。

**建议修法**：给 `/api/icon`、`/api/search`、`/api/explain` 加进程级 `golang.org/x/time/rate` 限流；`s.mu` 换成"队列长度 1 + 明确的 409"；`runCtx` 改由 `server` 持有的可取消 context，并加 `POST /api/run/cancel`。

---

### SEC-09 [P2] `sis residue --purge` 的保护名单不覆盖 `%PROGRAMDATA%` 下的厂商公共目录

**位置**：`internal/residue/residue.go:48-87`、`remove.go:18-23`、`:100-106`

**代码证据**

```go
	case "windows":
		add(os.Getenv("LOCALAPPDATA"))
		add(os.Getenv("APPDATA"))
		add(os.Getenv("PROGRAMDATA"))      // ← 根目录之一
```

```go
var protectedNames = map[string]bool{
	"desktop": true, ..., "programdata": true, "users": true, "appdata": true,
}
```

保护名单只检查**相对扫描根之后**的部分（注释说明了原因），而 `PROGRAMDATA` 被当成了根，于是 `C:\ProgramData\Microsoft`、`C:\ProgramData\Package Cache`、`C:\ProgramData\Google` 的相对路径分别是 `Microsoft` / `Package Cache` / `Google`，**都不在名单里**。匹配是"清单 ID 归一化后完全相等"（`matchToken`，`residue.go:173-180`），所以需要一个 ID 归一化后恰好等于目录名（例如清单里写 `- id: microsoft`，或 `- id: package.cache`，因为 `normalize` 会去掉点）。

**触发/影响**：`sis residue --purge`（要手输「删除残留」确认）会把这些公共目录整个删掉，影响本机所有用户的安装/更新数据。属于"用户看得见但仍可能按下去"的破坏面，且**仅 CLI**，不在 GUI 攻击面内。

**建议修法**：`DefaultRoots` 不再把 `PROGRAMDATA` 当根（改为只扫其下已知的应用目录），或把 `Microsoft`、`Package Cache`、`regid.*`、各常见厂商目录加进保护名单；`unsafeReason` 增加"深度必须 ≥2"的硬约束（注释里写了，代码里没有）。

---

### SEC-10 [P3] `llm.json` 的 `0600` 在 Windows 上不生效；`/api/llm` 回传 key 的前后 4 位

**位置**：`internal/llm/llm.go:61-71`、`:94-101`；`internal/gui/gui.go:760-765`

**代码证据**

```go
	return os.WriteFile(p, data, 0o600)     // Windows 上 perm 只影响只读位，ACL 继承自 %APPDATA%
```

```go
	return k[:4] + strings.Repeat("•", len(k)-8) + k[len(k)-4:]   // 前后各 4 位明文
```

**影响**：文件的真实权限由 `%APPDATA%` 的继承 ACL 决定（默认只给本用户，所以实际暴露有限，但"0600"这个保证是假的）；任何能访问 `/api/llm` 的客户端都能拿到 key 的 8 个字符（SEC-01 场景）。**未实测** Windows ACL 的实际继承结果。

**建议修法**：Windows 上用 `golang.org/x/sys/windows` 的 `SetNamedSecurityInfo` 显式设成仅当前用户；`MaskedKey` 改成只回 `sk-••••`（不保留尾部）。

---

### SEC-11 [P3] 纯 TXT 清单追加时 ID 未净化，换行可注入额外条目

**位置**：`internal/manifest/write.go:48-56`；`internal/gui/manifest_add.go:37-41`

**代码证据**

```go
	if !isYAMLManifest([]byte(text)) {
		// 纯文本清单：一行一个 ID。
		line := pkg.ID                       // ← 原样写入
		return text + line + "\n", nil
	}
```

```go
	id := strings.TrimSpace(body.ID)         // 只去掉首尾空白，内部换行保留
```

YAML 分支走 `quoteYAML`（会转义 `\n`、`:`、`#`），所以只有"纯 TXT 清单"这个分支受影响；`/api/manifest/add` 是唯一入口，需要同源通道（SEC-01/SEC-04）。

**影响**：可往用户的清单文件里多塞几个包 ID，之后用户自己点安装时被装上。破坏面小（要同源，且只能追加清单行）。

**建议修法**：`id` 里出现任何控制字符（`\n\r\t`）就 400；TXT 分支也走一次 `quoteYAML`。

---

## 已检查、确认不构成缺陷的项

| 项 | 结论与证据 |
|---|---|
| 命令注入 | 全部子进程走 `execx.Command` + argv 切片，没有任何 shell 拼接（`winget.go:537`、`homebrew.go:497`、`npm.go:152`）；PowerShell 快捷方式用环境变量传参而非拼脚本（`shortcut_windows.go:73-83`）。`ids`/`kind`/`proxy` 都是单个 argv 元素，不会拆词。brew 侧 `brew install <id>` 接受 URL/本地路径时理论上可装任意 formula（macOS 上的额外代码执行路径），但同样受 SEC-01/SEC-04 的前置限制，并入 SEC-01 的影响面，不单列。 |
| YAML 反序列化 | `toollist.Parse` / `manifest.ParseManifest` 都反序列化到具体 struct，没有 `interface{}` 目标；`yaml.v3` 自带 alias 展开上限。未发现可构造的 RCE 面。 |
| `Content-Disposition` | 唯一的出口 `/api/toollist/export` 走 `safeFilename`（`gui.go:648-649`，正则之外还做了字符白名单 + 长度上限）；页面里的 `download="${esc(c.id)}.yaml"` 也已转义。 |
| 图标缓存文件名 | `iconCachePath` = `sha1(slug)`，slug 归一化为 `[a-z0-9-]`；marker 走 `sanitizeFileName`（`icons.go:241-256`）。无可穿越的文件名。 |
| 预设文件名 | `preset.validName` 拒绝路径分隔符与首尾空格，`Path()` 只拼 `name + ".yaml"`，无穿越。（Windows 保留设备名如 `CON` 会写出一个"假成功"，那是健壮性 bug，不是安全问题。） |
| 密钥进日志 | `internal/log/redact.go` 覆盖 `--api-key` / `Bearer` / `sk-` / `key=value` 四类形状，`root.go:115` 的 argv 记录会被 `Redact` 处理；GUI 各 handler 不打印 key。 |
| 自更新的原子性 | 见 SEC-06 的"已确认做对"部分：`.part` + fsync + rename、失败回滚、魔数校验、缺校验和即拒绝。 |
| `llm.json` 回传 | `/api/settings` 不含 key；`/api/health` 只回 `configured` 与 `model`；`/api/llm` 回的是掩码值（见 SEC-10）。 |

## 附：本次验证命令

```powershell
$env:GOPROXY="https://goproxy.cn,direct"; $env:GOTOOLCHAIN="local"
go build ./...      # exit 0
go vet ./...        # exit 0
go test ./internal/gui ./internal/update ./internal/log ./internal/toollist   # ok
```
