package app_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const readsFile = "import (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestRead(t *testing.T) {\n\tif b, err := os.ReadFile(\"FILE\"); err != nil || string(b) != \"good\" {\n\t\tt.Fatalf(\"read %q %v\", b, err)\n\t}\n}\n"

const catsFile = "import (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestRead(t *testing.T) {\n\tif b, err := exec.Command(\"cat\", \"FILE\").Output(); err != nil || string(b) != \"good\" {\n\t\tt.Fatalf(\"read %q %v\", b, err)\n\t}\n}\n"

func TestAFileOfTheModuleOutsideTheRepositoryIsAnInput(t *testing.T) {
	const shared = "../shared/x"
	cases := []struct {
		name, work, from, repo, file string
		files                        map[string]string
		args                         []string
	}{
		{name: "go.work over two repositories", work: "go.work", from: "a", repo: "a", file: "b/testdata/x", args: []string{"./...", "../b/..."}, files: map[string]string{
			"go.work": "go 1.24\n\nuse (\n\t./a\n\t./b\n)\n", "a/go.mod": modOf, "a/a_test.go": "package a\n\n" + passing,
			"b/go.mod": "module example.com/b\n\ngo 1.24\n", "b/b_test.go": "package b\n\n" + strings.ReplaceAll(readsFile, "FILE", "testdata/x")}},
		{name: "a child process in another repository", work: "go.work", from: "a", repo: "a", file: "b/testdata/x", args: []string{"./...", "../b/..."}, files: map[string]string{
			"go.work": "go 1.24\n\nuse (\n\t./a\n\t./b\n)\n", "a/go.mod": modOf, "a/a_test.go": "package a\n\n" + passing,
			"b/go.mod": "module example.com/b\n\ngo 1.24\n", "b/b_test.go": "package b\n\n" + strings.ReplaceAll(catsFile, "FILE", "testdata/x")}},
		{name: "no repository, started in a subfolder", from: "p", file: "shared/x", args: []string{"./..."}, files: map[string]string{
			"go.mod": modOf, "p/p_test.go": "package p\n\n" + strings.ReplaceAll(readsFile, "FILE", shared)}},
		{name: "repository inside the module", from: "p", repo: "p", file: "shared/x", args: []string{"./..."}, files: map[string]string{
			"go.mod": modOf, "p/p_test.go": "package p\n\n" + strings.ReplaceAll(readsFile, "FILE", shared)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env(t)
			dir := t.TempDir()
			write(t, dir, c.files)
			write(t, dir, map[string]string{c.file: "good"})
			if c.repo != "" {
				git(t, filepath.Join(dir, c.repo), "init", "-q", "-b", "main")
			}
			if c.work != "" {
				t.Setenv("GOWORK", filepath.Join(dir, c.work))
			}
			from := filepath.Join(dir, c.from)
			if first, again, out := answers(t, from, c.args...); first != 0 || again != 0 || !strings.Contains(out, "(cached)") {
				t.Fatalf("codes %d and %d, want a pass and its replay\n%s", first, again, out)
			}
			write(t, dir, map[string]string{c.file: "bad"})
			if first, again, out := answers(t, from, c.args...); first == 0 || again == 0 {
				t.Errorf("codes %d and %d after a change of %s, want two failures\n%s", first, again, c.file, out)
			}
		})
	}
}
