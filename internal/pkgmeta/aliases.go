package pkgmeta

// aliases 是「不带发布者」的备用键。
//
// 有些包的 ID 带着发布者前缀，而发布者会变（Gyan.FFmpeg → BtbN.FFmpeg，
// Gyan.FFmpeg → FFmpeg.FFmpeg），用软件名兜底比用完整 ID 更耐用；也用来补上
// 主表里遗漏、但软件本身很常见的条目。
//
// 查找顺序：完整 ID → 软件名（ID 最后一段）→ 都没有再按 ID 推导显示名。
var aliases = map[string]Entry{
	// —— 影音与创作 ——
	"ffmpeg":    {Name: "FFmpeg", Purpose: "音视频格式转换与压制工具，很多播放器、剪辑软件都依赖它"},
	"handbrake": {Name: "HandBrake", Purpose: "把视频转成体积更小或适配设备的格式，免费开源"},
	"obsstudio": {Name: "OBS Studio", Purpose: "录屏与直播推流工具，免费开源，主播和录课都用它"},
	"blender":   {Name: "Blender", Purpose: "免费开源的三维建模、动画与渲染软件"},
	"vlc":       {Name: "VLC", Purpose: "几乎什么格式都能播的播放器，不用装解码包"},

	// —— 系统与工具 ——
	"everything":       {Name: "Everything", Purpose: "瞬间搜到电脑里任何文件，比系统自带搜索快得多"},
	"potplayer":        {Name: "PotPlayer", Purpose: "Windows 上的本地视频播放器，兼容格式多、占用低"},
	"7zip":             {Name: "7-Zip", Purpose: "免费开源的压缩解压工具，支持 7z、zip、rar 等格式"},
	"powershell":       {Name: "PowerShell", Purpose: "微软的命令行与脚本环境，比 CMD 强得多"},
	"windows-terminal": {Name: "Windows Terminal", Purpose: "微软的多标签终端，可同时开多个命令行窗口"},

	// —— 通讯与协作 ——
	"telegramdesktop": {Name: "Telegram", Purpose: "跨平台即时通讯软件，支持超大群组与频道"},
	"wechat":          {Name: "微信", Purpose: "腾讯的即时通讯软件，国内工作与生活的主力沟通工具"},
}
