package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/cgartlab/SwiftInstall/internal/llm"
	"github.com/spf13/cobra"
)

func newLLMCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "llm",
		Short: "配置 AI / LLM（OpenAI 兼容，用于补全软件信息等）",
		Long: `配置一个 OpenAI 兼容的 LLM 端点，供 sis 的 AI 能力调用（如为信息不全的
软件或字体生成简介）。兼容 OpenAI、DeepSeek、GLM、Kimi、Ollama、magpie 网关等。

配置存在 ~/Library/Application Support/sis/llm.json（macOS）。

  sis llm set --base-url https://api.deepseek.com/v1 --api-key sk-... --model deepseek-chat
  sis llm show
  sis llm test "用一句话介绍 git"`,
		// 只有子命令、自己不能执行：未知子命令要报错，不能静默 exit=0。
		RunE: parentRun,
	}

	set := &cobra.Command{
		Use:   "set",
		Short: "设置 LLM 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			// 一个参数都没给时不能"保存"：那只是把现有配置原样写回磁盘，然后
			// 报「✓ LLM 配置已保存」，用户以为设置生效了。实测过。
			if !cmd.Flags().Changed("base-url") && !cmd.Flags().Changed("api-key") && !cmd.Flags().Changed("model") {
				return usageErrorf("至少要给一个参数：--base-url、--api-key 或 --model\n\n" +
					"例：sis llm set --base-url https://api.deepseek.com/v1 --api-key sk-... --model deepseek-chat")
			}
			cfg, _ := llm.Load()
			if cmd.Flags().Changed("base-url") {
				cfg.BaseURL, _ = cmd.Flags().GetString("base-url")
				if err := validateBaseURL(cfg.BaseURL); err != nil {
					return err
				}
			}
			if cmd.Flags().Changed("api-key") {
				cfg.APIKey, _ = cmd.Flags().GetString("api-key")
			}
			if cmd.Flags().Changed("model") {
				cfg.Model, _ = cmd.Flags().GetString("model")
			}
			if err := llm.Save(cfg); err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "\n  ✓ LLM 配置已保存。")
			printCfg(cfg)
			return nil
		},
	}
	set.Flags().String("base-url", "", "API base URL（如 https://api.openai.com/v1）")
	set.Flags().String("api-key", "", "API key")
	set.Flags().String("model", "", "模型名（如 gpt-4o-mini）")

	show := &cobra.Command{
		Use:   "show",
		Short: "查看当前 LLM 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := llm.Load()
			if err != nil {
				return err
			}
			format, _ := cmd.Flags().GetString("format")
			if format == "silent" {
				return nil
			}
			if format == "json" {
				return json.NewEncoder(os.Stdout).Encode(map[string]any{
					"base_url": cfg.BaseURL, "model": cfg.Model,
					"api_key": cfg.MaskedKey(), "configured": cfg.Configured(),
				})
			}
			printCfg(cfg)
			return nil
		},
	}

	test := &cobra.Command{
		Use:   "test [prompt]",
		Short: "测试 LLM 连通性",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := llm.Load()
			if err != nil {
				return err
			}
			if !cfg.Configured() {
				return fmt.Errorf("LLM 未配置，先用 sis llm set 设置")
			}
			prompt := "用一句话介绍 git"
			if len(args) > 0 {
				prompt = args[0]
			}
			fmt.Fprintf(os.Stderr, "\n  调用 %s (%s) …\n", cfg.BaseURL, cfg.Model)
			cl := llm.NewClient(cfg)
			out, err := cl.Complete(context.Background(), prompt)
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "  回复：%s\n\n", out)
			return nil
		},
	}

	clear := &cobra.Command{
		Use:   "clear",
		Short: "删除本机保存的 LLM 配置（API Key 不再留在磁盘上）",
		Long: `删除本机保存的 LLM 配置。

配置过 API Key 之后必须有一个撤销入口：凭据留在磁盘上却删不掉，只能自己去
配置目录里找文件，是实打实的问题。没有配置时执行也不报错（幂等）。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := llm.Clear(); err != nil {
				return fmt.Errorf("清除 LLM 配置失败: %w", err)
			}
			fmt.Println("✓ 已清除本机保存的 LLM 配置。AI 相关功能（explain / 自动简介）将不可用。")
			return nil
		},
	}
	cmd.AddCommand(set, show, test, clear)
	return cmd
}

func printCfg(cfg *llm.Config) {
	fmt.Fprintln(os.Stderr)
	if !cfg.Configured() {
		fmt.Fprintln(os.Stderr, "  LLM：未配置（用 sis llm set 设置）")
		return
	}
	fmt.Fprintf(os.Stderr, "  base-url: %s\n", cfg.BaseURL)
	fmt.Fprintf(os.Stderr, "  model:    %s\n", cfg.Model)
	fmt.Fprintf(os.Stderr, "  api-key:  %s\n", cfg.MaskedKey())
	fmt.Fprintln(os.Stderr)
}

// validateBaseURL 要求 base URL 是个完整的 http(s) 地址。
//
// 以前完全不校验：`sis llm set --base-url 不是网址` 会被原样写进 llm.json 并
// 报「✓ 已保存」，直到下次真的调用 AI 时才抛一个看不懂的网络错误——那时候
// 用户已经不知道问题出在哪一步了。实测过。
func validateBaseURL(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return usageErrorf("--base-url 不能为空")
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return usageErrorf("--base-url 不是一个完整的网址（要带 http:// 或 https://）：%q", raw)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return usageErrorf("--base-url 只支持 http / https：%q", raw)
	}
	return nil
}
