package cli

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
)

// countingBackend 只关心一件事：Uninstall 被调用了几次。
//
// IsInstalled 恒为 true，于是「有东西可卸」，会走到确认那一步。
type countingBackend struct{ uninstalls int }

func (b *countingBackend) Name() string  { return "fake" }
func (b *countingBackend) Detect() error { return nil }

func (b *countingBackend) IsInstalled(context.Context, string) (bool, error) { return true, nil }

func (b *countingBackend) Install(context.Context, string, backend.InstallOptions) (*backend.Output, error) {
	return &backend.Output{}, nil
}

func (b *countingBackend) Uninstall(context.Context, string) (*backend.Output, error) {
	b.uninstalls++
	return &backend.Output{}, nil
}

// 非交互环境下 `sis uninstall` 必须拒绝，而且**一个软件都不能动**。
//
// 这条以前只验到「退出码 2」——发布清单里甚至写着「本轮没有实跑」，因为
// 真跑意味着机器上真有 34 个可卸的软件，万一守卫失效就真删了。
// 用假后端 + 空 stdin 之后可以安全地验到底：读不到回答 → 拒绝 → Uninstall
// 一次都没被调用。退出码对不对是次要的，没删东西才是主要的。
//
// 守卫本身在 uninstall.go 里：`if !yes { switch askWord(...) { case
// consentUnavailable: return usageErrorf(...) } }`。
func TestUninstallRefusesWithoutTerminalAndTouchesNothing(t *testing.T) {
	dir := t.TempDir()
	man := filepath.Join(dir, "list.yaml")
	if err := os.WriteFile(man, []byte("packages:\n  - id: Fake.App\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	fake := &countingBackend{}
	prevBackend := currentBackend
	currentBackend = func() (backend.Backend, error) { return fake, nil }
	defer func() { currentBackend = prevBackend }()

	// 空 reader = 读不到任何回答，等同管道/重定向/CI。
	prevStdin := stdin
	stdin = bufio.NewReader(strings.NewReader(""))
	defer func() { stdin = prevStdin }()

	root := newRootCmd("test", "none", "unknown")
	root.SetArgs([]string{"uninstall", "-f", man})
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	err := humanizeError(root.Execute())
	if err == nil {
		t.Fatal("非交互环境下 uninstall 应当被拒绝，实际没有报错")
	}
	if code := ExitCodeOf(err); code != ExitUsage {
		t.Errorf("退出码 = %d, want %d（ExitUsage）", code, ExitUsage)
	}
	if fake.uninstalls != 0 {
		t.Errorf("被拒绝之后仍然调用了 %d 次 Uninstall——守卫没拦住", fake.uninstalls)
	}
}
