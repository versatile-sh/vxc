package migrate

import "github.com/versatile-sh/vxc/lint/coverage"

var loadInventory = coverage.Load

func (d *doc) fastLinters() []string {
	return d.inventoryLinters(func(l coverage.Linter) bool { return l.Fast })
}

func (d *doc) allLinters() []string {
	return d.inventoryLinters(func(l coverage.Linter) bool { return l.Kind == "linter" })
}

func (d *doc) inventoryLinters(keep func(coverage.Linter) bool) []string {
	inv, err := loadInventory()
	if err != nil {
		d.failf("linters", "cannot read the golangci-lint linter inventory: %v", err)
		return nil
	}
	var out []string
	for _, l := range inv.Linters {
		if l.Kind == "linter" && keep(l) {
			out = append(out, l.Name)
		}
	}
	return out
}
