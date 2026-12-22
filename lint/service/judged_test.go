package service_test

import (
	"bytes"
	"go/token"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
)

type judgement struct{ parsed, read bool }

func (f *fixture) judged(cached bool) (service.Result, map[string]judgement) {
	f.t.Helper()
	seen := map[string]judgement{}
	var mu sync.Mutex
	mark := func(src []byte) bool { return bytes.Contains(src, []byte("nolint")) }
	opts := service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Module: f.m, Workers: 4, Judged: true, FilterBodies: mark}
	opts.Filter = func(p port.File, _ *token.FileSet, found []port.Finding) []port.Finding {
		mu.Lock()
		seen[filepath.Base(p.Path)] = judgement{p.AST != nil, p.Src != nil}
		mu.Unlock()
		if p.Src != nil && mark(p.Src) {
			return nil
		}
		return found
	}
	if !cached {
		return service.Lint(f.files(), opts), seen
	}
	run := f.store.Begin(f.dir, f.salt)
	opts.Cache = run
	res := service.Lint(f.files(), opts)
	if err := run.Close(); err != nil {
		f.t.Fatal(err)
	}
	return res, seen
}

func TestAJudgedReplayReadsOnlyTheFilesTheFilterNeeds(t *testing.T) {
	const call = "import \"fmt\"\n\nfunc F() { fmt.Println() }\n"
	f := newFixture(t, map[string]string{
		"a/plain.go":  "package a\n\n" + call,
		"b/marked.go": "package b\n\n" + call + "\n//nolint:x\n",
		"c/moved.go":  "package c\n\n//line other.go:40\n" + call,
		"d/quiet.go":  "package d\n",
	})
	statTrusted := false
	check := func(want map[string]judgement) {
		t.Helper()
		plain, _ := f.judged(false)
		res, seen := f.judged(true)
		if !slices.Equal(plain.Findings, res.Findings) || plain.Bytes != res.Bytes || len(res.Findings) == 0 {
			t.Fatalf("cached:\n%v\nuncached:\n%v", res.Findings, plain.Findings)
		}
		for name, w := range want {
			got, ok := seen[name]
			if !statTrusted {
				w.read = true
			}
			if !ok || got != w {
				t.Errorf("%s reached the filter as %+v (%v), want %+v", name, got, ok, w)
			}
		}
	}
	check(nil)
	probe := f.store.Begin(f.dir, f.salt).Probe(filepath.Join(f.dir, "a/plain.go"))
	statTrusted = probe.Known
	full, none := judgement{true, true}, judgement{}
	check(map[string]judgement{"plain.go": none, "marked.go": full, "moved.go": full, "quiet.go": none})
	write(t, filepath.Join(f.dir, "a/plain.go"), "package a\n\n"+call+"\n//nolint:x\n")
	write(t, filepath.Join(f.dir, "b/marked.go"), "package b\n\n"+call)
	check(nil)
	check(map[string]judgement{"plain.go": full, "marked.go": none})
}
