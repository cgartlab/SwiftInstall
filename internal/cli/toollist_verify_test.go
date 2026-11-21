package cli

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout 运行 fn 并返回它写到 os.Stdout 的内容。
func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	_ = w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out), runErr
}

func TestToollistVerifyJSONFormat(t *testing.T) {
	cmd := newToollistVerifyCmd()
	cmd.Flags().String("format", "", "")
	_ = cmd.Flags().Set("format", "json")

	out, runErr := captureStdout(t, cmd.Execute)
	if runErr != nil {
		t.Fatalf("execute: %v", runErr)
	}
	var report struct {
		Catalog  string `json:"catalog"`
		Problems []struct {
			Where string `json:"where"`
			Msg   string `json:"msg"`
		} `json:"problems"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("输出不是合法 JSON: %v\n%s", err, out)
	}
	if report.Catalog == "" {
		t.Errorf("JSON 缺少 catalog 字段: %s", out)
	}
	if report.Problems == nil {
		t.Errorf("problems 应为数组而不是 null: %s", out)
	}
}

func TestToollistVerifyAppendsProblemCount(t *testing.T) {
	cmd := newToollistVerifyCmd()
	cmd.Flags().String("format", "", "")

	out, runErr := captureStdout(t, cmd.Execute)
	if runErr != nil {
		t.Fatalf("非 --strict 模式不应返回 error: %v", runErr)
	}
	if !strings.Contains(out, "校验：") {
		t.Errorf("末尾应追加校验摘要，got:\n%s", out)
	}
}
