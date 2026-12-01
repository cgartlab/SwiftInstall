//go:build windows

package cli

import "golang.org/x/sys/windows/registry"

// writeProtocolKey 在 HKCU\Software\Classes\sis 下注册协议处理程序。
func writeProtocolKey(exe, args string) error {
	base := `Software\Classes\` + protocolName
	k, _, err := registry.CreateKey(registry.CURRENT_USER, base, registry.WRITE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue("", "URL:SwiftInstall 清单导入协议"); err != nil {
		return err
	}
	if err := k.SetStringValue("URL Protocol", ""); err != nil {
		return err
	}
	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, base+`\shell\open\command`, registry.WRITE)
	if err != nil {
		return err
	}
	defer cmdKey.Close()
	return cmdKey.SetStringValue("", `"`+exe+`" `+args)
}

func removeProtocolKey() error {
	err := registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+protocolName+`\shell\open\command`)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	err = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+protocolName+`\shell`)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	err = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+protocolName)
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}
