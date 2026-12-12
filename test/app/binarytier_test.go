package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnEditThatLeavesTheCompiledCodeAloneReplaysTheDependentsResults(t *testing.T) {
	for _, build := range []string{"go", "native"} {
		t.Run(build, func(t *testing.T) {
			env(t)
			dir := t.TempDir()
			write(t, dir, map[string]string{
				"go.mod":      "module example.com/b\n\ngo 1.22\n",
				"d/d.go":      "package d\n\nfunc V() int { return 1 }\n",
				"u/u.go":      "package u\n\nimport \"example.com/b/d\"\n\nfunc W() int { return d.V() }\n",
				"u/u_test.go": "package u\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) {\n\tif W() != 1 {\n\t\tt.Fatal(W())\n\t}\n}\n",
			})
			git(t, dir, "init", "-q", "-b", "main")
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "base")
			args := []string{"-all", "-build", build, "-cache", t.TempDir(), "./u"}
			if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
				t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
			}
			write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 1 }\n\n// an edit the compiler never sees\n"})
			code, out, errOut := run(t, dir, args...)
			if code != 0 || !strings.Contains(out, "ok  \texample.com/b/u\t(cached)") {
				t.Fatalf("a comment in a dependency must replay the dependent's result: code %d out %q err %q", code, out, errOut)
			}
			if code, out, errOut = run(t, dir, args...); code != 0 || !strings.Contains(out, "ok  \texample.com/b/u\t(cached)") {
				t.Fatalf("the replay must hit the source key the next run: code %d out %q err %q", code, out, errOut)
			}
			write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 2 }\n"})
			code, out, errOut = run(t, dir, args...)
			if code != 1 || strings.Contains(out, "(cached)") || !strings.Contains(out, "FAIL\texample.com/b/u") {
				t.Fatalf("a changed dependency must rerun the dependent: code %d out %q err %q", code, out, errOut)
			}
		})
	}
}

func TestAReplayByBinaryContentNeverSurvivesAChangedInput(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":            "module example.com/b\n\ngo 1.22\n",
		"d/d.go":            "package d\n\nfunc V() int { return 1 }\n",
		"u/u.go":            "package u\n\nimport \"example.com/b/d\"\n\nfunc W() int { return d.V() }\n",
		"u/testdata/in.txt": "good\n",
		"u/u_test.go":       "package u\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestW(t *testing.T) {\n\tb, err := os.ReadFile(\"testdata/in.txt\")\n\tif err != nil || string(b) != \"good\\n\" || W() != 1 || os.Getenv(\"VXTEST_BIN_MODE\") == \"fail\" {\n\t\tt.Fatal(\"bad input\")\n\t}\n}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-all", "-build", "native", "-cache", t.TempDir(), "./u"}
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 1 }\n\n// an edit the compiler never sees\n"})
	if code, out, errOut := run(t, dir, args...); code != 0 || !strings.Contains(out, "(cached)") {
		t.Fatalf("a comment must replay: code %d out %q err %q", code, out, errOut)
	}
	write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 1 }\n\n// another edit the compiler never sees\n", "u/testdata/in.txt": "bad\n"})
	code, out, errOut := run(t, dir, args...)
	if code != 1 || strings.Contains(out, "(cached)") || !strings.Contains(out, "FAIL\texample.com/b/u") {
		t.Fatalf("the same binary with a changed file it read must rerun: code %d out %q err %q", code, out, errOut)
	}
	write(t, dir, map[string]string{"u/testdata/in.txt": "good\n", "d/d.go": "package d\n\nfunc V() int { return 1 }\n\n// a third edit the compiler never sees\n"})
	t.Setenv("VXTEST_BIN_MODE", "fail")
	if code, out, errOut = run(t, dir, args...); code != 1 || strings.Contains(out, "(cached)") {
		t.Fatalf("the same binary with a changed variable it read must rerun: code %d out %q err %q", code, out, errOut)
	}
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o750)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestACacheRestoredAtAnotherPathStillReplaysByBinaryContent(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/b\n\ngo 1.22\n",
		"d/d.go":      "package d\n\nfunc V() int { return 1 }\n",
		"u/u.go":      "package u\n\nimport \"example.com/b/d\"\n\nfunc W() int { return d.V() }\n",
		"u/u_test.go": "package u\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) {\n\tif W() != 1 {\n\t\tt.Fatal(W())\n\t}\n}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-all", "-build", "native", "-cache", t.TempDir(), "./u"}
	first := t.TempDir()
	t.Setenv("GOCACHE", first)
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	second := filepath.Join(t.TempDir(), "restored")
	copyTree(t, first, second)
	t.Setenv("GOCACHE", second)
	write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 1 }\n\n// an edit the compiler never sees\n"})
	code, out, errOut := run(t, dir, args...)
	if code != 0 || !strings.Contains(out, "ok  \texample.com/b/u\t(cached)") {
		t.Fatalf("the same code linked with the cache at another path must replay: code %d out %q err %q", code, out, errOut)
	}
}
