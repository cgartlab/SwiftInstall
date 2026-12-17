package cli

import (
	"os"
	"strings"
	"testing"
)

// 反馈包的 README 必须如实说明包里有什么。
//
// environment.json 里有 logPath 与 args，两者都含用户名和完整路径。这个包是
// 要发给别人的，用户有权知道自己在分享什么。以前 README 只写「版本、系统、
// 运行 id」，把路径这件事漏掉了。
func TestLogBundleReadmeDisclosesPaths(t *testing.T) {
	src, err := os.ReadFile("logs.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	for _, want := range []string{
		"environment.json",    // 要说明这个文件存在
		"用户名",                 // 要说明里面有用户名
		"日志路径",                // 要说明路径
		"删掉 environment.json", // 要给「不想分享」的人一条出路
	} {
		if !strings.Contains(s, want) {
			t.Errorf("反馈包的 README 没提到 %q——用户在分享自己的路径却不知道", want)
		}
	}
}
