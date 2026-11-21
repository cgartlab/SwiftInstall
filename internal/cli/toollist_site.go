package cli

import (
	"fmt"
	"os"

	"github.com/cgartlab/SwiftInstall/internal/site"
	"github.com/cgartlab/SwiftInstall/internal/toollist"
	"github.com/spf13/cobra"
)

func newToollistSiteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "site",
		Short: "把全部清单生成静态 HTML（可分享、可 SEO，无需 JS）",
		Long: `为每份内置清单生成一页 HTML，外加一个索引页。

页面不依赖 JS 与外部资源，可以直接丢到任何静态托管（GitHub Pages / Cloudflare Pages / 本地打开）。
只读内置清单，不会改动任何 YAML。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			out, _ := cmd.Flags().GetString("out")
			title, _ := cmd.Flags().GetString("title")
			base, _ := cmd.Flags().GetString("base-url")
			if out == "" {
				return fmt.Errorf("缺少 --out")
			}
			names, err := toollist.EmbeddedNames()
			if err != nil {
				return err
			}
			var cats []*toollist.Catalog
			for _, n := range names {
				c, err := toollist.LoadBuiltinNamed(n)
				if err != nil {
					return fmt.Errorf("加载 %q 失败: %w", n, err)
				}
				cats = append(cats, c)
			}
			files, err := site.Generate(cats, site.Options{OutDir: out, Title: title, BaseURL: base})
			if err != nil {
				return err
			}
			fmt.Printf("已生成 %d 个页面到 %s\n", len(files), out)
			for _, f := range files {
				if st, err := os.Stat(f); err == nil {
					fmt.Printf("  %-42s %6d B\n", f, st.Size())
				}
			}
			return nil
		},
	}
	cmd.Flags().String("out", "docs/catalog", "输出目录")
	cmd.Flags().String("title", "SwiftInstall 软件清单", "站点标题")
	cmd.Flags().String("base-url", "", "站点根地址（给了才生成 sitemap.xml 与 canonical，例如 https://cgartlab.com/catalog）")
	return cmd
}
