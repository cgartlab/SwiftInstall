package cli

import (
	"io"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/llm"
)

// llm set 的两种错用都必须在写盘前拒绝。
//
// 实测过两个真问题（都在修之前）：
//
//	sis llm set                           → exit=0「✓ LLM 配置已保存」，其实什么都没设
//	sis llm set --base-url 不是网址 ...   → 原样写进 llm.json 并报成功，
//	                                        直到下次真调 AI 才抛看不懂的网络错误
func TestLLMSetRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)

	run := func(args ...string) error {
		cmd := newLLMCmd()
		cmd.SetArgs(args)
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		return cmd.Execute()
	}

	if err := run("set"); err == nil {
		t.Error("`sis llm set` 无参数应当报错，不该静默「保存」")
	}
	if err := run("set", "--base-url", "不是网址", "--api-key", "x", "--model", "m"); err == nil {
		t.Error("`--base-url 不是网址` 应当被拒绝，不该写进配置")
	}
	if err := run("set", "--base-url", "ftp://example.com/v1"); err == nil {
		t.Error("`--base-url ftp://…` 应当被拒绝（只支持 http/https）")
	}

	// 被拒绝之后磁盘上不该留下任何配置。
	cfg, _ := llm.Load()
	if cfg != nil && cfg.Configured() {
		t.Errorf("被拒绝的 set 仍然写出了配置：base_url=%q model=%q", cfg.BaseURL, cfg.Model)
	}

	// 正常调用仍然要能成功。
	if err := run("set", "--base-url", "https://api.example.com/v1", "--api-key", "sk-test", "--model", "gpt-4o-mini"); err != nil {
		t.Fatalf("合法的 set 失败了：%v", err)
	}
	cfg2, _ := llm.Load()
	if cfg2 == nil || cfg2.BaseURL != "https://api.example.com/v1" || cfg2.Model != "gpt-4o-mini" {
		t.Errorf("合法 set 之后配置不对：%+v", cfg2)
	}
}
