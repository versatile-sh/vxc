package app_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	passing = "import \"testing\"\n\nfunc TestA(t *testing.T) {}\n"
	modOf   = "module example.com/a\n\ngo 1.24\n"
)

func answers(t *testing.T, dir string, flags ...string) (first, again int, out string) {
	t.Helper()
	first, out1, err1 := run(t, dir, append([]string{"-all", "-vet-engine", "go"}, flags...)...)
	again, out2, err2 := run(t, dir, append([]string{"-all", "-vet-engine", "go"}, flags...)...)
	return first, again, out1 + err1 + out2 + err2
}

func failsAsGoTest(t *testing.T, dir, want string) {
	t.Helper()
	if code, out := goTest(t, dir, "./..."); code == 0 || !strings.Contains(out, want) {
		t.Fatalf("go test: code %d, want a failure with %q\n%s", code, want, out)
	}
	for _, flags := range [][]string{{"-build", "go"}, {"-build", "scheduled"}, {"-build", "go", "-json"}, {"-build", "scheduled", "-json"}} {
		if first, again, out := answers(t, dir, flags...); first == 0 || again == 0 || !strings.Contains(out, want) {
			t.Errorf("%v: codes %d and %d, want two failures with %q\n%s", flags, first, again, want, out)
		}
	}
}

func TestAVendorFolderThatGoRefusesFailsTheRun(t *testing.T) {
	dir := coverRepo(t, map[string]string{
		"go.mod":                    modOf + "\nrequire example.com/b v1.0.0\n\nreplace example.com/b => ./two\n",
		"two/go.mod":                "module example.com/b\n\ngo 1.24\n",
		"two/b.go":                  "package b\n",
		"vendor/modules.txt":        "# example.com/b v1.0.0 => ./one\n## explicit; go 1.24\nexample.com/b\n# example.com/b => ./one\n",
		"vendor/example.com/b/b.go": "package b\n",
		"a_test.go":                 "package a\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/b\"\n)\n\nfunc TestA(t *testing.T) {}\n",
	})
	failsAsGoTest(t, dir, "inconsistent vendoring")
}

func TestReplacementsThatGoCallsConflictingFailTheRun(t *testing.T) {
	mod := func(name string) string {
		return "module example.com/" + name + "\n\ngo 1.24\n\nrequire example.com/l v1.0.0\n\nreplace example.com/l => ../l" + name + "\n"
	}
	dir := coverRepo(t, map[string]string{
		"go.work":     "go 1.24\n\nuse (\n\t./a\n\t./b\n)\n",
		"a/go.mod":    mod("a"),
		"b/go.mod":    mod("b"),
		"la/go.mod":   "module example.com/l\n\ngo 1.24\n",
		"lb/go.mod":   "module example.com/l\n\ngo 1.24\n",
		"la/l.go":     "package l\n",
		"lb/l.go":     "package l\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/l\"\n)\n\nfunc TestA(t *testing.T) {}\n",
	})
	t.Setenv("GOWORK", filepath.Join(dir, "go.work"))
	failsAsGoTest(t, filepath.Join(dir, "a"), "conflicting replacements")
}

const (
	modNeedsMod = "module example.com/a\n\ngo 1.26.0\n\nrequire golang.org/x/mod v0.44.0\n"
	modSums     = "golang.org/x/mod v0.44.0 h1:hg0fDBZ88WVX4qybWUskhnZCKlW/QT+FsC6RL0a8DhQ=\ngolang.org/x/mod v0.44.0/go.mod h1:xvLutBHi5/CniiRvjdOQFmiqkA+6W75eqB/YrRpUnVo=\n"
	usesMod     = "package a\n\nimport (\n\t\"testing\"\n\n\t_ \"golang.org/x/mod/semver\"\n)\n\nfunc TestA(t *testing.T) {}\n"
	usesB       = "package a\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/b\"\n)\n\nfunc TestA(t *testing.T) {}\n"
	needsB      = "module example.com/a\n\ngo 1.26.0\n\nrequire example.com/b v1.0.0\n\nreplace example.com/b => ./b\n"
)

func TestModuleFilesThatGoRefusesFailTheFirstRunToo(t *testing.T) {
	cases := []struct {
		name, want string
		files      map[string]string
	}{
		{"no line in go.sum", "missing go.sum entry", map[string]string{"go.mod": modNeedsMod, "a_test.go": usesMod}},
		{"another hash in go.sum", "checksum mismatch", map[string]string{"go.mod": modNeedsMod, "go.sum": strings.Replace(modSums, "hg0f", "hg0g", 1), "a_test.go": usesMod}},
		{"missing indirect requirement", "updates to go.mod needed", map[string]string{"go.mod": needsB, "go.sum": modSums, "a_test.go": usesB,
			"b/go.mod": strings.Replace(modNeedsMod, "example.com/a", "example.com/b", 1), "b/b.go": "package b\n\nimport _ \"golang.org/x/mod/semver\"\n"}},
		{"newer go line in a dependency", "updates to go.mod needed", map[string]string{"go.mod": strings.Replace(needsB, "1.26.0", "1.24.0", 1), "a_test.go": usesB, "b/go.mod": "module example.com/b\n\ngo 1.26.0\n", "b/b.go": "package b\n"}},
		{"replacement without go.mod", "b/go.mod", map[string]string{"go.mod": needsB, "a_test.go": usesB, "b/b.go": "package b\n"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { failsAsGoTest(t, coverRepo(t, c.files), c.want) })
	}
}

func TestAGoWorkOlderThanItsModuleFailsTheRun(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.work": "go 1.23\n\nuse ./a\n", "a/go.mod": modOf, "a/a_test.go": "package a\n\n" + passing})
	t.Setenv("GOWORK", filepath.Join(dir, "go.work"))
	failsAsGoTest(t, filepath.Join(dir, "a"), "go.work lists go 1.23")
}

func TestAPassIsNotReplayedWhileGoRefusesTheModuleFiles(t *testing.T) {
	for _, build := range []string{"go", "scheduled"} {
		dir := coverRepo(t, map[string]string{"go.mod": modNeedsMod, "go.sum": modSums, "a_test.go": usesMod})
		if first, again, out := answers(t, dir, "-build", build); first != 0 || again != 0 || !strings.Contains(out, "(cached)") {
			t.Fatalf("%s: codes %d and %d\n%s", build, first, again, out)
		}
		write(t, dir, map[string]string{"go.sum": ""})
		if first, again, out := answers(t, dir, "-build", build); first == 0 || again == 0 {
			t.Errorf("%s: codes %d and %d without go.sum\n%s", build, first, again, out)
		}
		write(t, dir, map[string]string{"go.sum": modSums + "golang.org/x/sync v0.1.0/go.mod h1:RxMgew5VJxzue5/jJTE5uejpjVlOe/izrB70Jof72aM=\n"})
		if first, _, out := answers(t, dir, "-build", build); first != 0 || !strings.Contains(out, "(cached)") {
			t.Errorf("%s: code %d with go.sum back and one more line\n%s", build, first, out)
		}
	}
}

func TestModuleFilesThatGoAcceptedAreNotAskedAboutAgain(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.mod": modOf + "\ngodebug panicnil=1\n", "a_test.go": "package a\n\n" + passing})
	goCache := t.TempDir()
	t.Setenv("GOCACHE", goCache)
	accepted := func() []string {
		found, err := filepath.Glob(filepath.Join(goCache, "vxtest-load", "accepted", "*"))
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	for range 2 {
		if first, again, out := answers(t, dir, "-build", "scheduled"); first != 0 || again != 0 || len(accepted()) != 1 {
			t.Fatalf("codes %d and %d, %q\n%s", first, again, accepted(), out)
		}
	}
	write(t, dir, map[string]string{"go.mod": modOf + "\ngodebug nosuch=1\n"})
	failsAsGoTest(t, dir, "nosuch")
}

func TestABrokenPackageDoesNotSendTheOthersToGoTest(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": "package a\n\n" + passing, "b/b_test.go": "package b\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/nosuch\"\n)\n\nfunc TestB(t *testing.T) {}\n"})
	for _, build := range []string{"go", "scheduled"} {
		first, again, out := answers(t, dir, "-build", build)
		if first == 0 || again == 0 || !strings.Contains(out, "no required module provides package") || !strings.Contains(out, "ok  \texample.com/a\t(cached)") {
			t.Errorf("%s: codes %d and %d, want the broken package refused and the other one replayed\n%s", build, first, again, out)
		}
	}
}
