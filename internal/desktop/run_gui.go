//go:build gui

package desktop

import (
	"context"
	"fmt"

	"github.com/cgartlab/SwiftInstall/internal/bootlog"
	"github.com/cgartlab/SwiftInstall/internal/gui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Available reports whether this build can open a window.
func Available() bool { return true }

func run(ctx context.Context, opts gui.Options) error {
	defer bootlog.Catch()
	bootlog.Mark("desktop.run: start")
	// 已经在跑就把现有窗口叫到前台，不再开第二个。
	// 没有这一步，用户在开始菜单连点两次会静默多开一个窗口，看起来像"点了没反应"。
	if !claimSingleInstance("SwiftInstall") {
		return nil
	}

	// The window and the browser show the very same handler, so a route or a
	// payload can never exist in one and be missing from the other.
	h, err := gui.NewHandler(opts)
	if err != nil {
		return err
	}

	app := application.New(application.Options{
		Name:        "SwiftInstall",
		Description: "把新电脑配成你想要的样子",
		Assets:      application.AssetOptions{Handler: h},
		Windows: application.WindowsOptions{
			// Closing the window ends the app: there is no tray yet, so
			// keeping the process alive would leave it invisible.
			DisableQuitOnLastWindowClosed: false,
		},
	})

	bootlog.Mark("desktop.run: creating window")
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "SwiftInstall",
		Width:  1180,
		Height: 820,
		URL:    "/",
	})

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
