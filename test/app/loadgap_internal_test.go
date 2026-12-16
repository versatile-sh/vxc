package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAnEditBetweenTheLoadAndTheKeysIsNeverStoredAsTested(t *testing.T) {
	const (
		ignored = "//go:build ignore\n\n"
		spoil   = "package a\n\nfunc init() { value += 100 }\n"
		heal    = "package a\n\nfunc init() { value -= 100 }\n"
		adds    = "package a\n\nimport \"example.com/gap/%s\"\n\nfunc init() { value += n.N }\n"
		embeds  = "package a\n\nimport \"embed\"\n\n//go:embed data\nvar data embed.FS\n\nfunc init() {\n\tif _, err := data.ReadFile(\"data/bad.txt\"); err == nil {\n\t\tvalue += 100\n\t}\n}\n"
	)
	n := func(v int) string { return fmt.Sprintf("package n\n\n// N is added.\nconst N = %d\n", v) }
	for name, c := range map[string]struct {
		base          int
		before, after map[string]string
	}{
		"a new file":                    {after: map[string]string{"a/x.go": spoil}},
		"a build constraint is removed": {before: map[string]string{"a/x.go": ignored + spoil}, after: map[string]string{"a/x.go": spoil}},
		"a build constraint is added":   {base: 100, before: map[string]string{"a/x.go": heal}, after: map[string]string{"a/x.go": ignored + heal}},
		"a file is deleted":             {base: 100, before: map[string]string{"a/x.go": heal}, after: map[string]string{"a/x.go": ""}},
		"another import":                {before: map[string]string{"low/n.go": n(0), "high/n.go": n(100), "a/x.go": fmt.Sprintf(adds, "low")}, after: map[string]string{"a/x.go": fmt.Sprintf(adds, "high")}},
		"a new embedded file":           {before: map[string]string{"a/data/ok.txt": "x", "a/x.go": embeds}, after: map[string]string{"a/data/bad.txt": "x"}},
	} {
		t.Run(name, func(t *testing.T) {
			for k, v := range map[string]string{"GOWORK": "off", "GOFLAGS": "", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "VXTEST_VET_ENGINE": "go"} {
				t.Setenv(k, v)
			}
			for _, k := range []string{"VXTEST_CACHE", "VXTEST_OBJECT_CACHE", "VXTEST_BINARY_CACHE", "XDG_CACHE_HOME"} {
				t.Setenv(k, t.TempDir())
			}
			dir := t.TempDir()
			put := func(name, body string) {
				t.Helper()
				p := filepath.Join(dir, name)
				if body == "" {
					if err := os.Remove(p); err != nil {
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
			}
			run := func() (int, string) {
				var out, errOut bytes.Buffer
				code := Test(t.Context(), dir, []string{"-all", "-build", "scheduled", "./..."}, &out, &errOut)
				return code, out.String() + errOut.String()
			}
			body := func(n int) { put("a/a.go", fmt.Sprintf("package a\n\nvar value = %d\n", c.base+n)) }
			put("go.mod", "module example.com/gap\n\ngo 1.26\n")
			put("a/a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestValue(t *testing.T) {\n\tif value >= 100 {\n\t\tt.Fatal(\"value is\", value)\n\t}\n}\n")
			body(1)
			for f, text := range c.before {
				put(f, text)
			}
			if code, out := run(); code != 0 {
				t.Fatalf("first run: exit %d\n%s", code, out)
			}
			body(2)
			saved := false
			loadedSeam = func() {
				if !saved {
					saved = true
					for f, text := range c.after {
						put(f, text)
					}
				}
			}
			t.Cleanup(func() { loadedSeam = nil })
			code, out := run()
			if !saved {
				t.Fatal("the file was not saved during the run")
			}
			t.Logf("the run with the late file: exit %d\n%s", code, out)
			past := time.Now().Add(-time.Hour)
			for _, f := range []string{"a/a.go", "a/x.go", "a/a_test.go"} {
				if err := os.Chtimes(filepath.Join(dir, f), past, past); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			}
			for range 2 {
				if code, out = run(); code != 1 || !strings.Contains(out, "value is 10") || strings.Contains(out, "(cached)") {
					t.Fatalf("the change makes the test fail, exit %d\n%s", code, out)
				}
			}
		})
	}
}

func TestARunWithoutAnEditIsStoredAtOnce(t *testing.T) {
	for k, v := range map[string]string{"GOWORK": "off", "GOFLAGS": "", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "VXTEST_VET_ENGINE": "go"} {
		t.Setenv(k, v)
	}
	for _, k := range []string{"VXTEST_CACHE", "VXTEST_OBJECT_CACHE", "VXTEST_BINARY_CACHE", "XDG_CACHE_HOME"} {
		t.Setenv(k, t.TempDir())
	}
	dir := t.TempDir()
	for f, text := range map[string]string{"go.mod": "module example.com/still\n\ngo 1.26\n", "a.go": "package a\n", "a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []bool{false, true} {
		var out, errOut bytes.Buffer
		if code := Test(t.Context(), dir, []string{"-all", "-build", "scheduled", "./..."}, &out, &errOut); code != 0 || strings.Contains(out.String(), "(cached)") != want {
			t.Fatalf("exit %d, want cached %t\n%s%s", code, want, out.String(), errOut.String())
		}
	}
}

func TestABinaryThatGoBuiltBeforeTheKeysIsNotKeptUnderThem(t *testing.T) {
	for k, v := range map[string]string{"GOWORK": "off", "GOFLAGS": "", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "VXTEST_VET_ENGINE": "go"} {
		t.Setenv(k, v)
	}
	for _, k := range []string{"VXTEST_CACHE", "VXTEST_OBJECT_CACHE", "VXTEST_BINARY_CACHE", "XDG_CACHE_HOME"} {
		t.Setenv(k, t.TempDir())
	}
	dir := t.TempDir()
	put := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put("go.mod", "module example.com/early\n\ngo 1.26\n")
	put("a.go", "package a\n\nvar value = 1\n")
	put("a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestValue(t *testing.T) {\n\tif value != 1 {\n\t\tt.Fatal(\"value is\", value)\n\t}\n}\n")
	time.Sleep(30 * time.Millisecond)
	run := func(more ...string) (int, string) {
		var out, errOut bytes.Buffer
		code := Test(t.Context(), dir, append([]string{"-all", "-build", "go", "./...", "--"}, more...), &out, &errOut)
		return code, out.String() + errOut.String()
	}
	saved := false
	loadedSeam = func() {
		if saved {
			return
		}
		for end := time.Now().Add(2 * time.Minute); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if early, _ := filepath.Glob(filepath.Join(os.Getenv("VXTEST_BINARY_CACHE"), scratchGlob, "spec", "*.test")); len(early) > 0 {
				saved = true
				put("a.go", "package a\n\nvar value = 2\n")
				return
			}
		}
	}
	t.Cleanup(func() { loadedSeam = nil })
	code, out := run("-count=1")
	if !saved {
		t.Fatalf("no binary was built before the keys: exit %d\n%s", code, out)
	}
	t.Logf("the run that tested the old source: exit %d\n%s", code, out)
	for _, more := range [][]string{nil, {"-count=1"}} {
		if code, out = run(more...); code != 1 || !strings.Contains(out, "value is 2") {
			t.Errorf("%q: the new source fails its test, exit %d\n%s", more, code, out)
		}
	}
}

const scratchGlob = ".tmp-run-*"
