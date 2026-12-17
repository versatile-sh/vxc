package app_test

import (
	"strings"
	"testing"
)

var readsADependency = map[string]string{
	"go.mod":              "module example.com/m\n\ngo 1.24\n",
	"dep/dep.go":          "package dep\n\nimport \"embed\"\n\n//go:embed data_test.go note.txt\nvar Files embed.FS\n",
	"dep/note.txt":        "one",
	"dep/data_test.go":    "package dep\n",
	"dep/dep_test.go":     "package dep\n\nimport \"testing\"\n\nfunc TestDep(t *testing.T) {}\n",
	"plain/plain.go":      "package plain\n\nimport _ \"example.com/m/dep\"\n",
	"plain/plain_test.go": "package plain\n\nimport \"testing\"\n\nfunc TestPlain(t *testing.T) {}\n",
	"embed/embed_test.go": "package embed\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/dep\"\n)\n\nfunc TestEmbed(t *testing.T) {\n\tfor _, f := range []string{\"data_test.go\", \"note.txt\"} {\n\t\tif b, _ := dep.Files.ReadFile(f); len(b) > 13 {\n\t\t\tt.Fatalf(\"%s is longer: %q\", f, b)\n\t\t}\n\t}\n}\n",
	"read/read_test.go":   "package read\n\nimport (\n\t\"os\"\n\t\"strings\"\n\t\"testing\"\n\n\t_ \"example.com/m/dep\"\n)\n\nfunc TestRead(t *testing.T) {\n\tif b, _ := os.ReadFile(\"../dep/dep_test.go\"); strings.Contains(string(b), \"edited\") {\n\t\tt.Fatal(\"edited\")\n\t}\n}\n",
	"list/list_test.go":   "package list\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t_ \"example.com/m/dep\"\n)\n\nfunc TestList(t *testing.T) {\n\tif all, _ := os.ReadDir(\"../dep\"); len(all) > 4 {\n\t\tt.Fatal(len(all))\n\t}\n}\n",
	"child/child_test.go": "package child\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n\n\t_ \"example.com/m/dep\"\n)\n\nfunc TestChild(t *testing.T) {\n\tif exec.Command(\"grep\", \"-q\", \"edited\", \"../dep/dep_test.go\").Run() == nil {\n\t\tt.Fatal(\"edited\")\n\t}\n}\n",
}

func TestAnEditedTestFileLinksOnlyItsOwnPackage(t *testing.T) {
	for _, build := range []string{"go", "scheduled"} {
		dir := coverRepo(t, readsADependency)
		args := []string{"-all", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./plain", "./embed"}
		if code, out, errOut := run(t, dir, args...); code != 0 {
			t.Fatalf("%s: code %d\n%s%s", build, code, out, errOut)
		}
		write(t, dir, map[string]string{"dep/dep_test.go": readsADependency["dep/dep_test.go"] + "\nvar edited = 1\n"})
		if code, out, built := builds(t, dir, args...); code != 0 || strings.Count(out, "(cached)") != 2 || built {
			t.Errorf("%s: code %d, built %v after an edit of a test file that neither package holds\n%s", build, code, built, out)
		}
	}
}

func TestWhatReadsTheTestFilesOfADependencyRunsAgain(t *testing.T) {
	for _, c := range []struct{ name, file, body, pkg string }{
		{"the test reads it", "dep/dep_test.go", readsADependency["dep/dep_test.go"] + "// edited\n", "read"},
		{"a program that the test starts reads it", "dep/dep_test.go", readsADependency["dep/dep_test.go"] + "// edited\n", "child"},
		{"the test lists the folder", "dep/new_test.go", "package dep\n", "list"},
		{"the dependency embeds a test file", "dep/data_test.go", "package dep\n\n// edited\n", "embed"},
		{"the dependency embeds another file", "dep/note.txt", "a longer note than one", "embed"},
	} {
		for _, build := range []string{"go", "scheduled"} {
			t.Run(c.name+" "+build, func(t *testing.T) {
				dir := coverRepo(t, readsADependency)
				args := []string{"-all", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./" + c.pkg}
				for range 2 {
					if code, out, errOut := run(t, dir, args...); code != 0 {
						t.Fatalf("before the edit: code %d\n%s%s", code, out, errOut)
					}
				}
				write(t, dir, map[string]string{c.file: c.body})
				if code, out := goTest(t, dir, "./"+c.pkg); code == 0 {
					t.Fatalf("go test passes\n%s", out)
				}
				if code, out, errOut := run(t, dir, args...); code == 0 {
					t.Errorf("go test fails and ours passes\n%s%s", out, errOut)
				}
			})
		}
	}
}

func TestAnExcludedTestFileEndsTheVerdictOfAPackageWithoutTests(t *testing.T) {
	for _, build := range []string{"go", "scheduled"} {
		dir := coverRepo(t, map[string]string{
			"go.mod":             "module example.com/m\n\ngo 1.24\n",
			"bare/b.go":          "package bare\n",
			"bare/never_test.go": "//go:build never\n\npackage bare\n",
		})
		freshVxtestCaches(t)
		args := []string{"-all", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./..."}
		if code, out, _ := builds(t, dir, args...); code != 0 {
			t.Fatalf("%s: code %d\n%s", build, code, out)
		}
		if code, out, built := builds(t, dir, args...); code != 0 || built {
			t.Fatalf("%s: the verdict was not remembered: code %d\n%s", build, code, out)
		}
		write(t, dir, map[string]string{"bare/never_test.go": "//go:build never\n// +build other\n\npackage bare\n"})
		if _, out, built := builds(t, dir, args...); !built {
			t.Errorf("%s: vet reads the build lines of an excluded file, and nobody asked go after an edit of one\n%s", build, out)
		}
	}
}
