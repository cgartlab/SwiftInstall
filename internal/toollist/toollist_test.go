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

func TestInstallID(t *testing.T) {
	cases := []struct {
		name string
		item Item
		want string
	}{
		{"只有 brew", Item{Brew: "git"}, "git"},
		{"只有 winget", Item{Winget: "Git.Git"}, "Git.Git"},
		{"两者都有时优先 brew", Item{Brew: "git", Winget: "Git.Git"}, "git"},
		{"brew=homebrew 例外", Item{Brew: "homebrew", Winget: "Git.Git"}, "Git.Git"},
		{"都没有", Item{}, ""},
	}
	for _, c := range cases {
		if got := c.item.InstallID(); got != c.want {
			t.Errorf("%s: InstallID = %q, want %q", c.name, got, c.want)
		}
	}
}
