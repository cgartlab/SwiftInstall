//go:build gui

package desktop

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/bootlog"
	"github.com/cgartlab/SwiftInstall/internal/gui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// protocolLink 从启动参数里找出 sis:// 链接。
//
// 双击启动是 `app`；网页唤起是 `app "sis://import?url=..."`。
func protocolLink(args []string) string {
	for _, a := range args {
		if strings.HasPrefix(strings.ToLower(a), "sis://") {
			return a
		}
	}
	return ""
}

// Available reports whether this build can open a window.
func Available() bool { return true }

func run(ctx context.Context, opts gui.Options) error {
	defer bootlog.Catch()
	bootlog.Mark("desktop.run: start")
	// 窗口用系统自带的 WebView2 渲染。极少数精简版 / 未更新的系统上没有这个
	// 运行时，Wails 会直接失败——用户看到的只有"点了没反应"，不知道缺什么。
	// 所以在建窗口之前先查一次，缺了就明说并给出安装入口。
	if !webView2Installed() {
		bootlog.Mark("desktop.run: WebView2 运行时缺失")
		askOpenURL("需要 Microsoft Edge WebView2 运行时",
			"SwiftInstall 的窗口使用系统自带的 WebView2 渲染界面（所以安装包很小，"+
				"不额外打包浏览器）。\n\n这台机器上没找到 WebView2 运行时。\n\n"+
				"要点「是」打开微软官方下载页安装吗？装好后重新打开 SwiftInstall 即可。",
			webView2URL)
		return fmt.Errorf("缺少 Microsoft Edge WebView2 运行时")
	}

	// 已经在跑就把现有窗口叫到前台，不再开第二个。
	// 没有这一步，用户在开始菜单连点两次会静默多开一个窗口，看起来像"点了没反应"。
	if !claimSingleInstance("SwiftInstall") {
		return nil
	}

	// The window and the browser show the very same handler, so a route or a
	// payload can never exist in one and be missing from the other.
	// Embedded 告诉请求守卫：这个 handler 由系统 webview 渲染，页面来源是
	// http://wails.localhost，只有这一种形态才认那个主机名。
	opts.Embedded = true
	h, err := gui.NewHandler(opts)
	if err != nil {
		return err
	}

	app := application.New(application.Options{
		Name:        "SwiftInstall",
		Description: "把新电脑配成你想要的样子",
		// 内嵌的同一份 app.ico：托盘用它，这里给「关于」对话框用。
		Icon:   trayIcon,
		Assets: application.AssetOptions{Handler: h},
		Windows: application.WindowsOptions{
			// 有了托盘，关窗只是收起来——进程留着，托盘图标还在。
			// 真正退出走托盘菜单里的「退出」。
			DisableQuitOnLastWindowClosed: true,
			// Windows 上 Wails 的 setIcon 是空实现，标题栏与任务栏拿到的是窗口类
			// 默认图标（一个通用占位图）。这里借消息循环的钩子拿到 HWND，自己设。
			WndProcInterceptor: func(hwnd uintptr, _ uint32, _, _ uintptr) (uintptr, bool) {
				applyWindowIcon(hwnd)
				return 0, false
			},
		},
	})

	bootlog.Mark("desktop.run: creating window")
	// 网页上的「导入这份清单」会以 sis://import?url=... 唤起我们。
	// 把链接交给首屏页面，由它调用导入接口——这样导入逻辑只有一份，
	// 不需要在启动流程里再写一遍。
	startURL := "/"
	if link := protocolLink(os.Args[1:]); link != "" {
		bootlog.Mark("desktop.run: 协议链接 %s", link)
		startURL = "/?import=" + url.QueryEscape(link)
	}
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "SwiftInstall",
		Width:  1180,
		Height: 820,
		URL:    startURL,
	})

	// 托盘 + 关窗收起来。退出只能走托盘菜单，避免「关不掉」的困惑。
	quitting := &atomicBool{}
	setupTray(app, win, quitting)
	closeToTray(win, quitting)

	// A double-click hands the process a console nobody asked for; take it away
	// once the window is up. From a terminal it stays, because it is the
	// terminal the user is typing in.
	hideOwnConsole()

	// Ctrl+C in the terminal ends the window, as it ends the server in web mode.
	go func() {
		<-ctx.Done()
		app.Quit()
	}()

	if err := app.Run(); err != nil {
		return fmt.Errorf("桌面窗口启动失败: %w", err)
	}
	return nil
}
