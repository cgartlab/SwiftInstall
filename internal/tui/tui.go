// Package tui implements the interactive, keyboard-driven terminal interface
// for SwiftInstall (`sis tui`).
//
// The design goal is a calm, single-screen product: one framed list of
// packages grouped by category, a quiet near-monochrome palette with a single
// soft accent, hairline framing and a persistent keybinding bar. Nothing on
// screen competes for attention; the terminal width is respected and status
// probing happens entirely off the UI thread.
package tui

import (
	"fmt"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
	tea "github.com/charmbracelet/bubbletea"
)

// Options is the complete input for the TUI. The CLI resolves the manifest,
// backend and effective settings before calling Run.
type Options struct {
	Manifest   *manifest.Manifest
	Source     string
	Backend    backend.Backend
	Proxy      string
	RetryCount int
	RetryDelay int
	NoColor    bool
}

// Run starts the interactive program and blocks until the user quits.
func Run(opts Options) error {
	if opts.Manifest == nil {
		return fmt.Errorf("未提供清单（manifest 为 nil）")
	}
	// 非终端下直接拒绝，别让它挂住。
	//
	// 实测：`sis tui < NUL`（管道、重定向、CI 里都是这个形状）会**永久挂起**
	// ——没有任何输出、没有提示、Ctrl+C 之外没有出路。全屏界面拿不到按键就
	// 永远等下去，而用户看到的只是一个卡住的进程。
	// 安装/卸载早就有「非交互必须显式 --yes」的守卫，TUI 这一条漏了。
	if !StdinIsConsole() {
		return fmt.Errorf(
			"交互界面需要终端：当前标准输入不是终端（管道、重定向或 CI）。\n\n" +
				"下一步：在真正的终端里运行 `sis tui`；只想看计划就运行 `sis install --dry-run`；" +
				"脚本里批量安装用 `sis install --yes`")
	}

	m := newModel(opts)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("交互界面启动失败: %w", err)
	}
	return nil
}
