//go:build parity

package service_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/service"
	"github.com/versatile-sh/go-versatile/source"
)

func TestShallowPassOnTheCorpora(t *testing.T) {
	root := os.Getenv("GV_SCAN_CORPUS")
	if root == "" {
		t.Fatal("set GV_SCAN_CORPUS to a directory holding the cobra, etcd, prometheus, hugo and kubernetes checkouts")
	}
	for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, name)
			modRoot, mod, err := source.Locate(dir)
			if err != nil {
				t.Fatal(err)
			}
			files, err := source.Files(dir)
			if err != nil {
				t.Fatal(err)
			}
			m := service.Module{Root: modRoot, Path: mod}
			full, shallow := lintIn(m, files, allRules(), false), lintIn(m, files, allRules(), true)
			if !slices.Equal(full.Findings, shallow.Findings) || len(full.Errors) != len(shallow.Errors) {
				t.Fatalf("%d findings and %d errors with go/parser, %d and %d with the shallow pass", len(full.Findings), len(full.Errors), len(shallow.Findings), len(shallow.Errors))
			}
			t.Logf("%s: files=%d shallow=%d (%.1f%%) bytes=%d shallowBytes=%d (%.1f%%) findings=%d identical=true", name, shallow.Files-shallow.Excluded, shallow.Shallow,
				100*float64(shallow.Shallow)/float64(shallow.Files-shallow.Excluded), shallow.Bytes, shallow.ShallowBytes, 100*float64(shallow.ShallowBytes)/float64(shallow.Bytes), len(shallow.Findings))
			for _, rule := range allRules() {
				one := []port.SyntaxRule{rule}
				a, b := lintIn(m, files, one, false), lintIn(m, files, one, true)
				if !slices.Equal(a.Findings, b.Findings) {
					t.Errorf("%s: %d findings with go/parser, %d with the shallow pass", rule.Name(), len(a.Findings), len(b.Findings))
				}
				t.Logf("  %-12s shallow=%d (%.1f%%) bytes %.1f%% findings=%d", rule.Name(), b.Shallow, 100*float64(b.Shallow)/float64(b.Files-b.Excluded), 100*float64(b.ShallowBytes)/float64(b.Bytes), len(b.Findings))
			}
		})
	}
}
