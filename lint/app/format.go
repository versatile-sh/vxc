package app

import (
	"slices"

	"github.com/versatile-sh/vxc/kit/port"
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

func startFormat(f Formatter, d *delegation, root string) func() ([]port.Finding, error) {
	if f == nil || d == nil || len(d.formatters) == 0 {
		return func() ([]port.Finding, error) { return nil, nil }
	}
	done := make(chan delegated, 1)
	go func() {
		var out delegated
		for _, n := range d.formatters {
			found, err := f(root, d.config, n)
			if err != nil {
				out.err = err
				break
			}
			out.found = append(out.found, found...)
		}
		done <- out
	}()
	return func() ([]port.Finding, error) {
		r := <-done
		return r.found, r.err
	}
}

func formatterNames(d *delegation) []string {
	if d == nil {
		return nil
	}
	return d.formatters
}
