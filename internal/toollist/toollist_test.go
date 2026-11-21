package toollist

import "testing"

func TestLoadBuiltin(t *testing.T) {
	c, err := LoadBuiltin()
	if err != nil {
		t.Fatalf("LoadBuiltin: %v", err)
	}
	if c.ID == "" {
		t.Fatal("catalog has empty id")
	}
	if len(c.Items) == 0 {
		t.Fatal("catalog has no items")
	}
	if len(c.Equivalences) == 0 {
		t.Fatal("catalog has no equivalences")
	}
	// every item must record why it qualifies
	for _, it := range c.Items {
		if it.Name == "" || it.Why == "" {
			t.Errorf("item missing name/why: %+v", it)
		}
	}
}

func TestInstallIDFor(t *testing.T) {
	cases := []struct {
		name string
		item Item
		goos string
		want string
	}{
		{"macOS 只有 brew", Item{Brew: "git"}, "darwin", "git"},
		{"macOS 只有 winget", Item{Winget: "Git.Git"}, "darwin", "Git.Git"},
		{"macOS 两者都有 → brew", Item{Brew: "git", Winget: "Git.Git"}, "darwin", "git"},
		// 关键：Windows 必须优先 winget，否则把 brew token 交给 winget 必然装不上。
		{"Windows 两者都有 → winget", Item{Brew: "git", Winget: "Git.Git"}, "windows", "Git.Git"},
		{"Windows 只有 brew → 退回 brew", Item{Brew: "git"}, "windows", "git"},
		{"brew=homebrew 例外", Item{Brew: "homebrew", Winget: "Git.Git"}, "darwin", "Git.Git"},
		{"都没有", Item{}, "darwin", ""},
	}
	for _, c := range cases {
		if got := c.item.InstallIDFor(c.goos); got != c.want {
			t.Errorf("%s: InstallIDFor(%q) = %q, want %q", c.name, c.goos, got, c.want)
		}
	}
}
