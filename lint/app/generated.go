package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
)

func generatedMode(d *delegation, cfg *rules.Config) string {
	switch {
	case d != nil:
		return d.generated
	case cfg != nil:
		return cfg.Generated
	}
	return ""
}

func dropGenerated(mode string, found []port.Finding, errOut io.Writer) []port.Finding {
	if mode == "" || mode == "disable" || len(found) == 0 {
		return found
	}
	generated := map[string]bool{}
	for _, f := range found {
		name := f.Pos.Filename
		if _, seen := generated[name]; seen || filepath.Base(name) == "go.mod" {
			continue
		}
		src, err := os.ReadFile(filepath.Clean(name))
		if err == nil {
			generated[name], err = golang.GeneratedUnder(mode, name, src)
		}
		if err != nil {
			fmt.Fprintf(errOut, "warning: exclusions.generated %s: %v; no finding is dropped as generated, as golangci-lint does\n", mode, err)
			return found
		}
	}
	return slices.DeleteFunc(found, func(f port.Finding) bool { return generated[f.Pos.Filename] })
}
