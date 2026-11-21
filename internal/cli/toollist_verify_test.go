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
		Catalogs []struct {
			Catalog  string `json:"catalog"`
			Problems []struct {
				Where string `json:"where"`
				Msg   string `json:"msg"`
			} `json:"problems"`
		} `json:"catalogs"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("输出不是合法 JSON: %v\n%s", err, out)
	}
	if len(report.Catalogs) != 1 {
		t.Fatalf("单份模式应包一层 catalogs（长度 1），got %d: %s", len(report.Catalogs), out)
	}
	if report.Catalogs[0].Catalog == "" {
		t.Errorf("JSON 缺少 catalog 字段: %s", out)
	}
	if report.Catalogs[0].Problems == nil {
		t.Errorf("problems 应为数组而不是 null: %s", out)
	}
}

// TestToollistVerifyJSONShapeUnified 锁定单份模式与 --all 模式的顶层形状一致。
func TestToollistVerifyJSONShapeUnified(t *testing.T) {
	type report struct {
		Catalogs []struct {
			Catalog  string `json:"catalog"`
			Problems []struct {
				Where string `json:"where"`
				Msg   string `json:"msg"`
			} `json:"problems"`
		} `json:"catalogs"`
	}
	run := func(t *testing.T, all bool) (string, report) {
		t.Helper()
		cmd := newToollistVerifyCmd()
		cmd.Flags().String("format", "", "")
		_ = cmd.Flags().Set("format", "json")
		if all {
			_ = cmd.Flags().Set("all", "true")
		}
		out, err := captureStdout(t, cmd.Execute)
		if err != nil {
			t.Fatalf("execute(all=%v): %v", all, err)
		}
		var r report
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("输出不是合法 JSON(all=%v): %v\n%s", all, err, out)
		}
		if !strings.HasPrefix(strings.TrimSpace(out), "{") {
			t.Errorf("顶层应为对象而非数组(all=%v): %s", all, out)
		}
		return out, r
	}

	_, single := run(t, false)
	if len(single.Catalogs) != 1 {
		t.Fatalf("单份模式 catalogs 应恰好 1 份，got %d", len(single.Catalogs))
	}
	if single.Catalogs[0].Catalog == "" || single.Catalogs[0].Problems == nil {
		t.Errorf("单份模式字段不完整: %+v", single.Catalogs[0])
	}

	allOut, all := run(t, true)
	if len(all.Catalogs) == 0 {
		t.Fatalf("--all 模式 catalogs 不应为空: %s", allOut)
	}
	if all.Catalogs[0].Catalog == "" || all.Catalogs[0].Problems == nil {
		t.Errorf("--all 模式字段不完整: %+v", all.Catalogs[0])
	}
}

// TestToollistVerifyAllRejectsPositionalArg 锁定 --all 与位置参数互斥。
func TestToollistVerifyAllRejectsPositionalArg(t *testing.T) {
	cmd := newToollistVerifyCmd()
	cmd.Flags().String("format", "", "")
	cmd.SetArgs([]string{"nosuchid"})
	_ = cmd.Flags().Set("all", "true")

	out, runErr := captureStdout(t, cmd.Execute)
	if runErr == nil {
		t.Fatalf("--all 与位置参数同时出现应报错，got output:\n%s", out)
	}
	if !strings.Contains(runErr.Error(), "--all 不能与清单 id 一起使用") {
		t.Errorf("错误文案不对: %v", runErr)
	}
	if out != "" {
		t.Errorf("互斥报错不应产生校验输出: %q", out)
	}
}

// TestToollistVerifyUnknownIDHidesInternalPath 锁定未知 id 的报错不暴露内置路径。
func TestToollistVerifyUnknownIDHidesInternalPath(t *testing.T) {
	cmd := newToollistVerifyCmd()
	cmd.Flags().String("format", "", "")
	cmd.SetArgs([]string{"nosuchid"})

	out, runErr := captureStdout(t, cmd.Execute)
	if runErr == nil {
		t.Fatalf("未知清单 id 应返回错误，got output:\n%s", out)
	}
	msg := runErr.Error()
	if !strings.Contains(msg, `未找到内置清单 "nosuchid"`) {
		t.Errorf("错误文案应说明未找到该清单: %v", runErr)
	}
	if !strings.Contains(msg, "sis toollist list") {
		t.Errorf("错误文案应给出下一步提示: %v", runErr)
	}
	for _, leak := range []string{"builtin/", ".yaml", "file does not exist"} {
		if strings.Contains(msg, leak) {
			t.Errorf("错误文案不应暴露内部路径（含 %q）: %v", leak, runErr)
		}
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
