//go:build gui

package desktop

import (
	_ "embed"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed assets/app.ico
var trayIcon []byte

// setupTray 装上系统托盘。
//
// 桌面程序关掉窗口就退出，用户下次还得去开始菜单找——很多人会把这类工具
// 一直开着（装完软件、等一会儿再装下一批）。托盘让「关窗」变成「收起来」，
// 并且给一个明确的「退出」。
func setupTray(app *application.App, win application.Window, quitting *atomicBool) {
	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("SwiftInstall — 把新电脑配成你想要的样子")
	tray.SetLabel("SwiftInstall")

	menu := app.NewMenu()
	menu.Add("打开 SwiftInstall").OnClick(func(ctx *application.Context) {
		win.Show()
		win.Focus()
	})
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(ctx *application.Context) {
		quitting.set(true)
		app.Quit()
	})
	tray.SetMenu(menu)

	// 点托盘图标就把窗口叫出来（Windows 上习惯是单击）。
	tray.OnClick(func() {
		win.Show()
		win.Focus()
	})
}

// closeToTray 让关闭按钮变成「收进托盘」，而不是退出。
//
// 必须给一个真的退出入口（托盘菜单里的「退出」），否则用户会以为程序关不掉。
func closeToTray(win application.Window, quitting *atomicBool) {
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.get() {
			return
		}
		e.Cancel()
		win.Hide()
	})
}
