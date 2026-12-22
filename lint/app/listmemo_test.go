package app_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var listedModule = map[string]string{
	"go.work":      "go 1.22\n\nuse (\n\t./m\n\t./d\n)\n",
	"m/go.mod":     "module example.com/m\n\ngo 1.22\n",
	"m/m.go":       "// Package m is m.\npackage m\n\nimport (\n\t_ \"embed\"\n\n\t_ \"example.com/d\"\n)\n\n//go:embed a.txt\nvar x string\n\nvar _ = x\n",
	"m/m_test.go":  "package m\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) { t.Log(1) }\n",
	"m/a.txt":      "a",
	"m/s/logo.svg": "a",
	"d/go.mod":     "module example.com/d\n\ngo 1.22\n",
	"d/d.go":       "// Package d is d.\npackage d\n\nimport _ \"embed\"\n\n//go:embed a.txt\nvar x string\n\nvar _ = x\n",
	"d/p.go":       "package d\n\nfunc one() int { return 1 }\n\nvar _ = one\n",
	"d/a.txt":      "a",
	"d/x.c":        "//go:build ignore\n\nint x;\n",
	"d/testdata/t": "t",
	"alt/go.mod":   "module example.com/d\n\ngo 1.22\n",
	"alt/d.go":     "// Package d is d.\npackage d\n\nimport _ \"embed\"\n\n//go:embed none.txt\nvar x string\n\nvar _ = x\n",
}

func listsAgain(t *testing.T, dir, cache string, calls func() []string) (code int, out string, listed bool) {
	t.Helper()
	before := len(calls())
	t.Chdir(filepath.Join(dir, "m"))
	var o, e strings.Builder
	code = app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-cache-dir", cache, "-typed", "govet", "./..."}, &o, &e)
	return code, o.String() + e.String(), slices.ContainsFunc(calls()[before:], func(l string) bool { return strings.Contains(l, "list -e -json=Dir") })
}

func TestACleanListingIsRememberedUntilWhatItReadsChanges(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the recording go command is a shell script")
	}
	app.SetMemoClock(t, func() time.Time { return time.Now().Add(time.Minute) })
	edit := func(file, old, now string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			t.Helper()
			src, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil || !strings.Contains(string(src), old) {
				t.Fatalf("%s does not hold %q: %v", file, old, err)
			}
			write(t, dir, map[string]string{file: strings.Replace(string(src), old, now, 1)})
		}
	}
	add := func(file, text string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			t.Helper()
			write(t, dir, map[string]string{file: text})
		}
	}
	remove := func(file string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			t.Helper()
			if err := os.Remove(filepath.Join(dir, file)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, tc := range map[string]struct {
		change func(*testing.T, string)
		want   string
		kept   bool
	}{
		"nothing":                        {change: func(*testing.T, string) {}, kept: true},
		"a function body":                {change: edit("d/p.go", "return 1", "return 2"), kept: true},
		"the text of an embedded file":   {change: add("m/a.txt", "b"), kept: true},
		"an embedded file is gone":       {change: remove("m/a.txt"), want: "pattern a.txt: no matching files found"},
		"a dependency's file is gone":    {change: remove("d/a.txt"), want: "pattern a.txt: no matching files found"},
		"a dependency's bad file name":   {change: add("d/@x.h", ""), want: "invalid input file name"},
		"a workspace module moved":       {change: edit("go.work", "./d", "./alt"), want: "pattern none.txt: no matching files found"},
		"a package of another module":    {change: add("d/sub/s.go", "// Package s is s.\npackage s\n")},
		"a constraint of a C file":       {change: edit("d/x.c", "ignore", "!ignore"), want: "C source files not allowed"},
		"a new import":                   {change: edit("d/d.go", "import _ \"embed\"", "import (\n\t_ \"embed\"\n\t_ \"example.com/none\"\n)"), want: "example.com/none"},
		"a function without a body":      {change: add("m/f.go", "package m\n\nfunc f()\n\nvar _ = f\n"), want: "missing function body"},
		"a directive in a function":      {change: add("m/f.go", "package m\n\nfunc f() {\n\t//go:embed a.txt\n\tvar s string\n\t_ = s\n}\n\nvar _ = f\n"), want: "go:embed"},
		"the body of a test":             {change: edit("m/m_test.go", "(t *testing.T) { t.Log(1) }", "(t *testing.T) { t.Log(2) }")},
		"a module's language":            {change: edit("d/go.mod", "go 1.22", "go 1.21")},
		"a file no package holds":        {change: add("m/s/Logo.svg", "b")},
		"a module file under a testdata": {change: add("d/testdata/go.mod", "module example.com/t\n")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GOFLAGS", "")
			t.Setenv("GOPROXY", "off")
			t.Setenv("GOWORK", "")
			calls := recordedCalls(t, "")
			dir, cache := t.TempDir(), t.TempDir()
			write(t, dir, listedModule)
			for _, want := range []bool{true, false} {
				if code, out, listed := listsAgain(t, dir, cache, calls); code != 0 || listed != want {
					t.Fatalf("clean module: exit %d, listed %v, want 0 and %v\n%s", code, listed, want, out)
				}
			}
			tc.change(t, dir)
			code, out, listed := listsAgain(t, dir, cache, calls)
			if listed == tc.kept {
				t.Errorf("listed %v after the change\n%s", listed, out)
			}
			if (code != 0) != (tc.want != "") || !strings.Contains(out, tc.want) {
				t.Errorf("exit %d, want the error %q\n%s", code, tc.want, out)
			}
		})
	}
}

func TestAListingWithAnErrorIsNotRemembered(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the recording go command is a shell script")
	}
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "")
	calls := recordedCalls(t, "")
	dir, cache := t.TempDir(), t.TempDir()
	write(t, dir, listedModule)
	write(t, dir, map[string]string{"d/@x.h": ""})
	for range 2 {
		if code, out, listed := listsAgain(t, dir, cache, calls); code != 1 || !listed || !strings.Contains(out, "invalid input file name") {
			t.Errorf("exit %d, listed %v, want the error of a listing each time\n%s", code, listed, out)
		}
	}
}

func TestAListingIsNotRememberedInACacheInsideTheModule(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the recording go command is a shell script")
	}
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "")
	calls := recordedCalls(t, "")
	dir := t.TempDir()
	write(t, dir, listedModule)
	for range 2 {
		if code, out, listed := listsAgain(t, dir, filepath.Join(dir, "m", ".cache"), calls); code != 0 || !listed {
			t.Errorf("exit %d, listed %v, want a listing each time\n%s", code, listed, out)
		}
	}
	files := func() (n int) {
		_ = filepath.WalkDir(filepath.Join(dir, "m", ".cache"), func(_ string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				n++
			}
			return err
		})
		return n
	}
	before := files()
	listsAgain(t, dir, filepath.Join(dir, "m", ".cache"), calls)
	if after := files(); before == 0 || after != before {
		t.Errorf("%d cache files after a repeated run, %d before", after, before)
	}
}

func TestARememberedListingNeedsTheDownloadsOfItsSums(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the recording go command is a shell script")
	}
	for name, tc := range map[string]struct {
		change func(at string) error
		sum    string
	}{
		"a hash that went away, summed beside a GOWORK of another name": {sum: "ci.work.sum", change: func(at string) error { return os.Remove(at + ".ziphash") }},
		"an extraction that did not finish":                             {sum: "m/go.sum", change: func(at string) error { return os.WriteFile(at+".partial", nil, 0o600) }},
	} {
		t.Run(name, func(t *testing.T) {
			mods := t.TempDir()
			dir, cache := t.TempDir(), t.TempDir()
			t.Setenv("GOFLAGS", "")
			t.Setenv("GOPROXY", "off")
			t.Setenv("GOMODCACHE", mods)
			t.Setenv("GOWORK", filepath.Join(dir, "ci.work"))
			calls := recordedCalls(t, "")
			write(t, dir, listedModule)
			write(t, dir, map[string]string{"ci.work": listedModule["go.work"], tc.sum: "example.com/z v1.0.0 h1:x\n"})
			at := filepath.Join(mods, "cache", "download", "example.com", "z", "@v", "v1.0.0")
			write(t, filepath.Dir(at), map[string]string{"v1.0.0.ziphash": "h1:x"})
			for _, want := range []bool{true, false} {
				if code, out, listed := listsAgain(t, dir, cache, calls); code != 0 || listed != want {
					t.Fatalf("exit %d, listed %v, want 0 and %v\n%s", code, listed, want, out)
				}
			}
			if err := tc.change(at); err != nil {
				t.Fatal(err)
			}
			if _, out, listed := listsAgain(t, dir, cache, calls); !listed {
				t.Errorf("not listed again\n%s", out)
			}
		})
	}
}
