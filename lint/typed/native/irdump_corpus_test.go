//go:build parity

package native_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
)

func irCorpus(t *testing.T, dir string) {
	t.Helper()
	vs, err := irCompareAll(t, dir, typed.KitLoad{Environ: os.Environ()}, irModes)
	if err != nil {
		t.Fatal(err)
	}
	tot := irTotals{}
	tot.add(t, filepath.Base(dir), vs)
	tot.report(t)
}

func TestTheIRCopyBuildsWhatUpstreamBuildsOnCorpora(t *testing.T) {
	root := os.Getenv("VX_CORPUS")
	if root == "" {
		t.Fatal("set VX_CORPUS to the directory that holds the corpus checkouts: cobra, etcd, prometheus, hugo, kubernetes")
	}
	for _, name := range corpora {
		t.Run(name, func(t *testing.T) { irCorpus(t, filepath.Join(root, name)) })
	}
}

func TestTheIRCopyBuildsWhatUpstreamBuildsOnTheGoTree(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range goroot {
		t.Run(g.name, func(t *testing.T) { irCorpus(t, filepath.Join(strings.TrimSpace(string(out)), g.dir)) })
	}
}

func TestTheIRCopyBuildsWhatUpstreamBuildsOnAllTheTestDataOfUpstream(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(upstreamModule(t), "*", "*", "testdata", "go*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no test data of upstream in the module cache (go mod download honnef.co/go/tools@v0.8.2): %v", err)
	}
	tot, unloaded := irTotals{}, 0
	for _, d := range dirs {
		f := fixture{set: "module cache", check: filepath.Base(filepath.Dir(filepath.Dir(d))), version: filepath.Base(d), dir: d}
		dir := f.module(t)
		vs, err := irCompareAll(t, dir, loader(t, dir), irModes)
		if err != nil {
			unloaded++
			t.Logf("%s/%s not compared: %.200s", f.check, f.version, err.Error())
			continue
		}
		tot.add(t, f.check+"/"+f.version, vs)
	}
	t.Logf("%d test data modules, %d not compared", len(dirs), unloaded)
	if unloaded > knownUnloaded {
		t.Errorf("%d test data modules not compared, %d expected", unloaded, knownUnloaded)
	}
	tot.report(t)
}
