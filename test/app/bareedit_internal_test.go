package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

type bareEdit struct {
	file, good, bad string
	also            map[string]string
}

var bareModes = []string{"go", "native", "scheduled", "scheduled by go list"}

var bareEdits = map[string]bareEdit{
	"a vet finding":                {"bare/b.go", "package bare\n", "package bare\n\nimport \"fmt\"\n\nfunc B() { fmt.Printf(\"%d\", \"x\") }\n", nil},
	"a compile error":              {"bare/b.go", "package bare\n", "package bare\n\nvar B int = \"x\"\n", nil},
	"a print wrapper of an import": {"log/l.go", "package log\n\nfunc Print(f string, a ...any) {}\n", "package log\n\nimport \"fmt\"\n\nfunc Print(f string, a ...any) { fmt.Printf(f, a...) }\n", nil},
	"a file that is missing":       {"bare/x.go", "package bare\n\nconst X = 1\n", "", map[string]string{"bare/y.go": "package bare\n\nconst Y = X\n"}},
}

func editDuring(t *testing.T, mode string, e bareEdit, first, during string, early bool) (codes []int, outs []string) {
	t.Helper()
	for k, v := range map[string]string{"GOWORK": "off", "GOFLAGS": "", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "VXTEST_VET_ENGINE": "go"} {
		t.Setenv(k, v)
	}
	for _, k := range []string{"VXTEST_CACHE", "VXTEST_OBJECT_CACHE", "VXTEST_BINARY_CACHE", "VXTEST_VET_CACHE", "XDG_CACHE_HOME"} {
		t.Setenv(k, t.TempDir())
	}
	if build, ok := strings.CutSuffix(mode, " by go list"); ok {
		mode = build
		t.Setenv("VXTEST_LOAD_GRAPH", "off")
	}
	dir := t.TempDir()
	past := time.Now().Add(-time.Hour).Truncate(time.Second)
	put := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if body == "" {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			return
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
	}
	put("go.mod", "module example.com/bare\n\ngo 1.26\n")
	put("uses/u.go", "package uses\n\nimport (\n\t\"example.com/bare/bare\"\n\t\"example.com/bare/log\"\n)\n\nvar _ = bare.Name\n\nfunc U() { log.Print(\"%d\", \"x\") }\n")
	put("bare/name.go", "package bare\n\nconst Name = \"bare\"\n")
	put("log/l.go", "package log\n\nfunc Print(f string, a ...any) {}\n")
	for name, body := range e.also {
		put(name, body)
	}
	put(e.file, first)
	edits := 0
	bareSeam = func(clean []*load.Package) {
		uses := slices.ContainsFunc(clean, func(p *load.Package) bool { return p.ImportPath == "example.com/bare/uses" })
		switch {
		case clean == nil && edits == 0:
			edits++
			put(e.file, during)
		case uses && early && edits == 1:
			edits++
			put(e.file, first)
		}
	}
	t.Cleanup(func() { bareSeam = nil })
	for range 3 {
		var out, errOut bytes.Buffer
		codes = append(codes, Test(t.Context(), dir, []string{"-all", "-no-tui", "-build", mode, "./..."}, &out, &errOut))
		outs = append(outs, out.String()+errOut.String())
		if edits == 1 {
			edits++
			put(e.file, first)
		}
	}
	if edits != 2 {
		t.Fatalf("the file was saved %d times during the first run, want 2", edits)
	}
	return codes, outs
}

func TestAFindingThatWasAwayOnlyWhileAPackageWithoutTestFilesWasCheckedIsFoundByTheNextRun(t *testing.T) {
	for name, e := range bareEdits {
		for _, mode := range bareModes {
			t.Run(name+"/"+mode, func(t *testing.T) {
				codes, outs := editDuring(t, mode, e, e.bad, e.good, true)
				if codes[0] != 0 {
					t.Fatalf("the first run must check the good file, so the case proves nothing: exit %d\n%s", codes[0], outs[0])
				}
				for i := 1; i < 3; i++ {
					if codes[i] != 1 || !strings.Contains(outs[i], "[build failed]") {
						t.Errorf("run %d: exit %d, go test fails\n%s", i+1, codes[i], outs[i])
					}
				}
			})
		}
	}
}

func TestAFailureThatWasThereOnlyWhileAPackageWithoutTestFilesWasCheckedIsNotKept(t *testing.T) {
	for name, e := range bareEdits {
		for _, mode := range bareModes {
			t.Run(name+"/"+mode, func(t *testing.T) {
				codes, outs := editDuring(t, mode, e, e.good, e.bad, false)
				if codes[0] != 1 {
					t.Fatalf("the first run must check the bad file, so the case proves nothing: exit %d\n%s", codes[0], outs[0])
				}
				for i := 1; i < 3; i++ {
					if codes[i] != 0 || strings.Contains(outs[i], "FAIL") {
						t.Errorf("run %d: exit %d, go test passes\n%s", i+1, codes[i], outs[i])
					}
				}
			})
		}
	}
}
