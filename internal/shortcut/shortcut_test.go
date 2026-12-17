package shortcut

import (
	"strings"
	"testing"
)

// 启动脚本里任何一处拼错，用户看到的就是「双击没反应」——而 macOS 上没有任何
// 地方会告诉他为什么。所以这几条断言很值得写。
func TestLauncherScriptRunsGUI(t *testing.T) {
	got := launcherScript("/usr/local/bin/sis")
	if !strings.HasPrefix(got, "#!/bin/bash\n") {
		t.Fatalf("缺 shebang：%q", got)
	}
	if !strings.Contains(got, `exec '/usr/local/bin/sis' gui "$@"`) {
		t.Fatalf("没有 exec sis gui：%q", got)
	}
}

// 用户名里带空格是常态，带单引号也不是不可能；拼坏的引号会让整个 .app 打不开。
func TestLauncherScriptQuotesPath(t *testing.T) {
	cases := []struct{ path, want string }{
		{"/Users/a b/bin/sis", `exec '/Users/a b/bin/sis' gui`},
		{"/Users/o'brien/bin/sis", `exec '/Users/o'\''brien/bin/sis' gui`},
	}
	for _, tc := range cases {
		if got := launcherScript(tc.path); !strings.Contains(got, tc.want) {
			t.Errorf("路径 %q 没有被正确引用：\n%s", tc.path, got)
		}
	}
}

// Info.plist 少了 CFBundleExecutable，Finder 会显示一个「已损坏」的应用。
func TestInfoPlistHasRequiredKeys(t *testing.T) {
	got := infoPlist()
	for _, key := range []string{
		"CFBundleExecutable",
		"CFBundleIdentifier",
		"CFBundlePackageType",
		"CFBundleName",
	} {
		if !strings.Contains(got, "<key>"+key+"</key>") {
			t.Errorf("Info.plist 缺 %s", key)
		}
	}
	if !strings.Contains(got, "<string>APPL</string>") {
		t.Error("CFBundlePackageType 必须是 APPL")
	}
	// 启动器要能执行，所以 plist 里的可执行文件名必须和写进 MacOS/ 的文件同名。
	if !strings.Contains(got, "<string>"+appBundleName+"</string>") {
		t.Errorf("CFBundleExecutable 应当等于 %s", appBundleName)
	}
}
