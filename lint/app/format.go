package app

import (
	"os"
	"slices"

	"github.com/versatile-sh/vxc/kit/port"
)

var nativeFormatters = []string{"gofmt", "goimports"}

// Formatter reports the files the formatter name would change under root, as golangci-lint does, with the
// config at config and the linters.exclusions.generated mode.
type Formatter func(root, config, name, generated string) ([]port.Finding, error)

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
		cwd, _ := os.Getwd()
		var out delegated
		for _, n := range d.formatters {
			found, err := f(root, d.config, n, d.generated)
			if err != nil {
				out.err = err
				break
			}
			for _, x := range found {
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
