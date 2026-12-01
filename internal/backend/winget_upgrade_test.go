package backend

import (
	"reflect"
	"testing"
)

// `winget upgrade` 的输出是给人看的表格，解析必须顶住三件事：
// 名称里有空格、名称太长把 ID 挤到同一格、尾部还有一行统计文字。
const wingetUpgradeSample = "\r\n" +
	"名称                                                         ID                           版本          可用          源\r\n" +
	"----------------------------------------------------------------------------------------------------------------------------\r\n" +
	"7-Zip 26.03 (x64 edition)                                    7zip.7zip                    26.03.00.0    26.06         winget\r\n" +
	"Android SDK Platform-Tools                                   Google.PlatformTools         37.0.1        37.0.3        winget\r\n" +
	"Blender                                                      BlenderFoundation.Blender    5.2.1         5.3.0         winget\r\n" +
	"Contoso Widget Toolbox Enterprise Edition x64 1.2.3.4 Contoso.Widget.Toolbox   1.2.3.4   1.3.0   winget\r\n" +
	"36 个升级可用。\r\n"

func TestParseWingetUpgrade(t *testing.T) {
	got := parseWingetUpgrade(wingetUpgradeSample)
	want := []string{
		"7zip.7zip",
		"Google.PlatformTools",
		"BlenderFoundation.Blender",
		// 名称超长时 winget 把名称和 ID 挤到同一格，ID 是那一格的最后一个词。
		"Contoso.Widget.Toolbox",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("解析结果不对\n得到: %v\n期望: %v", got, want)
	}
}

// 没有可升级项时输出的是提示语，不该解析出任何 ID。
func TestParseWingetUpgradeEmpty(t *testing.T) {
	sample := "No installed package found matching input criteria.\r\n"
	if got := parseWingetUpgrade(sample); len(got) != 0 {
		t.Fatalf("不应解析出 ID，得到 %v", got)
	}
}

// 同一个包出现两行（多源）时只报一次。
func TestParseWingetUpgradeDedupes(t *testing.T) {
	sample := "\r\n名称   ID            版本   可用   源\r\n" +
		"-----  ------------  ------  ------  ------\r\n" +
		"Git    Git.Git       2.40.0  2.56.1  winget\r\n" +
		"Git    Git.Git       2.40.0  2.56.1  msstore\r\n"
	got := parseWingetUpgrade(sample)
	if len(got) != 1 || got[0] != "Git.Git" {
		t.Fatalf("应去重为 1 项，得到 %v", got)
	}
}
