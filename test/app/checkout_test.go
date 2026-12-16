package app_test

import (
	"path/filepath"
	"strings"
	"testing"
)

var twoCheckouts = map[string]string{
	"go.mod": "module example.com/ck\n\ngo 1.26\n",
	"d/d.go": "package d\n\nimport (\n\t\"path/filepath\"\n\t\"runtime\"\n)\n\n// Root is the directory this module was compiled in.\nfunc Root() string {\n\t_, file, _, _ := runtime.Caller(0)\n\treturn filepath.Dir(filepath.Dir(file))\n}\n",
	"a/a.go": "package a\n",
	"a/a_test.go": `package a

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"example.com/ck/d"
)

func TestDataBesideTheSource(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	for _, dir := range []string{filepath.Dir(file), filepath.Join(d.Root(), "a")} {
		b, err := os.ReadFile(filepath.Join(dir, "testdata", "in.txt"))
		if err != nil || string(b) != "good" {
			t.Fatal(string(b), err)
		}
	}
}
`,
	"a/testdata/in.txt": "good",
	"b/b.go":            "package b\n",
	"b/b_test.go":       "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
}

func TestACheckoutNeverRunsTheBinaryOfAnother(t *testing.T) {
	for _, build := range []string{"go", "native", "scheduled"} {
		t.Run(build, func(t *testing.T) {
			env(t)
			freshVxtestCaches(t)
			one, two := t.TempDir(), t.TempDir()
			write(t, one, twoCheckouts)
			write(t, two, twoCheckouts)
			args := []string{"-all", "-cache", t.TempDir(), "-build", build}
			if code, out, errOut := run(t, one, args...); code != 0 {
				t.Fatalf("first checkout: code %d out %q err %q", code, out, errOut)
			}
			write(t, two, map[string]string{"a/testdata/in.txt": "bad"})
			for _, more := range [][]string{nil, {"--", "-count=1"}} {
				want, goOut := goTest(t, two, "./...")
				code, out, errOut := run(t, two, append(args, more...)...)
				if want == 0 || code != want {
					t.Errorf("%q in the second checkout: code %d, go test %d; out %q err %q; go test says %q", more, code, want, out, errOut, goOut)
				}
			}
			if code, out, errOut := run(t, one, append(args, "--", "-count=1")...); code != 0 || !linkedNothing.MatchString(errOut) {
				t.Errorf("the first checkout lost its binary: code %d out %q err %q", code, out, errOut)
			}
		})
	}
}

func TestATrimmedBinaryServesEveryCheckout(t *testing.T) {
	env(t)
	freshVxtestCaches(t)
	t.Setenv("GOFLAGS", "-trimpath")
	one, two := t.TempDir(), t.TempDir()
	files := map[string]string{"go.mod": twoCheckouts["go.mod"], "b/b.go": twoCheckouts["b/b.go"], "b/b_test.go": twoCheckouts["b/b_test.go"]}
	write(t, one, files)
	write(t, two, files)
	args := []string{"-all", "-cache", t.TempDir(), "-build", "scheduled", "--", "-count=1"}
	if code, out, errOut := run(t, one, args...); code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	if code, out, errOut := run(t, two, args...); code != 0 || !linkedNothing.MatchString(errOut) {
		t.Errorf("the second checkout linked again: code %d out %q err %q", code, out, errOut)
	}
}

func TestAResultOfAnotherCheckoutIsServedUnlessTheBinaryCanTellItsPlace(t *testing.T) {
	env(t)
	freshVxtestCaches(t)
	one, two := t.TempDir(), filepath.Join(t.TempDir(), "deeper", "y")
	write(t, one, twoCheckouts)
	write(t, two, twoCheckouts)
	args := []string{"-all", "-cache", t.TempDir(), "-build", "scheduled"}
	if code, out, errOut := run(t, one, args...); code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	code, out, errOut := run(t, two, args...)
	if code != 0 || !strings.Contains(out, "ok  \texample.com/ck/b\t(cached)") || strings.Contains(out, "ok  \texample.com/ck/a\t(cached)") {
		t.Errorf("code %d out %q err %q", code, out, errOut)
	}
	if code, out, errOut := run(t, two, args...); code != 0 || strings.Count(out, "(cached)") != 2 {
		t.Errorf("again in the same directory: code %d out %q err %q", code, out, errOut)
	}
}

func TestATestOfItsOwnPathIsNotAnsweredFromAnotherCheckout(t *testing.T) {
	env(t)
	freshVxtestCaches(t)
	base := t.TempDir()
	one, two := filepath.Join(base, "good"), filepath.Join(base, "bad")
	files := map[string]string{
		"go.mod":      twoCheckouts["go.mod"],
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"runtime\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestPlace(t *testing.T) {\n\tif _, file, _, _ := runtime.Caller(0); strings.Contains(file, \"/bad/\") {\n\t\tt.Fatal(file)\n\t}\n}\n",
	}
	write(t, one, files)
	write(t, two, files)
	args := []string{"-all", "-cache", t.TempDir(), "-build", "scheduled"}
	if code, out, errOut := run(t, one, args...); code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	if want, _ := goTest(t, two, "./..."); want == 0 {
		t.Fatal("go test passes in the second checkout")
	}
	if code, out, errOut := run(t, two, args...); code == 0 {
		t.Errorf("out %q err %q", out, errOut)
	}
}

func TestAnEqualBinaryOfTheSameCheckoutAnswers(t *testing.T) {
	env(t)
	freshVxtestCaches(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/eq\n\ngo 1.26\n", "e/e.go": "package e // one\n", "e/e_test.go": "package e\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) {}\n"})
	args := []string{"-all", "-cache", t.TempDir(), "-build", "scheduled"}
	for i, text := range []string{"package e // one\n", "package e // two\n", "package e // three\n"} {
		write(t, dir, map[string]string{"e/e.go": text})
		code, out, errOut := run(t, dir, args...)
		if code != 0 || strings.Contains(out, "(cached)") != (i > 0) {
			t.Fatalf("version %d: code %d out %q err %q", i, code, out, errOut)
		}
	}
}

func TestATestThatAsksForTheNameOfItsDirectoryRunsInEachCheckout(t *testing.T) {
	for _, build := range []string{"go", "native"} {
		t.Run(build, func(t *testing.T) {
			env(t)
			freshVxtestCaches(t)
			args := []string{"-all", "-cache", t.TempDir(), "-build", build}
			for i, name := range []string{"one", "two"} {
				dir := filepath.Join(t.TempDir(), name)
				write(t, dir, map[string]string{"go.mod": "module example.com/nm\n\ngo 1.26\n", "a/a_test.go": "package a\n\nimport (\n\t\"runtime\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestWhere(t *testing.T) {\n\tif _, f, _, _ := runtime.Caller(0); !strings.Contains(f, \"/one/a/\") {\n\t\tt.Fatal(f)\n\t}\n}\n"})
				want, _ := goTest(t, dir, "./...")
				if code, out, errOut := run(t, dir, args...); code != want || code != i {
					t.Errorf("%s: code %d, go test %d; out %q err %q", name, code, want, out, errOut)
				}
			}
		})
	}
}
