package engine

import (
	"context"
	"testing"

	"github.com/cgartlab/SwiftInstall/internal/backend"
	"github.com/cgartlab/SwiftInstall/internal/manifest"
)

// aliasBackend 模拟 winget 的别名问题：整表扫描（`winget list`）认得这个包，
// 逐包探测（`winget list --id <id>`）却认不出。真实受害者见
// backend/winget_aliases.go：清单写 Microsoft.Office，机器上装的是另一串 ID。
type aliasBackend struct {
	fakeBackend
	bulk      map[string]bool
	bulkCalls int
}

func (a *aliasBackend) InstalledSet(context.Context) (map[string]bool, error) {
	a.bulkCalls++
	return a.bulk, nil
}

func newAliasBackend() *aliasBackend {
	return &aliasBackend{
		fakeBackend: fakeBackend{name: "fake", installed: map[string]bool{}},
		bulk:        map[string]bool{"microsoft.office": true},
	}
}

// plan 承诺「跳过」的时候，run 必须真的跳过。
//
// 以前 plan 用批量判定、run 用逐包判定，两者在别名上结论相反：弹层写着
// 「另有 N 项未安装，将跳过」，确认后它们又被装了一遍。
func TestInstallSkipExistingUsesBulkSet(t *testing.T) {
	be := newAliasBackend()
	eng := New(be, Options{SkipExisting: true})
	m := manifestOf(manifest.Package{ID: "Microsoft.Office", Category: "Office"})

	summary, err := eng.Install(context.Background(), m)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if summary.Skipped != 1 || summary.Succeeded != 0 {
		t.Fatalf("skipped=%d succeeded=%d，want 1/0（弹层承诺跳过就必须跳过）",
			summary.Skipped, summary.Succeeded)
	}
	if len(be.installCalls) != 0 {
		t.Fatalf("仍然调用了安装：%v", be.installCalls)
	}
}

// 同一批多个包时，整表只扫一次——否则批量判定反而比逐包更慢。
func TestInstallBulkSetIsFetchedOnce(t *testing.T) {
	be := newAliasBackend()
	eng := New(be, Options{SkipExisting: true})
	m := manifestOf(
		manifest.Package{ID: "Microsoft.Office"},
		manifest.Package{ID: "Not.Installed"},
		manifest.Package{ID: "Another.One"},
	)
	if _, err := eng.Install(context.Background(), m); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if be.bulkCalls != 1 {
		t.Fatalf("InstalledSet 被调了 %d 次，应当只调一次", be.bulkCalls)
	}
}

// 批量结果拿不到时退回逐包探测，行为与以前一致。
func TestInstallFallsBackToPerPackageProbe(t *testing.T) {
	be := newFakeBackend()
	be.installed["git"] = true
	eng := New(be, Options{SkipExisting: true})
	m := manifestOf(manifest.Package{ID: "git"}, manifest.Package{ID: "gh"})

	summary, err := eng.Install(context.Background(), m)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if summary.Skipped != 1 || summary.Succeeded != 1 {
		t.Fatalf("skipped=%d succeeded=%d，want 1/1", summary.Skipped, summary.Succeeded)
	}
	if len(be.installCalls) != 1 || be.installCalls[0] != "gh" {
		t.Fatalf("installCalls = %v，want [gh]", be.installCalls)
	}
}

// plan 与 run 对同一份清单必须给出一致结论——这条是上面的根因级断言。
func TestPlanAndRunAgreeOnAliasedPackage(t *testing.T) {
	ctx := context.Background()
	m := manifestOf(manifest.Package{ID: "Microsoft.Office", Category: "Office"})

	planEng := New(newAliasBackend(), Options{SkipExisting: true})
	plan, err := planEng.BuildPlan(ctx, m, "install")
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.Items) != 1 || plan.Items[0].Action != ActionSkip {
		t.Fatalf("计划里应当跳过，实际 action=%v", plan.Items[0].Action)
	}

	runEng := New(newAliasBackend(), Options{SkipExisting: true})
	summary, err := runEng.Install(ctx, m)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if summary.Skipped != 1 {
		t.Fatalf("计划说跳过，执行却跳过了 %d 项", summary.Skipped)
	}
}

// 卸载同理：批量说没装就别去卸。
func TestUninstallSkipsWhatBulkSetSaysIsAbsent(t *testing.T) {
	be := &aliasBackend{
		fakeBackend: fakeBackend{name: "fake", installed: map[string]bool{"ghost": true}},
		bulk:        map[string]bool{},
	}
	eng := New(be, Options{})
	summary, err := eng.Uninstall(context.Background(), manifestOf(manifest.Package{ID: "ghost"}))
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if summary.Skipped != 1 || len(be.uninstallCalls) != 0 {
		t.Fatalf("skipped=%d uninstallCalls=%v，want 1 / 空", summary.Skipped, be.uninstallCalls)
	}
}

var _ backend.InstalledSetProvider = (*aliasBackend)(nil)
