//go:build !windows

package cli

import "fmt"

func writeProtocolKey(exe, args string) error {
	return fmt.Errorf("当前平台暂不支持注册链接协议（仅 Windows）")
}

func removeProtocolKey() error {
	return fmt.Errorf("当前平台暂不支持注册链接协议（仅 Windows）")
}
