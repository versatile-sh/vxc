//go:build parity

package paritytest

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/golang"
)

type listedPackage struct {
	Dir            string
	GoFiles        []string
	CgoFiles       []string
	TestGoFiles    []string
	XTestGoFiles   []string
	InvalidGoFiles []string
	IgnoredGoFiles []string
}

func TestFileSetMatchesGoList(t *testing.T) {
	dir := os.Getenv("VX_PARITY_DIR")
	if dir == "" {
		t.Fatal("set VX_PARITY_DIR to a Go module checkout; the parity tag runs only against a real corpus")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	included, ignored := goListFiles(t, dir)
	files, err := golang.Files(dir)
	if err != nil {
		t.Fatal(err)
	}
	build := golang.NewBuild(nil, os.Environ())
	var ours []string
	for _, f := range files {
		if _, ok, err := build.Load(f); err != nil {
			t.Fatalf("%s: %v", f, err)
		} else if ok {
			ours = append(ours, f)
		}
	}
	slices.Sort(included)
	slices.Sort(ours)
	onlyList, onlyOurs := minus(included, ours), minus(ours, included)
	if len(onlyList) > 0 || len(onlyOurs) > 0 {
		t.Fatalf("file set differs: go list %d, ours %d\nonly go list: %v\nonly ours: %v", len(included), len(ours), onlyList, onlyOurs)
	}
	if leaked := intersect(ignored, ours); len(leaked) > 0 {
		t.Fatalf("files go list ignores are included: %v", leaked)
	}
	t.Logf("%s: %d files identical to go list (%d ignored by go list, all excluded; %d walked)", filepath.Base(dir), len(ours), len(ignored), len(files))
}

func goListFiles(t *testing.T, dir string) (included, ignored []string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "list", "-find", "-e", "-json=Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,InvalidGoFiles,IgnoredGoFiles", "./...")
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var p listedPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		for _, group := range [][]string{p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles, p.InvalidGoFiles} {
			for _, f := range group {
				included = append(included, filepath.Join(p.Dir, f))
			}
		}
		for _, f := range p.IgnoredGoFiles {
			ignored = append(ignored, filepath.Join(p.Dir, f))
		}
	}
	if len(included) == 0 {
		t.Fatalf("go list found no files in %s", dir)
	}
	return included, ignored
}

func intersect(a, sortedB []string) []string {
	var out []string
	for _, s := range a {
		if _, found := slices.BinarySearch(sortedB, s); found {
			out = append(out, s)
		}
	}
	return out[:min(len(out), 10)]
}
