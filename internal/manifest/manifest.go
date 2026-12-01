package manifest

// Package represents a single software package to install/uninstall.
type Package struct {
	ID       string `yaml:"id" json:"id"`
	Category string `yaml:"category,omitempty" json:"category,omitempty"`
	Optional bool   `yaml:"optional,omitempty" json:"optional,omitempty"`

	// Source selects the installation source:
	//   "" / "brew" — Homebrew (formula or cask, see Kind)
	//   "npm"       — npm global package
	//   "github"    — GitHub release binary (ID is owner/repo, Asset names the
	//                 release asset pattern, e.g. "magpie-darwin-arm64")
	Source string `yaml:"source,omitempty" json:"source,omitempty"`

	// Kind selects the package-manager channel. It is backend-specific:
	//   - Homebrew: "formula" or "cask"
	//   - winget:   ignored
	// An empty value asks the backend to auto-detect (Homebrew tries the
	// formula channel first, then the cask channel). GUI apps installed
	// through Homebrew need the "cask" channel.
	Kind string `yaml:"kind,omitempty" json:"kind,omitempty"`

	// Asset is the GitHub release asset name (or substring) to download,
	// used when Source == "github". May contain {os}/{arch} placeholders.
	Asset string `yaml:"asset,omitempty" json:"asset,omitempty"`

	// Name 是给用户看的软件名，Purpose 是一句话中文用途。
	//
	// 两者都可选：不写时界面用内置中文表补齐，再不行从 ID 推导。
	// 写在这里的价值是——用户自己的说法总是比内置表更贴近他的语境
	//（同一个 Git，有人写"版本控制"，有人写"公司要求装的"）。
	Name    string `yaml:"name,omitempty" json:"name,omitempty"`
	Purpose string `yaml:"purpose,omitempty" json:"purpose,omitempty"`
}

// Settings holds manifest-level configuration that affects installation behavior.
type Settings struct {
	Proxy        string `yaml:"proxy,omitempty" json:"proxy,omitempty"`
	SkipExisting bool   `yaml:"skip_existing,omitempty" json:"skip_existing,omitempty"`
	RetryCount   int    `yaml:"retry_count,omitempty" json:"retry_count,omitempty"`
	RetryDelay   int    `yaml:"retry_delay,omitempty" json:"retry_delay,omitempty"`
}

// Manifest is the top-level structure describing what to install and how.
type Manifest struct {
	Settings Settings  `yaml:"settings,omitempty" json:"settings,omitempty"`
	Packages []Package `yaml:"packages" json:"packages"`

	// Warnings are non-fatal problems found while reading the file: unknown
	// fields, a value of the wrong kind. They never stop a run, but they must be
	// shown — a manifest that appears to work and silently does nothing is worse
	// than one that complains.
	Warnings []string `yaml:"-" json:"-"`
}

// Dedupe removes duplicate packages by ID, keeping the first occurrence.
func Dedupe(packages []Package) []Package {
	seen := make(map[string]bool, len(packages))
	result := make([]Package, 0, len(packages))
	for _, p := range packages {
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		result = append(result, p)
	}
	return result
}
