package cli

import (
	"strings"
	"testing"
)

// -f 与 --preset 同时给出时必须报错，不能静默忽略其中一个。
func TestManifestPathRejectsBothSources(t *testing.T) {
	cmd := newGUICmd("test")
	// 这两个是 root 的持久 flag；单测里补上，避免依赖 command 树。
	cmd.Flags().String("preset", "", "")
	cmd.Flags().StringP("file", "f", "", "")
	if err := cmd.Flags().Set("preset", "work"); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Flags().Set("file", "other.yaml"); err != nil {
		t.Fatal(err)
	}
	_, err := manifestPathFrom(cmd)
	if err == nil {
		t.Fatal("同时给 -f 与 --preset 应报错")
	}
	if !strings.Contains(err.Error(), "只能指定一个清单来源") {
		t.Fatalf("错误信息不清楚: %v", err)
	}
}
