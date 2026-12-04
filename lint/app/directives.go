package app

import (
	"path/filepath"
	"slices"
	"sync"

	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type tracked struct {
	idx  *nolint.Index
	path string
	name string
	src  []byte
}

type ledger struct {
	mu    sync.Mutex
	files map[string]*tracked
}

func newLedger() *ledger { return &ledger{files: map[string]*tracked{}} }

func ledgerKey(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return filepath.Clean(path)
}

func (l *ledger) put(path, name string, src []byte, idx *nolint.Index) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.files[ledgerKey(path)] = &tracked{idx: idx, path: path, name: name, src: src}
}

func (l *ledger) index(path string) *nolint.Index {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t := l.files[ledgerKey(path)]; t != nil {
		return t.idx
	}
	return nil
}

func judgeNolint(led *ledger, cfg *rules.Config, analyzers []typedapi.Entry, chosen []port.SyntaxRule, formatters []string, complete bool) []port.Finding {
	running := append(typedRunning(analyzers), formatters...)
	for _, r := range chosen {
		running = append(running, r.Name())
	}
	return led.judge(cfg, running, complete)
}

func judging(cfg *rules.Config) bool {
	return cfg != nil && (cfg.Level(nolint.Unused, "") != config.Off || slices.Contains(cfg.OptionRules(), nolint.Unused))
}

func linterActive(cfg *rules.Config, rel string, running []string) func(string) bool {
	return func(linter string) bool {
		if linter == "typecheck" || linter == "nolintlint" {
			return true
		}
		for _, r := range append([]string{linter}, nolint.Resolve(linter)...) {
			if slices.Contains(running, r) && cfg.Level(r, rel) != config.Off {
				return true
			}
		}
		return false
	}
}

func (l *ledger) judge(cfg *rules.Config, running []string, complete bool) []port.Finding {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := make([]string, 0, len(l.files))
	for k := range l.files {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out []port.Finding
	for _, k := range keys {
		t := l.files[k]
		rel := cfg.Rel(t.path)
		if cfg.Level(nolint.Unused, rel) == config.Off {
			continue
		}
		found := t.idx.Judge(cfg.OptionsFor(rel).Nolint, linterActive(cfg, rel, running), complete)
		for i := range found {
			found[i].Pos.Filename = t.name
		}
		out = append(out, severities(cfg, rel, t.path, t.src, levelled(cfg, rel, dropExcluded(cfg, rel, t.path, t.src, found)))...)
	}
	return out
}
