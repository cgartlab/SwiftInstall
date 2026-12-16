package cli

import (
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

func newVersionCmd(version, commit, date string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "显示版本信息",
		// 以前这里是 Run，完全不看 --format：脚本里 `sis version --format json`
		// 拿到的是 "sis dev" 这种自由文本，只能靠正则去抠。
		RunE: func(cmd *cobra.Command, args []string) error {
			short := commit
			if len(short) > 7 {
				short = short[:7]
			}
			switch f, _ := cmd.Flags().GetString("format"); f {
			case "json":
				out, err := json.MarshalIndent(map[string]string{
					"version":  version,
					"commit":   commit,
					"date":     date,
					"platform": runtime.GOOS + "/" + runtime.GOARCH,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(out))
			case "silent":
				// 没内容可说：与其它命令一致，不往 stdout 写任何东西。
			default:
				if commit == "none" || commit == "" {
					fmt.Printf("sis %s\n", version)
					return nil
				}
				fmt.Printf("sis %s (%s, %s)\n", version, short, date)
			}
			return nil
		},
	}
}
