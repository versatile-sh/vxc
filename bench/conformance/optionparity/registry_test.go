package optionparity

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
	"github.com/versatile-sh/vxc/lint/typed/full"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

func TestInventoryHoldsEveryNativeLinter(t *testing.T) {
	inv, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cov, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	runs := map[string][]string{}
	for name, a := range full.Registry {
		if a.Native != nil && !slices.Contains(native.AwaitingFlip, name) {
			runs[linterOf(name)] = append(runs[linterOf(name)], name)
		}
	}
	for _, l := range native.Owned {
		runs[linterOf(l.Analyzer.Name)] = append(runs[linterOf(l.Analyzer.Name)], l.Analyzer.Name)
	}
	if len(runs) < len(native.Linters)/2 {
		t.Fatalf("full.Registry runs %d linters natively for %d entries of native.Linters", len(runs), len(native.Linters))
	}
	for name, why := range GroupExceptions {
		if _, ok := runs[name]; !ok {
			t.Errorf("GroupExceptions names %s, which runs no native analyzer: delete it (%s)", name, why)
		}
		if _, ok := inv.Find(name); ok {
			t.Errorf("GroupExceptions names %s, which inventory.json holds: delete it", name)
		}
	}
	for name, analyzers := range runs {
		if _, excepted := GroupExceptions[name]; excepted {
			continue
		}
		i := slices.IndexFunc(cov.Linters, func(l coverage.Linter) bool { return l.Name == name && l.Kind == "linter" })
		if i < 0 {
			t.Errorf("%s runs vxc's own code by default (%v) but lint/coverage/golangci.json has no linter of that name", name, analyzers)
			continue
		}
		if cov.Linters[i].Status != coverage.Native && cov.Linters[i].Status != coverage.Partial {
			t.Errorf("%s runs vxc's own code by default (%v) but lint/coverage/golangci.json marks it %s: mark it native, or partial while some of its checks run upstream code", name, analyzers, cov.Linters[i].Status)
		}
		if _, ok := inv.Find(name); !ok {
			t.Errorf("%s runs vxc's own code by default (%v) but is not in inventory.json, so the option gate never runs its settings: go test ./conformance/optionparity -run Inventory -update, then record it, or name it in GroupExceptions with why", name, analyzers)
		}
	}
}
