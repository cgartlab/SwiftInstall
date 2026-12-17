package backend

import (
	"context"
	"errors"
)

// ErrUnavailable 表示这台机器上没有可用的包管理器。
//
// 单独成类型是为了让调用方能区分「这次失败，值得再试一次」和「根本没有工具，
// 再试一百次也一样」——引擎据此跳过重试（否则用户要对着转圈等满三次重试）。
type ErrUnavailable struct{ Reason string }

func (e *ErrUnavailable) Error() string { return e.Reason }

// IsUnavailable 判断错误是不是「这台机器没有包管理器」。
func IsUnavailable(err error) bool {
	var target *ErrUnavailable
	return errors.As(err, &target)
}

// Unsupported 是一个「什么都不做、但每次都把原因说清楚」的后端。
//
// 存在的理由：界面的用途不只是安装。一台没有 winget 的 Windows、或者一台
// Linux（README 把 `sis web` 推荐给 WSL 和服务器），仍然能显示清单、看体检
// 报告、查这个软件是什么。以前的 GUI 启动路径先要一个可用的后端，拿不到就
// 直接返回错误，于是整页都打不开——「看都看不到」比「能看但不能装」差得多。
//
// 命令行不受影响：`sis install` 这类命令仍然走 ForCurrentOS() 的错误路径，
// 因为它们要干的事就是安装，没有后端就该立刻失败并说清原因。
type Unsupported struct {
	// Reason 是给用户看的一句话：为什么这台机器上装不了。
	Reason string
}

func (u Unsupported) Name() string { return "unsupported" }

func (u Unsupported) Detect() error {
	if u.Reason != "" {
		return &ErrUnavailable{Reason: u.Reason}
	}
	return &ErrUnavailable{Reason: "当前平台没有可用的包管理器"}
}

func (u Unsupported) IsInstalled(context.Context, string) (bool, error) {
	return false, u.Detect()
}

func (u Unsupported) Install(context.Context, string, InstallOptions) (*Output, error) {
	return nil, u.Detect()
}

func (u Unsupported) Uninstall(context.Context, string) (*Output, error) {
	return nil, u.Detect()
}
