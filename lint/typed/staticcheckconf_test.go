package typed_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

const (
	namesSrc   = "package n\n\nvar userId int\n\nfunc Use() int { return userId }\n"
	confStrict = "initialisms = [\"ID\"]\n"
	confLax    = "initialisms = [\"-ID\"]\n"
)

func namingFindings(r run) []string {
	var out []string
	for _, f := range r.findings {
		if strings.Contains(f, "ST1003") {
			out = append(out, f)
		}
	}
	return out
}

func TestStaticcheckConfEditMissesTheCache(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "n/n.go"), namesSrc)
	writeFile(t, filepath.Join(dir, "staticcheck.conf"), confStrict)
	store := cache.NewMemory()
	cold := lint(t, dir, store, nil, "v1", "ST1003")
	if len(namingFindings(cold)) == 0 {
		t.Fatalf("cold run has no ST1003 finding: %v", cold.findings)
	}
	writeFile(t, filepath.Join(dir, "staticcheck.conf"), confLax)
	warm := lint(t, dir, store, nil, "v1", "ST1003")
	uncached := lint(t, dir, nil, nil, "v1", "ST1003")
	if !slices.Equal(warm.findings, uncached.findings) {
		t.Fatalf("warm replayed %v, uncached %v", warm.findings, uncached.findings)
	}
	if len(namingFindings(warm)) != 0 {
		t.Fatalf("stale ST1003 after the conf edit: %v", warm.findings)
	}
}

func TestStaticcheckConfInAParentDirectoryMissesTheCache(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "n/n.go"), namesSrc)
	store := cache.NewMemory()
	cold := lint(t, dir, store, nil, "v1", "ST1003")
	writeFile(t, filepath.Join(dir, "staticcheck.conf"), confLax)
	warm := lint(t, dir, store, nil, "v1", "ST1003")
	if len(namingFindings(cold)) == 0 || len(namingFindings(warm)) != 0 {
		t.Fatalf("cold %v, warm %v", cold.findings, warm.findings)
	}
	if warm.stats.Checked == 0 {
		t.Fatalf("a new staticcheck.conf rechecked nothing")
	}
}

func TestHostedStaticcheckSettingsIgnoreTheConfFiles(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "n/n.go"), namesSrc)
	writeFile(t, filepath.Join(dir, "staticcheck.conf"), confStrict)
	as, err := full.Select([]string{"ST1003"})
	if err != nil {
		t.Fatal(err)
	}
	settings := map[string]map[string]any{"staticcheck": {"initialisms": []any{"ID"}}}
	as, err = full.Configure(as, settings)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := full.StaticcheckFor(settings)
	if err != nil {
		t.Fatal(err)
	}
	store := cache.NewMemory()
	opts := typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Settings: "staticcheck", Levers: typed.AllLevers(), Staticcheck: sc}
	if _, err := typed.Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "staticcheck.conf"), confLax)
	res, err := typed.Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Stats.Checked != 0 {
		t.Fatalf("a staticcheck.conf edit rechecked %d packages under hosted settings", res.Stats.Checked)
	}
}
