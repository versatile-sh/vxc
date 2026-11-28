package app

import (
	"os"
	"slices"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
)

var nativeFormatters = []string{"gofmt", "goimports"}

// Formatter reports the files a golangci-lint formatter, gofmt or goimports, would change under root with the
// formatters section of the golangci-lint config at config, as golangci-lint reports them.
type Formatter func(root, config, name string) ([]port.Finding, error)

func splitFormatters(names []string) (rest, formatters []string) {
	for _, n := range names {
		if slices.Contains(nativeFormatters, n) {
			formatters = append(formatters, n)
		} else {
			rest = append(rest, n)
		}
	}
	return rest, formatters
}

func startFormat(f Formatter, d *delegation, root string, cfg *rules.Config) func() ([]port.Finding, error) {
	if f == nil || d == nil || len(d.formatters) == 0 {
		return func() ([]port.Finding, error) { return nil, nil }
	}
	done := make(chan delegated, 1)
	go func() {
		cwd, _ := os.Getwd()
		var out delegated
		for _, n := range d.formatters {
			found, err := f(root, d.config, n)
			if err != nil {
				out.err = err
				break
			}
			for _, x := range found {
				if excludedFinding(cfg, x) {
					continue
				}
				x.Pos.Filename = display(root, cwd, x.Pos.Filename)
				out.found = append(out.found, x)
			}
		}
		done <- out
	}()
	return func() ([]port.Finding, error) {
		r := <-done
		return r.found, r.err
	}
}

func both(a, b func() ([]port.Finding, error)) func() ([]port.Finding, error) {
	return func() ([]port.Finding, error) {
		x, errA := a()
		y, errB := b()
		if errA != nil {
			return nil, errA
		}
		return append(x, y...), errB
	}
}

func excludedFinding(cfg *rules.Config, f port.Finding) bool {
	if cfg == nil {
		return false
	}
	rel := cfg.Rel(f.Pos.Filename)
	return cfg.Excluded(rel) || len(dropExcluded(cfg, rel, f.Pos.Filename, nil, []port.Finding{f})) == 0
}
