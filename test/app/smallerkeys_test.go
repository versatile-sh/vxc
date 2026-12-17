package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const checksV = "package a\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) {\n\tif V != 1 {\n\t\tt.Fatal(V)\n\t}\n}\n"

func needsBIn(dir string) string {
	return modOf + "\nrequire example.com/b v1.0.0\n\nreplace example.com/b => ./" + dir + "\n"
}

func TestAFileNamedInGOFLAGSIsFollowedAsGoDoes(t *testing.T) {
	overlay := func(t *testing.T, dir, v string) {
		t.Helper()
		write(t, dir, map[string]string{"o.json": `{"Replace":{"` + filepath.ToSlash(filepath.Join(dir, "v.go")) + `":"` + filepath.ToSlash(filepath.Join(dir, "v.txt")) + `"}}`, "v.txt": "package a\n\nvar V = " + v + "\n"})
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(dir, "o.json"))
	}
	modfile := func(t *testing.T, dir, v string) {
		t.Helper()
		write(t, dir, map[string]string{"alt.mod": needsBIn("b" + v)})
		t.Setenv("GOFLAGS", "-modfile=alt.mod")
	}
	b := func(v string) string { return "package b\n\nvar V = " + v + "\n" }
	for name, c := range map[string]struct {
		files map[string]string
		set   func(t *testing.T, dir, v string)
	}{
		"-overlay": {map[string]string{"go.mod": modOf, "v.go": "package a\n\nvar V = 0\n", "a_test.go": checksV}, overlay},
		"-modfile": {map[string]string{
			"go.mod": needsBIn("b1"), "b1/go.mod": "module example.com/b\n\ngo 1.24\n", "b2/go.mod": "module example.com/b\n\ngo 1.24\n", "b1/b.go": b("1"), "b2/b.go": b("2"),
			"a.go": "package a\n\nimport \"example.com/b\"\n\nvar V = b.V\n", "a_test.go": checksV,
		}, modfile},
	} {
		for _, build := range []string{"go", "scheduled"} {
			t.Run(name+" "+build, func(t *testing.T) {
				dir := coverRepo(t, c.files)
				c.set(t, dir, "1")
				if first, again, out := answers(t, dir, "-build", build); first != 0 || again != 0 {
					t.Fatalf("codes %d and %d, go test passes\n%s", first, again, out)
				}
				c.set(t, dir, "2")
				if first, again, out := answers(t, dir, "-build", build); first == 0 || again == 0 {
					t.Errorf("codes %d and %d after the file changed, go test fails\n%s", first, again, out)
				}
			})
		}
	}
}

func TestAModuleWithoutAGoLineIsCompiledAsGo116(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.mod": "module example.com/a\n", "a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestLoop(t *testing.T) {\n\tvar f []func() int\n\tfor i := 0; i < 3; i++ {\n\t\tf = append(f, func() int { return i })\n\t}\n\tif f[0]() != 0 {\n\t\tt.Fatal(f[0]())\n\t}\n}\n"})
	if first, again, out := answers(t, dir, "-build", "scheduled"); first == 0 || again == 0 {
		t.Errorf("codes %d and %d, go test fails\n%s", first, again, out)
	}
	if code, out := goTest(t, dir, "./..."); code == 0 {
		t.Errorf("go test: code %d\n%s", code, out)
	}
}

func TestATestThatAsksForItsFolderIsNotReplayedInAnother(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestFolder(t *testing.T) {\n\tif d, err := os.Getwd(); err != nil || strings.Contains(d, \"second\") {\n\t\tt.Fatal(d, err)\n\t}\n}\n"})
	t.Setenv("PWD", "/")
	if first, again, out := answers(t, dir); first != 0 || again != 0 || !strings.Contains(out, "(cached)") {
		t.Fatalf("codes %d and %d\n%s", first, again, out)
	}
	second := filepath.Join(t.TempDir(), "second")
	if err := os.CopyFS(second, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	if first, _, out := answers(t, second); first == 0 {
		t.Errorf("the pass of another folder was replayed\n%s", out)
	}
}
