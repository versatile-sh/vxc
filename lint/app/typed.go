package app

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func typedAnalyzers(spec string, cfg *rules.Config) ([]typedapi.Entry, error) {
	names := splitList(spec)
	if spec == "" && cfg != nil {
		names = cfg.Typed
	}
	if len(names) == 0 || slices.Equal(names, []string{"none"}) {
		return nil, nil
	}
	return typedapi.Select(names)
}

func typedRunning(as []typedapi.Entry) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Name)
		if a.Linter != "" && !slices.Contains(out, a.Linter) {
			out = append(out, a.Linter)
		}
	}
	return out
}

func asGolangci(found []port.Finding, as []typedapi.Entry) {
	linter := map[string]string{}
	for _, a := range as {
		if a.Linter != "" && a.Linter != "versatile" && a.Linter != a.Name {
			linter[a.Name] = a.Linter
		}
	}
	for i, f := range found {
		if l, ok := linter[f.Rule]; ok {
			if f.IsRelated() {
				found[i].Rule = l
				continue
			}
			found[i].Rule, found[i].Message = l, f.Rule+": "+f.Message
		}
	}
}

func filterTyped(cfg *rules.Config, root string, found []port.Finding, running []string, ignoreNolint bool, errOut io.Writer) []port.Finding {
	byFile := map[string][]port.Finding{}
	var order []string
	for _, f := range found {
		if _, ok := byFile[f.Pos.Filename]; !ok {
			order = append(order, f.Pos.Filename)
		}
		byFile[f.Pos.Filename] = append(byFile[f.Pos.Filename], f)
	}
	cwd, _ := os.Getwd()
	lists := make([][]port.Finding, len(order))
	errs := make([]error, len(order))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(order)) {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= len(order) {
					return
				}
				lists[i], errs[i] = filterFile(cfg, root, cwd, order[i], byFile[order[i]], running, ignoreNolint)
			}
		})
	}
	wg.Wait()
	var out []port.Finding
	for i, list := range lists {
		if errs[i] != nil {
			fmt.Fprintln(errOut, errs[i])
		}
		out = append(out, list...)
	}
	return out
}

func filterFile(cfg *rules.Config, root, cwd, file string, list []port.Finding, running []string, ignoreNolint bool) ([]port.Finding, error) {
	if cfg != nil && cfg.Excluded(cfg.Rel(file)) {
		return nil, nil
	}
	rel := ""
	if cfg != nil {
		rel = cfg.Rel(file)
	}
	var perr error
	list = severities(cfg, rel, file, nil, levelled(cfg, rel, dropExcluded(cfg, rel, file, nil, list)))
	if src, err := os.ReadFile(file); !ignoreNolint && err == nil && (styleWanted(cfg) && bytes.Contains(src, []byte("nolint")) || nolint.Relevant(src, func(rule string) bool { return slices.Contains(running, rule) })) {
		fset := token.NewFileSet()
		if af, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution); err == nil {
			idx := nolint.Parse(fset, af)
			list = idx.Suppress(list)
			active := func(rule string) bool { return slices.Contains(running, rule) && cfg.Level(rule, rel) != config.Off }
			list = append(list, judgeDirectives(cfg, rel, fset, af, idx, active, false)...)
		} else {
			perr = err
		}
	}
	for i := range list {
		list[i].Pos.Filename = display(root, cwd, list[i].Pos.Filename)
		if list[i].Main.Filename != "" {
			list[i].Main.Filename = display(root, cwd, list[i].Main.Filename)
		}
	}
	return list, perr
}

func display(root, cwd, file string) string {
	if filepath.IsAbs(root) || cwd == "" {
		return file
	}
	if rel, err := filepath.Rel(cwd, file); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return file
}

func typedSettings(cfg *rules.Config) map[string]map[string]any {
	if cfg == nil {
		return nil
	}
	return cfg.TypedOpts
}
