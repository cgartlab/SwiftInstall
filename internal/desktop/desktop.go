//go:build desktop

// Package desktop hosts the SwiftInstall GUI inside a native macOS window.
//
// 设计要点（与 Magpie 同一路线）：
//   - 一个二进制双身份：从 .app 启动是 GUI，从终端带子命令是 CLI。
//   - 不监听端口：把 gui.NewHandler() 直接挂到 WebView 的资源服务上，
//     因此没有 localhost 端口、没有 CORS、没有可被局域网访问的面。
//   - 业务逻辑全在 internal/*，本包只做「窗口 + 菜单 + 系统集成」。
package desktop

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

// Options configures the native window.
type Options struct {
	Title   string
	Version string
	Handler http.Handler
}

// App is the Wails application object. Kept minimal for now; native
// integrations (file drop, notifications, deep links) attach here later.
type App struct {
	ctx context.Context
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// Run starts the native window and blocks until the app quits.
func Run(o Options) error {
	if o.Title == "" {
		o.Title = "SwiftInstall"
	}
	app := &App{}

	return wails.Run(&options.App{
		Title:            o.Title,
		Width:            1280,
		Height:           840,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: &options.RGBA{R: 247, G: 245, B: 241, A: 1},
		AssetServer:      &assetserver.Options{Handler: debugWrap(o.Handler)},
		OnStartup:        app.startup,
		Menu:             menu.NewMenuFromItems(menu.AppMenu(), menu.EditMenu(), menu.WindowMenu()),
		Mac: &mac.Options{
			// 隐藏系统标题栏、保留红绿灯，由前端 titlebar 承担标题；
			// 前端检测 window.runtime 后补左侧留白避让红绿灯。
			TitleBar: mac.TitleBarHiddenInset(),
			About: &mac.AboutInfo{
				Title:   o.Title,
				Message: "批量软件安装器\n" + o.Version,
			},
		},
	})
}

// debugWrap logs requests when SIS_DEBUG_REQUESTS=1. It exists so the native
// shell can be verified without screen-recording permission: if the WebView
// loaded the app, we see the page and API requests here.
func debugWrap(h http.Handler) http.Handler {
	if os.Getenv("SIS_DEBUG_REQUESTS") != "1" {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		os.Stderr.WriteString("[webview] " + r.Method + " " + r.URL.Path + " " + time.Since(start).Round(time.Millisecond).String() + "\n")
	})
}
