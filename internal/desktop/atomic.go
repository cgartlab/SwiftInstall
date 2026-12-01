//go:build gui

package desktop

import "sync/atomic"

// atomicBool 是一个可共享的开关：托盘「退出」与关窗钩子要看到同一个状态。
type atomicBool struct{ v atomic.Bool }

func (a *atomicBool) set(b bool) { a.v.Store(b) }
func (a *atomicBool) get() bool  { return a.v.Load() }
