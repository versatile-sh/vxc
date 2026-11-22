package conformance

import (
	"slices"
	"strings"
)

func vt(name, category, tags, summary string, base []string, change ...string) gen {
	files := append([]string{"go.mod", gomod("example.com/m")}, base...)
	for i := 0; i+1 < len(change); i += 2 {
		files = append(files, changeDir+change[i], change[i+1])
	}
	return gen{name: name, tool: "vxtest", peers: "go-test", category: category, tags: "vxtest " + tags, summary: summary, files: files}
}

type pkgShape struct{ name, fn, typ, good, bad, imports, body string }

var chain = []pkgShape{
	{"a", "N", "int", "1", "2", "", "1"},
	{"b", "M", "int", "2", "3", "example.com/m/a", "2 * a.N()"},
	{"c", "K", "int", "3", "4", "example.com/m/b", "b.M() + 1"},
	{"d", "S", "string", "\"s\"", "\"t\"", "", "\"s\""},
}

func (p pkgShape) lib(body string) string {
	src := "package " + p.name + "\n\n"
	if p.imports != "" {
		src += "import \"" + p.imports + "\"\n\n"
	}
	return src + "// " + p.fn + " is a value.\nfunc " + p.fn + "() " + p.typ + " { return " + body + " }\n"
}

func (p pkgShape) test(body string, imports ...string) string {
	src := "package " + p.name + "\n\nimport (\n"
	for _, i := range append([]string{"testing"}, imports...) {
		src += "\t\"" + i + "\"\n"
	}
	return src + ")\n\nfunc Test" + p.fn + "(t *testing.T) {\n" + body + "}\n"
}

func (p pkgShape) check() string {
	return "\tif " + p.fn + "() != " + p.good + " {\n\t\tt.Fatal(" + p.fn + "())\n\t}\n"
}

func chainBase() []string {
	var out []string
	for _, p := range chain {
		out = append(out, p.name+"/"+p.name+".go", p.lib(p.body), p.name+"/"+p.name+"_test.go", p.test(p.check()))
	}
	return out
}

func xtestBase() []string {
	a := chain[0]
	return []string{"a/a.go", a.lib(a.body), "a/x_test.go", "package a_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/a\"\n)\n\nfunc TestX(t *testing.T) {\n\tif a.N() != 1 {\n\t\tt.Fatal()\n\t}\n}\n",
		"d/d.go", chain[3].lib(chain[3].body), "d/d_test.go", chain[3].test(chain[3].check())}
}

func kinds(p pkgShape) []struct {
	id, category, tags, summary string
	change                      []string
} {
	dir := p.name + "/"
	return []struct {
		id, category, tags, summary string
		change                      []string
	}{
		{"lib-wrong", Finding, "fail", "a library returns another value: its test and its dependents' fail", []string{dir + p.name + ".go", p.lib(p.bad)}},
		{"lib-comment", Success, "pass", "only a doc comment of the library changes", []string{dir + p.name + ".go", strings.Replace(p.lib(p.body), "is a value", "is still a value", 1)}},
		{"lib-build-fail", Finding, "build-fail", "the library does not compile: it and its dependents fail", []string{dir + p.name + ".go", "package " + p.name + "\n\n// " + p.fn + " is broken.\nfunc " + p.fn + "() " + p.typ + " { return nil }\n"}},
		{"init-panic", Finding, "fail panic", "a new file whose initialiser panics", []string{dir + "init.go", "package " + p.name + "\n\nvar _ = func() int { panic(\"init\") }()\n"}},
		{"embed-wrong", Finding, "fail embed", "the library returns an embedded file with another value", []string{dir + "v.txt", "x", dir + "embed.go", "package " + p.name + "\n\nimport _ \"embed\"\n\n//go:embed v.txt\nvar v string\n\nvar _ = len(v)\n", dir + p.name + "_test.go", p.test("\tif v != \"y\" {\n\t\tt.Fatal(v)\n\t}\n")}},
		{"test-fail", Finding, "fail", "only the test file changes and fails", []string{dir + p.name + "_test.go", p.test("\tt.Fatal(\"no\")\n")}},
		{"test-panic", Finding, "fail panic", "the changed test panics", []string{dir + p.name + "_test.go", p.test("\tpanic(\"boom\")\n")}},
		{"test-skip", Success, "skip", "the changed test skips", []string{dir + p.name + "_test.go", p.test("\tt.Skip(\"later\")\n")}},
		{"test-build-fail", Finding, "build-fail", "the changed test does not compile", []string{dir + p.name + "_test.go", p.test("\tvar x int = \"s\"\n\t_ = x\n")}},
		{"new-test-file", Finding, "fail", "a new failing test file", []string{dir + "new_test.go", "package " + p.name + "\n\nimport \"testing\"\n\nfunc TestNew(t *testing.T) { t.Error(\"new\") }\n"}},
		{"testdata", Finding, "fail testdata", "the test reads a testdata file that changes", []string{dir + p.name + "_test.go", p.test("\tb, _ := os.ReadFile(\"testdata/x.txt\")\n\tif string(b) != \"x\" {\n\t\tt.Fatal(string(b))\n\t}\n", "os"), dir + "testdata/x.txt", "y"}},
		{"timeout", Finding, "fail timeout", "the changed test runs past -timeout", []string{dir + p.name + "_test.go", p.test("\ttime.Sleep(3 * time.Second)\n", "time")}},
		{"test-main", Finding, "fail", "a TestMain that exits 1", []string{dir + "main_test.go", "package " + p.name + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) { m.Run(); os.Exit(1) }\n"}},
		{"os-exit", Finding, "fail", "a test that calls os.Exit(0)", []string{dir + p.name + "_test.go", p.test("\tos.Exit(0)\n", "os")}},
		{"example", Finding, "fail", "an example whose output does not match", []string{dir + "x_test.go", "package " + p.name + "\n\nimport \"fmt\"\n\nfunc Example" + p.fn + "() {\n\tfmt.Println(" + p.fn + "())\n\t// Output: nope\n}\n"}},
		{"parallel", Finding, "fail", "parallel subtests where one fails", []string{dir + p.name + "_test.go", p.test("\tfor _, n := range []int{1, 2} {\n\t\tt.Run(\"\", func(t *testing.T) {\n\t\t\tt.Parallel()\n\t\t\tif n == 2 {\n\t\t\t\tt.Fail()\n\t\t\t}\n\t\t})\n\t}\n")}},
		{"fuzz-seed", Finding, "fail fuzz", "a fuzz test with a failing seed", []string{dir + "f_test.go", "package " + p.name + "\n\nimport \"testing\"\n\nfunc FuzzF(f *testing.F) {\n\tf.Fuzz(func(t *testing.T, s string) {\n\t\tif s == \"bad\" {\n\t\t\tt.Fatal(s)\n\t\t}\n\t})\n}\n", dir + "testdata/fuzz/FuzzF/seed", "go test fuzz v1\nstring(\"bad\")\n"}},
		{"deleted-test", Success, "pass", "the test file is deleted", []string{dir + p.name + "_test.go.deleted", ""}},
	}
}

func vxtestScenarios() []gen {
	var out []gen
	add := func(name, category, tags, summary string, base []string, change ...string) {
		out = append(out, vt(name, category, tags, summary, base, change...))
	}
	for _, p := range chain {
		for _, k := range kinds(p) {
			tags := k.tags
			if p.name != "c" {
				tags += " slow"
			}
			add("chain/"+p.name+"-"+k.id, k.category, tags, k.summary+", in "+p.name+" of the chain a <- b <- c, d alone", chainBase(), k.change...)
		}
	}
	for _, k := range kinds(chain[0]) {
		if strings.Contains(k.change[0], "_test.go") {
			continue
		}
		add("xtest/"+k.id, k.category, k.tags+" slow", k.summary+", in a package tested only by an external test", xtestBase(), k.change...)
	}
	ext := pkgShape{name: "a_test", fn: "X"}
	for _, k := range kinds(ext) {
		testOnly := k.id != "example" && !strings.HasPrefix(k.id, "lib-")
		for i := 0; i < len(k.change); i += 2 {
			if strings.HasSuffix(k.change[i], ".go") && !strings.HasSuffix(k.change[i], "_test.go") {
				testOnly = false
			}
		}
		if !testOnly {
			continue
		}
		change := slices.Clone(k.change)
		for i := 0; i < len(change); i += 2 {
			change[i] = strings.Replace(strings.Replace(change[i], "a_test/a_test_test.go", "a/x_test.go", 1), "a_test/", "a/", 1)
		}
		add("xtest/external-"+k.id, k.category, k.tags+" slow", strings.Replace(k.summary, "test", "external test", 1)+", in a package tested only by an external test", xtestBase(), change...)
	}
	cb := chainBase()
	add("chain/no-change", Success, "pass", "nothing changed", cb)
	add("chain/new-failing-package", Finding, "fail", "a new package with a failing test", cb, "e/e.go", "package e\n", "e/e_test.go", "package e\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) { t.Error(\"e\") }\n")
	add("chain/new-passing-package", Success, "pass", "a new package with a passing test", cb, "e/e.go", "package e\n", "e/e_test.go", "package e\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) {}\n")
	add("chain/go-mod", Success, "pass", "a go.mod change that keeps every test passing", cb, "go.mod", gomod("example.com/m")+"\n// touched\n")
	add("chain/root-file", Success, "pass", "a file outside every package changes", cb, "README.md", "changed\n")
	add("chain/two-changes", Finding, "fail", "a wrong value in a and a failing test in d", cb, "a/a.go", chain[0].lib("2"), "d/d_test.go", chain[3].test("\tt.Fatal()\n"))
	add("chain/fix-and-break", Finding, "fail", "b's library breaks while c's test is rewritten to expect it", cb, "b/b.go", chain[1].lib("3 * a.N()"), "c/c_test.go", chain[2].test("\tif K() != 4 {\n\t\tt.Fatal(K())\n\t}\n"))
	add("chain/skip-and-fail", Finding, "fail skip", "c's test skips while d's fails", cb, "c/c_test.go", chain[2].test("\tt.Skip()\n"), "d/d_test.go", chain[3].test("\tt.Fatal()\n"))
	add("chain/comment-and-panic", Finding, "fail panic", "a doc comment of a changes while b's test panics", cb, "a/a.go", strings.Replace(chain[0].lib("1"), "is a value", "is one", 1), "b/b_test.go", chain[1].test("\tpanic(1)\n"))
	add("chain/delete-and-add", Finding, "fail", "d's test is deleted and a new package fails", cb, "d/d_test.go.deleted", "", "e/e.go", "package e\n", "e/e_test.go", "package e\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) { t.Error(\"e\") }\n")
	add("chain/b-and-c-wrong", Finding, "fail", "b and c both return other values", cb, "b/b.go", chain[1].lib("3"), "c/c.go", chain[2].lib("9"))
	envTest := "package e\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestE(t *testing.T) {\n\tif os.Getenv(\"RUNNER_TEMP\") == \"fail\" {\n\t\tt.Fatal(\"fail\")\n\t}\n}\n"
	add("count/one-pass", Success, "pass count", "a test that fails only when a machine-local variable says so passes; its result must not be stored under -count=1", cb, "e/e.go", "package e\n", "e/e_test.go", envTest)
	out[len(out)-1].env = "RUNNER_TEMP=pass"
	add("count/one-rerun", Finding, "fail count", "the same test fails on the same source: -count=1 runs it again, as go test does, instead of reusing the result count/one-pass left", cb, "e/e.go", "package e\n", "e/e_test.go", envTest)
	out[len(out)-1].env = "RUNNER_TEMP=fail"
	gb := gherkinBase()
	add("gherkin/feature-wrong", Finding, "fail gherkin", "a feature file outside every package, read through a godog-style Paths option, expects another value", gb, "features/add.feature", feature("2", "4"))
	add("gherkin/feature-new-scenario", Success, "pass gherkin", "a passing scenario is added to the feature file", gb, "features/add.feature", feature("2", "3")+"\n  Scenario: two\n    Given 1 plus 1\n    Then it is 2\n")
	add("gherkin/feature-local-wrong", Finding, "fail gherkin", "a feature file inside the package directory expects another value", gb, "g/local.feature", feature("1", "5"))
	add("gherkin/feature-docs", Success, "pass gherkin", "a markdown file next to the features changes", gb, "features/README.md", "changed\n")
	for i := range out {
		if strings.Contains(out[i].name, "timeout") {
			out[i].args = "-timeout=1s"
		}
	}
	return out
}

func feature(add, want string) string {
	return "Feature: add\n\n  Scenario: one\n    Given 1 plus " + add + "\n    Then it is " + want + "\n"
}

func gherkinBase() []string {
	runner := `package g

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type Options struct {
	Paths []string
}

func run(t *testing.T, opts Options) {
	for _, dir := range opts.Paths {
		files, _ := filepath.Glob(filepath.Join(dir, "*.feature"))
		if strings.HasSuffix(dir, ".feature") {
			files = []string{dir}
		}
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, sc := range strings.Split(string(src), "Scenario: ")[1:] {
				lines := strings.Split(sc, "\n")
				t.Run(strings.TrimSpace(lines[0]), func(t *testing.T) {
					var a, b, want int
					for _, l := range lines[1:] {
						f := strings.Fields(l)
						switch {
						case len(f) == 4 && f[0] == "Given":
							a, _ = strconv.Atoi(f[1])
							b, _ = strconv.Atoi(f[3])
						case len(f) == 4 && f[0] == "Then":
							want, _ = strconv.Atoi(f[3])
						}
					}
					if Add(a, b) != want {
						t.Fatalf("%d + %d = %d, want %d", a, b, Add(a, b), want)
					}
				})
			}
		}
	}
}

func TestFeatures(t *testing.T) {
	run(t, Options{Paths: []string{"../features", "local.feature"}})
}
`
	return append(chainBase(), "g/g.go", "package g\n\n// Add returns a plus b.\nfunc Add(a, b int) int { return a + b }\n", "g/g_test.go", runner,
		"g/local.feature", feature("1", "2"), "features/add.feature", feature("2", "3"), "features/README.md", "features\n")
}
