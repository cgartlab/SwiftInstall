//go:build windows

package desktop

import "os"

// osReadDir 抽出来是为了让判断逻辑可测试（测试里替换成假目录）。
var osReadDir = os.ReadDir
