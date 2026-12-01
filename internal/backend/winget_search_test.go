package backend

import "testing"

// `winget search` 与 `winget upgrade` 是同一套表格，解析必须同样顶住名称含空格、
// 名称溢出与尾部统计行。
const wingetSearchSample = "\r\n" +
	"名称                              ID                        版本    匹配     源\r\n" +
	"-------------------------------------------------------------------------------\r\n" +
	"Git                               Git.Git                   2.56.1  Moniker: git  winget\r\n" +
	"GitHub CLI                        GitHub.cli                2.106.0               winget\r\n" +
	"Visual Studio Code - Insiders     Microsoft.VisualStudioCode.Insider 1.149.0   winget\r\n" +
	"414 个包与输入条件匹配。\r\n"

func TestParseWingetSearch(t *testing.T) {
	hits := parseWingetSearch(wingetSearchSample)
	if len(hits) != 3 {
		t.Fatalf("应解析出 3 条，得到 %d 条：%+v", len(hits), hits)
	}
	if hits[0].Name != "Git.Git" || hits[0].Desc != "Git" {
		t.Errorf("第 1 条不对：%+v", hits[0])
	}
	if hits[0].Source != "winget" {
		t.Errorf("Source 应为 winget，得到 %q", hits[0].Source)
	}
	// Name 放的是可安装的包 ID，Desc 放人可读的名字。
	if hits[1].Name != "GitHub.cli" || hits[1].Desc != "GitHub CLI" {
		t.Errorf("第 2 条不对：%+v", hits[1])
	}
}

func TestParseWingetSearchEmpty(t *testing.T) {
	if hits := parseWingetSearch("找不到与输入条件匹配的程序包。\r\n"); len(hits) != 0 {
		t.Fatalf("不应解析出结果，得到 %+v", hits)
	}
}
