package backend

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 真实 `winget list` 的输出做夹具：251 行、混合 winget / ARP / MSIX / Store 四种
// 来源，还有「名称太长把 ID 挤进前一格」的畸形行。构造的假数据测不出这些。
//
// testdata/winget-list.txt 是 2026-12-17 在一台 Windows 机器上抓的原始输出。
func TestParseWingetListRealOutput(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "winget-list.txt"))
	if err != nil {
		t.Fatalf("读夹具失败: %v", err)
	}
	set := parseWingetList(strings.TrimPrefix(string(b), "\ufeff"))

	// 三种来源都要认得出来，否则「装没装」会答错。
	for _, id := range []string{
		"7zip.7zip",                           // winget
		"Microsoft.WSL",                       // winget
		"ARP\\Machine\\X64\\Steam App 384190", // ARP（ID 里带空格）
	} {
		if !set[id] {
			t.Errorf("缺少已安装的 %s", id)
		}
	}

	// 版本号永远不能当成 ID。
	for _, bad := range []string{"9.0.30729.6161", "Unknown", "名称", "ID", ""} {
		if set[bad] {
			t.Errorf("%q 被当成了包 ID", bad)
		}
	}

	// 混大小写的 ID 要同时存原样和小写（调用方两种都会查）；
	// 本身全小写的 ID 两个键重合，不需要额外断言。
	if !set["Microsoft.WSL"] || !set["microsoft.wsl"] {
		t.Error("应当同时存原样与小写形式")
	}

	// 数量级合理即可：夹具会随机器变化，不钉死具体数字。
	unique := 0
	for k := range set {
		if k == strings.ToLower(k) {
			unique++
		}
	}
	if unique < 200 || unique > 280 {
		t.Errorf("解析出 %d 个唯一 ID，数量级不对（夹具约 251 行）", unique)
	}
}

// 空输出、只有表头、只有分隔线都不能 panic，也不能编出 ID。
func TestParseWingetListDegenerate(t *testing.T) {
	for _, in := range []string{
		"",
		"\n",
		"名称  ID  版本\n",
		"--- --- ---\n",
		"未找到与输入条件匹配的已安装程序。\n",
	} {
		if set := parseWingetList(in); len(set) != 0 {
			t.Errorf("输入 %q 得到 %v，want 空", in, set)
		}
	}
}
