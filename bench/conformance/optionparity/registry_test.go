package optionparity

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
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
	ported := Ported()
	if len(ported) < len(native.Linters)/2 {
		t.Fatalf("Ported lists %d linters for %d entries of native.Linters", len(ported), len(native.Linters))
	}
	for name := range ported {
		i := slices.IndexFunc(cov.Linters, func(l coverage.Linter) bool { return l.Name == name && l.Kind == "linter" })
		if i < 0 {
			t.Errorf("%s runs vxc's own code by default but lint/coverage/golangci.json has no linter of that name", name)
			continue
		}
		if cov.Linters[i].Status != coverage.Native && cov.Linters[i].Status != coverage.Partial {
			t.Errorf("%s runs vxc's own code by default but lint/coverage/golangci.json marks it %s: mark it native, or partial while some of its checks run upstream code", name, cov.Linters[i].Status)
		}
		if _, ok := inv.Find(name); !ok {
			t.Errorf("%s runs vxc's own code by default but is not in inventory.json, so the option gate never runs its settings: go test ./conformance/optionparity -run Inventory -update, then record it", name)
		}
	}
}
