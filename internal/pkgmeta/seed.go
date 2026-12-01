package pkgmeta

// seed 是内置的中文元数据：包管理器 ID → 展示信息。
//
// key 一律小写，因为 winget 与 Homebrew 的标识符大小写不一致，
// 查找时统一转小写比较（见 lookup 的实现，另一个文件）。
var seed = map[string]Entry{
	// ========== Windows / winget ==========

	// —— 系统与办公 ——
	"9pktq5699m62":                     {Name: "iCloud", Purpose: "在 Windows 上同步和访问 iCloud 照片、文件与密码"},
	"microsoft.office":                 {Name: "Microsoft Office", Purpose: "微软办公套件，包含 Word、Excel 和 PowerPoint"},
	"microsoft.powershell":             {Name: "PowerShell", Purpose: "Windows 内置的高级命令行与脚本工具，可批量处理任务"},
	"microsoft.windowsterminal":        {Name: "Windows Terminal", Purpose: "Windows 官方终端，用标签页管理多个命令行窗口"},
	"microsoft.powertoys":              {Name: "PowerToys", Purpose: "Windows 官方增强工具集，补上分屏、批量改名等系统缺失的功能"},
	"voidtools.everything":             {Name: "Everything", Purpose: "瞬间搜到电脑里任何文件，比系统搜索快得多"},
	"7zip.7zip":                        {Name: "7-Zip", Purpose: "免费的文件压缩解压工具，几乎支持所有压缩格式"},
	"klocman.bulkcrapuninstaller":      {Name: "Bulk Crap Uninstaller", Purpose: "批量卸载软件并清理残留，比系统卸载更干净"},
	"eassos.diskgenius":                {Name: "DiskGenius", Purpose: "硬盘分区管理与数据恢复工具，可修复磁盘问题"},
	"cpuid.cpu-z":                      {Name: "CPU-Z", Purpose: "免费查看 CPU、主板、内存等硬件详细参数"},
	"finalwire.aida64.extreme":         {Name: "AIDA64 Extreme", Purpose: "硬件检测与性能测试工具，可看温度和跑分"},
	"taiizor.trayperformance":          {Name: "PerformanceTray", Purpose: "在系统托盘显示 CPU 和内存占用的小工具"},
	"zhongyang219.trafficmonitor.full": {Name: "TrafficMonitor", Purpose: "在任务栏实时显示网速和 CPU、内存占用"},
	"xanderfrangos.twinkletray":        {Name: "Twinkle Tray", Purpose: "用小滑块调节外接显示器的亮度，支持多屏分别控制"},
	"daum.potplayer":                   {Name: "PotPlayer", Purpose: "轻量好用的视频播放器，几乎什么格式都能播"},
	"zentraedi.zspace":                 {Name: "极空间", Purpose: "极空间私有云网盘客户端，随时存取家里的文件"},
	"rime.weasel":                      {Name: "小狼毫输入法", Purpose: "可高度自定义的中文输入法，支持多种输入方案"},
	"google.chrome":                    {Name: "Google Chrome", Purpose: "谷歌浏览器，上网快、扩展插件丰富"},
	"mozilla.firefox":                  {Name: "Mozilla Firefox", Purpose: "火狐浏览器，注重隐私的网页浏览器"},

	// —— 开发 ——
	"git.git":                               {Name: "Git", Purpose: "命令行版本控制工具，下载和管理代码仓库"},
	"microsoft.visualstudiocode":            {Name: "Visual Studio Code", Purpose: "微软出品的免费代码编辑器，插件生态丰富"},
	"openjs.nodejs":                         {Name: "Node.js", Purpose: "运行 JavaScript 程序的运行环境，前端开发必备"},
	"python.python":                         {Name: "Python", Purpose: "Python 编程语言的运行环境，很多脚本要靠它运行"},
	"github.githubdesktop":                  {Name: "GitHub Desktop", Purpose: "图形界面的代码同步工具，点点鼠标就能提交和推送"},
	"google.platformtools":                  {Name: "Android Platform Tools", Purpose: "安卓手机调试刷机用的官方命令行工具集"},
	"filosottile.mkcert":                    {Name: "mkcert", Purpose: "给本地网站生成可信的 HTTPS 证书，开发调试用"},
	"genymobile.scrcpy":                     {Name: "scrcpy", Purpose: "把安卓手机画面投到电脑，用鼠标键盘直接操作"},
	"neovim.neovim":                         {Name: "Neovim", Purpose: "在终端里使用的高可配置文本编辑器，程序员常用"},
	"burntsushi.ripgrep.msvc":               {Name: "ripgrep", Purpose: "超快的文本搜索工具，能在大量文件里秒查关键词"},
	"jqlang.jq":                             {Name: "jq", Purpose: "命令行里筛选和整理 JSON 数据的轻量工具"},
	"sharkdp.fd":                            {Name: "fd", Purpose: "找文件更快的命令行工具，比系统搜索省事"},
	"starship.starship":                     {Name: "Starship", Purpose: "跨终端的命令行提示符美化工具，装完就生效"},
	"jandedobbeleer.ohmyposh":               {Name: "Oh My Posh", Purpose: "给命令行提示符加主题和图标，让终端更好看"},
	"docker.dockerdesktop":                  {Name: "Docker Desktop", Purpose: "把软件和运行环境打包成容器运行，开发常用"},
	"microsoft.visualstudio.2022.community": {Name: "Visual Studio 2022", Purpose: "微软免费的全功能开发工具，写桌面和网页程序"},
	"jetbrains.toolbox":                     {Name: "JetBrains Toolbox", Purpose: "统一安装和更新 JetBrains 系列开发工具"},
	"postman.postman":                       {Name: "Postman", Purpose: "调试和测试网络接口的图形工具，开发常用"},
	"unity.unityhub":                        {Name: "Unity Hub", Purpose: "安装和切换 Unity 游戏引擎版本的启动器"},
	"fontforge.fontforge":                   {Name: "FontForge", Purpose: "免费的字体编辑软件，可以自己改字和造字"},
	"ndd.notepad--":                         {Name: "Notepad--", Purpose: "轻量文本编辑器，打开大文件比记事本更稳"},
	"nepnep.neofetch-win":                   {Name: "Neofetch", Purpose: "在终端里用字符画展示电脑配置和系统信息"},

	// —— 设计 ——
	"ogdesign.eagle":           {Name: "Eagle", Purpose: "设计师用的图片素材管理工具，按标签整理灵感图"},
	"bytedance.jianyingprocls": {Name: "剪映专业版", Purpose: "免费易用的视频剪辑软件，字幕和特效都很省事"},
	"figma.figma":              {Name: "Figma", Purpose: "在线界面设计与协作工具，多人可同时改一份稿"},
	"kde.krita":                {Name: "Krita", Purpose: "开源免费的绘画软件，适合插画和动画创作"},
	"wacom.wacomtabletdriver":  {Name: "Wacom 数位板驱动", Purpose: "手绘板驱动，装上后数位板才能在电脑上正常使用"},

	// —— 网络与同步 ——
	"syncthing.syncthing":         {Name: "Syncthing", Purpose: "在多台设备之间自动同步文件，不用上传到云端"},
	"clashvergerev.clashvergerev": {Name: "Clash Verge Rev", Purpose: "图形界面的网络代理客户端，可订阅和切换规则"},
	"karingx.karing":              {Name: "Karing", Purpose: "图形界面的代理客户端，支持多种协议和订阅"},

	// —— 通讯 ——
	"telegram.telegramdesktop": {Name: "Telegram", Purpose: "跨平台即时通讯软件，聊天记录在多设备同步"},
	"tencent.tim":              {Name: "TIM", Purpose: "腾讯出品的办公版 QQ，聊天和文档协作更清爽"},
	"tencent.wechat.universal": {Name: "微信", Purpose: "微信电脑版，聊天、传文件和刷朋友圈都能用"},

	// —— 知识管理 ——
	"eusoft.eudic":      {Name: "欧路词典", Purpose: "支持划词翻译和离线词典的英语学习工具"},
	"calibre.calibre":   {Name: "Calibre", Purpose: "电子书管理工具，能转格式并推送到阅读器"},
	"notion.notion":     {Name: "Notion", Purpose: "笔记与项目管理工具，文档和待办放在一起"},
	"obsidian.obsidian": {Name: "Obsidian", Purpose: "本地保存的笔记软件，笔记之间可互相链接"},
	"rssnext.folo":      {Name: "Folo", Purpose: "AI 阅读器，集中订阅你关注的网站更新"},

	// —— AI ——
	"upscayl.upscayl": {Name: "Upscayl", Purpose: "用 AI 把模糊的小图放大成高清大图"},

	// —— 影音、游戏与会议 ——
	"netease.cloudmusic": {Name: "网易云音乐", Purpose: "网易云音乐客户端，在线听歌和本地播放"},
	"spotify.spotify":    {Name: "Spotify", Purpose: "海外音乐流媒体客户端，海量歌曲在线收听"},
	"anki.anki":          {Name: "Anki", Purpose: "间隔重复记忆卡片软件，用来背单词和知识点"},
	"valve.steam":        {Name: "Steam", Purpose: "Steam 游戏平台，购买、下载和启动游戏"},
	"discord.discord":    {Name: "Discord", Purpose: "面向游戏和兴趣社群的语音文字聊天软件"},
	"zoom.zoom":          {Name: "Zoom", Purpose: "多人视频会议软件，开会和网课都用它"},

	// ========== macOS / Homebrew ==========

	// —— 开发 ——
	"git":                {Name: "Git", Purpose: "命令行版本控制工具，下载和管理代码仓库"},
	"gh":                 {Name: "GitHub CLI", Purpose: "GitHub 官方命令行工具，管理仓库和提交合并请求"},
	"python@3.12":        {Name: "Python 3.12", Purpose: "Python 编程语言的运行环境，很多脚本要靠它运行"},
	"node":               {Name: "Node.js", Purpose: "运行 JavaScript 程序的运行环境，前端开发必备"},
	"go":                 {Name: "Go", Purpose: "Go 语言的开发与运行环境，常用于写网络服务"},
	"rustup":             {Name: "Rustup", Purpose: "安装和切换 Rust 编程语言版本的官方工具"},
	"neovim":             {Name: "Neovim", Purpose: "在终端里使用的高可配置文本编辑器，程序员常用"},
	"ripgrep":            {Name: "ripgrep", Purpose: "超快的文本搜索工具，能在大量文件里秒查关键词"},
	"jq":                 {Name: "jq", Purpose: "命令行里筛选和整理 JSON 数据的轻量工具"},
	"fd":                 {Name: "fd", Purpose: "找文件更快的命令行工具，比系统搜索省事"},
	"starship":           {Name: "Starship", Purpose: "跨终端的命令行提示符美化工具，装完就生效"},
	"docker":             {Name: "Docker", Purpose: "用命令行管理容器的工具，开发和部署常用"},
	"visual-studio-code": {Name: "Visual Studio Code", Purpose: "微软出品的免费代码编辑器，插件生态丰富"},
	"iterm2":             {Name: "iTerm2", Purpose: "macOS 上功能强大的终端，可分屏、搜索和自定义"},

	// —— 效率工具 ——
	"raycast":         {Name: "Raycast", Purpose: "Mac 启动器，一键启动应用、搜文件和扩展"},
	"rectangle":       {Name: "Rectangle", Purpose: "用快捷键把 Mac 窗口快速分屏排列的工具"},
	"arc":             {Name: "Arc", Purpose: "重新设计标签页的浏览器，按空间整理网页"},
	"stats":           {Name: "Stats", Purpose: "在菜单栏显示 CPU、内存和网速的监控工具"},
	"appcleaner":      {Name: "AppCleaner", Purpose: "卸载应用时一并清理关联文件的工具"},
	"keka":            {Name: "Keka", Purpose: "Mac 上的压缩解压工具，支持多种压缩格式"},
	"hidden-bar":      {Name: "Hidden Bar", Purpose: "一键隐藏菜单栏不常用的图标，让顶部更整洁"},
	"jordanbaird-ice": {Name: "Ice", Purpose: "管理菜单栏图标，隐藏用不到的部分"},
	"monitorcontrol":  {Name: "MonitorControl", Purpose: "用键盘直接调节外接显示器的亮度和音量"},
	"latest":          {Name: "Latest", Purpose: "检查并一键更新 Mac 上已安装的软件"},
	"alt-tab":         {Name: "AltTab", Purpose: "让 Mac 像 Windows 一样用快捷键切换窗口"},
	"shottr":          {Name: "Shottr", Purpose: "轻量截图工具，支持标注、测量和滚动截图"},
	"mos":             {Name: "Mos", Purpose: "让外接鼠标在 Mac 上滚动更顺滑的工具"},
	"betterdisplay":   {Name: "BetterDisplay", Purpose: "让外接显示器更清晰，可调分辨率和缩放"},
	"linearmouse":     {Name: "LinearMouse", Purpose: "精细调节鼠标滚动手感和指针速度的小工具"},

	// —— 设计与创作 ——
	"figma":     {Name: "Figma", Purpose: "在线界面设计与协作工具，多人可同时改一份稿"},
	"krita":     {Name: "Krita", Purpose: "开源免费的绘画软件，适合插画和动画创作"},
	"eagle":     {Name: "Eagle", Purpose: "设计师用的图片素材管理工具，按标签整理灵感图"},
	"upscayl":   {Name: "Upscayl", Purpose: "用 AI 把模糊的小图放大成高清大图"},
	"fontforge": {Name: "FontForge", Purpose: "免费的字体编辑软件，可以自己改字和造字"},

	// —— 知识与阅读 ——
	"obsidian": {Name: "Obsidian", Purpose: "本地保存的笔记软件，笔记之间可互相链接"},
	"notion":   {Name: "Notion", Purpose: "笔记与项目管理工具，文档和待办放在一起"},
	"calibre":  {Name: "Calibre", Purpose: "电子书管理工具，能转格式并推送到阅读器"},

	// —— 通讯与娱乐 ——
	"telegram": {Name: "Telegram", Purpose: "跨平台即时通讯软件，聊天记录在多设备同步"},
	"wechat":   {Name: "微信", Purpose: "微信 Mac 版，聊天、传文件和看朋友圈"},
	"steam":    {Name: "Steam", Purpose: "Steam 游戏平台，购买、下载和启动游戏"},

	// —— 网络与同步 ——
	"syncthing":       {Name: "Syncthing", Purpose: "在多台设备之间自动同步文件，不用上传到云端"},
	"clash-verge-rev": {Name: "Clash Verge Rev", Purpose: "图形界面的网络代理客户端，可订阅和切换规则"},
}
