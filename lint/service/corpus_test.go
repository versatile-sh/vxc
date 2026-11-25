//go:build parity

package service_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
)

func TestShallowPassOnTheCorpora(t *testing.T) {
	root := os.Getenv("VX_SCAN_CORPUS")
	if root == "" {
		t.Fatal("set VX_SCAN_CORPUS to a directory holding the cobra, etcd, prometheus, hugo and kubernetes checkouts")
	}
	for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, name)
			modRoot, mod, err := golang.Locate(dir)
			if err != nil {
				t.Fatal(err)
			}
			files, err := golang.Files(dir)
			if err != nil {
				t.Fatal(err)
			}
			m := golang.Module{Root: modRoot, Path: mod}
			full, shallow := lintIn(m, files, rules.DefaultRun(), false), lintIn(m, files, rules.DefaultRun(), true)
			if !slices.Equal(full.Findings, shallow.Findings) || len(full.Errors) != len(shallow.Errors) {
				t.Fatalf("%d findings and %d errors with go/parser, %d and %d with the shallow pass", len(full.Findings), len(full.Errors), len(shallow.Findings), len(shallow.Errors))
			}
			t.Logf("%s: files=%d shallow=%d (%.1f%%) bytes=%d shallowBytes=%d (%.1f%%) findings=%d identical=true", name, shallow.Files-shallow.Excluded, shallow.Shallow,
				100*float64(shallow.Shallow)/float64(shallow.Files-shallow.Excluded), shallow.Bytes, shallow.ShallowBytes, 100*float64(shallow.ShallowBytes)/float64(shallow.Bytes), len(shallow.Findings))
			for _, rule := range rules.DefaultRun() {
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

func TestCachedRunsOnTheCorporaMatchTheUncachedRun(t *testing.T) {
	root := os.Getenv("VX_SCAN_CORPUS")
	if root == "" {
		t.Fatal("set VX_SCAN_CORPUS to a directory holding the cobra, etcd, prometheus, hugo and kubernetes checkouts")
	}
	store, err := cache.Open(t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, name)
			modRoot, mod, err := golang.Locate(dir)
			if err != nil {
				t.Fatal(err)
			}
			files, err := golang.Files(dir)
			if err != nil {
				t.Fatal(err)
			}
			opts := service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Shallow: true, Module: golang.Module{Root: modRoot, Path: mod}}
			want := service.Lint(files, opts)
			for _, pass := range []string{"cold", "warm"} {
				run := store.Begin(dir, cache.Hash{})
				opts.Cache = run
				got := service.Lint(files, opts)
				if err := run.Close(); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got.Findings, want.Findings) || got.Bytes != want.Bytes || got.Excluded != want.Excluded || got.Shallow != want.Shallow {
					t.Fatalf("%s: %d findings, %d bytes; uncached %d findings, %d bytes", pass, len(got.Findings), got.Bytes, len(want.Findings), want.Bytes)
				}
				t.Logf("%s %s: files=%d cached=%d findings=%d identical=true", name, pass, got.Files, got.Cached, len(got.Findings))
			}
		})
	}
}
