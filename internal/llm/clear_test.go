package llm

import (
	"os"
	"path/filepath"
	"testing"
)

// Clear 必须真的把文件删掉：配过 API Key 之后没有撤销入口，
// 凭据就会一直留在磁盘上。
func TestClearRemovesConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)

	if err := Save(&Config{BaseURL: "https://example.invalid/v1", APIKey: "sk-x", Model: "m"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	p, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("配置文件应存在: %v", err)
	}
	if err := Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Errorf("配置文件应被删除，stat err = %v", err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Configured() {
		t.Error("清除后不应再是已配置状态")
	}
}

// 没有配置文件时清除也要成功（幂等），否则脚本里调用会莫名其妙失败。
func TestClearIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("HOME", dir)
	if err := Clear(); err != nil {
		t.Fatalf("首次 Clear: %v", err)
	}
	if err := Clear(); err != nil {
		t.Fatalf("再次 Clear: %v", err)
	}
}
