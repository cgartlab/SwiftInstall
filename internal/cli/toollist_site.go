package cli

import (
	"fmt"
	"os"
	"strconv"
	"time"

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
			ogImage, _ := cmd.Flags().GetBool("og-image")
			chrome, _ := cmd.Flags().GetString("chrome")
			nowStr, _ := cmd.Flags().GetString("now")
			var now time.Time
			switch {
			case nowStr != "":
				t, err := time.Parse("2006-01-02", nowStr)
				if err != nil {
					return fmt.Errorf("--now 需要 YYYY-MM-DD，得到 %q", nowStr)
				}
				now = t
			case os.Getenv("SOURCE_DATE_EPOCH") != "":
				sec, err := strconv.ParseInt(os.Getenv("SOURCE_DATE_EPOCH"), 10, 64)
				if err == nil {
					now = time.Unix(sec, 0).UTC()
				}
			}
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
			// 先确认浏览器可用，再落盘：否则会产出"带 og:image 却没有图"的页面。
			chromePath := ""
			if ogImage {
				if chrome != "" {
					st, err := os.Stat(chrome)
					if err != nil || st.IsDir() {
						return fmt.Errorf("--chrome 指向的不是可执行文件: %s", chrome)
					}
					chromePath = chrome
				} else {
					p, err := site.FindChrome()
					if err != nil {
						return err
					}
					chromePath = p
				}
			}
			files, err := site.Generate(cats, site.Options{OutDir: out, Title: title, BaseURL: base, Now: now, OGImages: ogImage})
			if err != nil {
				return err
			}
			if ogImage {
				for _, c := range cats {
					png, err := site.OGImage(c, site.OGOptions{OutDir: out, ChromePath: chromePath})
					if err != nil {
						return err
					}
					files = append(files, png)
				}
				png, err := site.OGIndexImage(cats, site.OGOptions{OutDir: out, ChromePath: chromePath})
				if err != nil {
					return err
				}
				files = append(files, png)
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
	cmd.Flags().String("now", "", "生成日期 YYYY-MM-DD（默认今天；也可用 SOURCE_DATE_EPOCH 保证可复现构建）")
	cmd.Flags().Bool("og-image", false, "额外渲染 1200×630 分享图（需要 Chrome/Chromium）")
	cmd.Flags().String("chrome", "", "Chrome/Chromium 可执行文件路径（默认自动探测）")
	return cmd
}
