package engine

import (
	"context"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/log"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// Action is what a run will do to one package. It is computed before anything
// is touched, which is the whole point: a user should be able to see the shape
// of the operation — how many, which, and what will be skipped — before agreeing
// to it.
type Action string

const (
	// ActionInstall installs (or reinstalls/upgrades) the package.
	ActionInstall Action = "install"
	// ActionSkip leaves the package alone because it is already installed.
	ActionSkip Action = "skip"
	// ActionUninstall removes the package.
	ActionUninstall Action = "uninstall"
	// ActionAbsent means there was nothing to uninstall.
	ActionAbsent Action = "absent"
)

// Label is the Chinese phrase shown next to an item in a plan.
func (a Action) Label() string {
	switch a {
	case ActionInstall:
		return "安装"
	case ActionSkip:
		return "跳过·已装"
	case ActionUninstall:
		return "卸载"
	case ActionAbsent:
		return "跳过·未装"
	}
	return string(a)
}

// Acts reports whether this action changes the system.
func (a Action) Acts() bool {
	return a == ActionInstall || a == ActionUninstall
}

// PlanItem is one package and what will happen to it.
type PlanItem struct {
	Package   manifest.Package
	Action    Action
	Installed bool
}

// Label is the phrase shown for this item. It distinguishes a fresh install from
// one over an existing copy: saying "安装" for something already present hides
// that the run will replace it, which is exactly the kind of detail a person
// wants before agreeing.
func (it PlanItem) Label() string {
	if it.Action == ActionInstall && it.Installed {
		return "重新安装"
	}
	return it.Action.Label()
}

// Plan is the whole operation, decided but not yet performed.
type Plan struct {
	// Op is "install" or "uninstall".
	Op string
	// Source names the manifest the plan came from, for the header.
	Source string
	Items  []PlanItem
	// DryRun says the plan is all that will happen.
	DryRun bool
}

// Total is how many packages the manifest holds after de-duplication.
func (p *Plan) Total() int { return len(p.Items) }

// ToDo counts items that will be changed.
func (p *Plan) ToDo() int {
	n := 0
	for _, it := range p.Items {
		if it.Action.Acts() {
			n++
		}
	}
	return n
}

// Skipped counts items that will be left alone.
func (p *Plan) Skipped() int { return p.Total() - p.ToDo() }

// AlreadyInstalled counts items currently present, whichever action follows.
func (p *Plan) AlreadyInstalled() int {
	n := 0
	for _, it := range p.Items {
		if it.Installed {
			n++
		}
	}
	return n
}

// BuildPlan decides what an install or uninstall would do, without doing it.
//
// It asks the backend once per backend rather than once per package wherever the
// backend can answer in bulk (winget's `list`, brew's `list`): on Windows this is
// the difference between a plan that appears at once and one that takes two
// minutes for fifty packages.
func (e *Engine) BuildPlan(ctx context.Context, m *manifest.Manifest, op string) (*Plan, error) {
	packages := manifest.Dedupe(m.Packages)
	installed := e.installedLookup(ctx, packages)

	p := &Plan{Op: op, DryRun: e.opts.DryRun, Items: make([]PlanItem, 0, len(packages))}
	unknown := 0
	for _, pkg := range packages {
		isInstalled, known := installed[pkgKey(pkg)]
		if !known {
			unknown++
		}
		item := PlanItem{Package: pkg, Installed: isInstalled}
		switch op {
		case "uninstall":
			if isInstalled {
				item.Action = ActionUninstall
			} else {
				item.Action = ActionAbsent
			}
		default:
			if isInstalled && e.opts.SkipExisting {
				item.Action = ActionSkip
			} else {
				item.Action = ActionInstall
			}
		}
		p.Items = append(p.Items, item)
	}

	logger.Debug("生成计划", "op", op, "total", p.Total(), "todo", p.ToDo(),
		"skipped", p.Skipped(), "installedKnown", p.Total()-unknown, "unknown", unknown)
	return p, nil
}

// installedLookup answers "is this installed?" for every package, using each
// backend's bulk capability when it has one.
//
// The second return value is per package: false when the backend could not say
// (a failed probe), in which case the caller treats it as "not installed" and
// the action stays as it would be for a fresh package.
func (e *Engine) installedLookup(ctx context.Context, pkgs []manifest.Package) map[string]bool {
	out := make(map[string]bool, len(pkgs))
	bulk := map[string]map[string]bool{}
	tried := map[string]bool{}

	for _, pkg := range pkgs {
		be := e.backendFor(pkg)
		name := be.Name()

		if !tried[name] {
			tried[name] = true
			if provider, ok := be.(backend.InstalledSetProvider); ok {
				if set, err := provider.InstalledSet(ctx); err == nil {
					bulk[name] = set
					logger.Debug("已装清单已获取", "backend", name, "count", len(set))
				} else {
					logger.Warn("已装清单获取失败，将逐项检查", "backend", name, "error", err)
				}
			}
		}

		if set, ok := bulk[name]; ok {
			out[pkgKey(pkg)] = backend.IsInstalledIn(set, pkg.ID)
			continue
		}

		isInstalled, err := be.IsInstalled(ctx, pkg.ID)
		if err != nil {
			logger.Debug("已装状态未知", "backend", name, "id", pkg.ID, "error", err)
			continue
		}
		out[pkgKey(pkg)] = isInstalled
	}
	return out
}

// pkgKey 是计划里「这个包装没装」的键。
//
// 只用 ID，不带 source：`manifest.Dedupe` 已经按 ID 去重，同一个 ID 的两个
// source 条目只剩第一条，所以这里不可能看到「同 ID 不同后端」的碰撞。
// （这句注释以前写的是「keeps the same ID on two different backends from
// colliding」——描述的意图和实现不符，读的人会以为碰撞被处理了。）
// 去重时丢掉的那条现在会在清单解析阶段给出警告，见 manifest.keys.go。
func pkgKey(pkg manifest.Package) string {
	return pkg.ID
}
