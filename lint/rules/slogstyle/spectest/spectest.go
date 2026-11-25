// Package spectest runs the black-box specification cases of testdata/spec against an implementation of sloglint.
package spectest

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// Run is one implementation under test: the stdout, exit code and stderr it gives for a case directory.
type Run func(t *testing.T, caseDir string) (stdout string, exit int, stderr string)

// Cases returns the absolute case directories under root, in case-number order.
func Cases(t *testing.T, root string) []string {
	t.Helper()
	cases, _ := filepath.Glob(filepath.Join(root, "[0-9]*"))
	for i, c := range cases {
		cases[i], _ = filepath.Abs(c)
	}
	slices.SortFunc(cases, func(a, b string) int {
		x, _ := strconv.Atoi(strings.SplitN(filepath.Base(a), "-", 2)[0])
		y, _ := strconv.Atoi(strings.SplitN(filepath.Base(b), "-", 2)[0])
		return x - y
	})
	return cases
}

// Materialise writes a case's sources into a new temporary directory, dropping the .txt suffixes.
func Materialise(t *testing.T, caseDir string) string {
	t.Helper()
	out := t.TempDir()
	skip := map[string]bool{"NOTE": true, "expected.txt": true, "expected.json": true, "expected.stderr": true, "exit": true}
	src := os.DirFS(caseDir)
	err := fs.WalkDir(src, ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if skip[rel] {
			return nil
		}
		dest := rel
		switch {
		case rel == "go.mod.txt":
			dest = "go.mod"
		case strings.HasSuffix(rel, ".go.txt"):
			dest = strings.TrimSuffix(rel, ".txt")
		}
		data, err := fs.ReadFile(src, rel)
		if err != nil {
			return err
		}
		target := filepath.Join(out, filepath.FromSlash(dest))
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Score runs every case under root one after the other and fails on a mismatch not listed in divergences, or on a listed one that now matches.
func Score(t *testing.T, root string, run Run, divergences map[string]string) {
	t.Helper()
	score(t, root, run, divergences, false)
}

// ScoreParallel is Score with the cases running concurrently; run must not change the process state, such as the working directory.
func ScoreParallel(t *testing.T, root string, run Run, divergences map[string]string) {
	t.Helper()
	score(t, root, run, divergences, true)
}

func score(t *testing.T, root string, run Run, divergences map[string]string, parallel bool) {
	t.Helper()
	cases := Cases(t, root)
	var passed atomic.Int64
	t.Cleanup(func() {
		t.Logf("%d of %d cases match byte for byte, %d listed divergences", passed.Load(), len(cases), len(divergences))
	})
	for _, caseDir := range cases {
		name := filepath.Base(caseDir)
		t.Run(name, func(t *testing.T) {
			if parallel {
				t.Parallel()
			}
			files := os.DirFS(caseDir)
			want, _ := fs.ReadFile(files, "expected.txt")
			wantExit, _ := fs.ReadFile(files, "exit")
			wantStderr, _ := fs.ReadFile(files, "expected.stderr")
			got, exit, stderr := run(t, caseDir)
			same := got == string(want) && strconv.Itoa(exit) == strings.TrimSpace(string(wantExit)) &&
				(exit != 3 || strings.Contains(strings.ReplaceAll(string(wantStderr), `\"`, `"`), strings.TrimSpace(stderr)))
			why, divergent := divergences[name]
			switch {
			case same && divergent:
				t.Fatalf("listed as a divergence (%s) but now matches: drop it from the list", why)
			case same:
				passed.Add(1)
			case !divergent:
				t.Errorf("exit %d, want %s\n--- got\n%s--- want\n%s--- stderr\n%s\n--- want stderr\n%s", exit, wantExit, got, want, stderr, wantStderr)
			}
		})
	}
}
