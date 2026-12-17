package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/mirror"
)

func envMap(t *testing.T, env []string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if _, dup := out[k]; dup {
			t.Fatalf("键 %s 出现两次", k)
		}
		out[k] = v
	}
	return out
}

// 直接 append 会在 base 已有同名键时留下两份，子进程拿到哪一份取决于运行时
// 实现——环境变量不能靠「后写的赢」去赌。
func TestMergeEnvReplacesInsteadOfDuplicating(t *testing.T) {
	base := []string{"PATH=/bin", "HOMEBREW_API_DOMAIN=https://formulae.brew.sh/api"}
	over := []string{
		"HOMEBREW_API_DOMAIN=https://mirrors.ustc.edu.cn/homebrew-bottles/api",
		"SIS_GH_PROXY=https://ghfast.top/",
	}
	got := envMap(t, mergeEnv(base, over, false))

	if got["HOMEBREW_API_DOMAIN"] != "https://mirrors.ustc.edu.cn/homebrew-bottles/api" {
		t.Errorf("镜像值没有覆盖成功：%q", got["HOMEBREW_API_DOMAIN"])
	}
	if got["PATH"] != "/bin" {
		t.Errorf("原有变量丢了：%q", got["PATH"])
	}
	if got["SIS_GH_PROXY"] != "https://ghfast.top/" {
		t.Errorf("新变量没加进去：%q", got["SIS_GH_PROXY"])
	}
}

// Windows 的环境变量不区分大小写：父进程的 https_proxy 要被我们的
// HTTPS_PROXY 顶掉，而不是两者并存。
func TestMergeEnvFoldsKeysOnWindows(t *testing.T) {
	base := []string{"https_proxy=http://old:1"}
	over := []string{"HTTPS_PROXY=http://new:2"}
	got := mergeEnv(base, over, true)
	if len(got) != 1 {
		t.Fatalf("折叠后应当只剩一条：%v", got)
	}
	if got[0] != "HTTPS_PROXY=http://new:2" {
		t.Fatalf("got %q", got[0])
	}
}

// Unix 上大小写是两个不同的变量，必须都留着。
func TestMergeEnvKeepsBothCasesOnUnix(t *testing.T) {
	base := []string{"https_proxy=http://old:1"}
	over := []string{"HTTPS_PROXY=http://new:2"}
	got := envMap(t, mergeEnv(base, over, false))
	if got["https_proxy"] != "http://old:1" || got["HTTPS_PROXY"] != "http://new:2" {
		t.Fatalf("两个变量都要在：%v", got)
	}
}

func TestMergeEnvNoopWhenNothingToOverlay(t *testing.T) {
	base := []string{"A=1"}
	if got := mergeEnv(base, nil, false); len(got) != 1 || got[0] != "A=1" {
		t.Fatalf("got %v", got)
	}
}

// env() 是交给 brew 的最终环境：不能有重复键，代理变量要真的在。
func TestHomebrewEnvHasNoDuplicateKeys(t *testing.T) {
	h := NewHomebrewBackend()
	env := h.env("http://127.0.0.1:7890")

	seen := envMap(t, env)
	for _, want := range []string{"HOMEBREW_NO_AUTO_UPDATE", "ALL_PROXY", "HTTPS_PROXY", "HTTP_PROXY"} {
		if _, ok := seen[want]; !ok {
			t.Errorf("缺少 %s", want)
		}
	}
}

// 端到端：mirror.env 存在时，sis 自己调起的 brew 必须拿到镜像变量。
// 从 Finder / 桌面图标启动时 shell rc 不会被 source，这是唯一能让镜像生效的路。
func TestHomebrewEnvReadsMirrorFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv("APPDATA", filepath.Join(dir, "AppData", "Roaming"))
	if base, err := os.UserConfigDir(); err == nil && !strings.HasPrefix(base, dir) {
		t.Skipf("配置目录隔离失败：%s", base)
	}

	envFile, err := mirror.EnvFile()
	if err != nil {
		t.Fatalf("mirror.EnvFile: %v", err)
	}
	content := "export HOMEBREW_API_DOMAIN=\"https://mirror.example/api\"\n" +
		"export HOMEBREW_BOTTLE_DOMAIN=\"https://mirror.example/bottles\"\n"
	if err := os.WriteFile(envFile, []byte(content), 0o644); err != nil {
		t.Fatalf("写 mirror.env: %v", err)
	}

	got := envMap(t, NewHomebrewBackend().env(""))
	if got["HOMEBREW_API_DOMAIN"] != "https://mirror.example/api" {
		t.Fatalf("mirror.env 没有被读进来：%q", got["HOMEBREW_API_DOMAIN"])
	}
	if got["HOMEBREW_BOTTLE_DOMAIN"] != "https://mirror.example/bottles" {
		t.Fatalf("第二个变量也应当在：%q", got["HOMEBREW_BOTTLE_DOMAIN"])
	}
}
