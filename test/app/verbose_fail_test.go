package app_test

import (
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var verboseTiming = regexp.MustCompile(`\(\d+\.\d+s\)|\t\d+\.\d+s\n|\t\(cached\)\n`)

var verboseFailBodies = map[string]string{
	"fatal":    "func TestX(t *testing.T) {\n\tt.Log(\"hi\")\n\tt.Fatal(\"boom\")\n}\n",
	"sub":      "func TestX(t *testing.T) {\n\tt.Run(\"a\", func(t *testing.T) { t.Error(\"x\") })\n\tt.Run(\"b\", func(t *testing.T) {})\n}\n",
	"skip":     "func TestX(t *testing.T) { t.Skip(\"s\") }\n",
	"example":  "func TestX(t *testing.T) {}\n\nfunc ExampleX() {\n\tprintln(\"a\")\n\t// Output: b\n}\n",
	"exit1":    "func TestMain(m *testing.M) { os.Exit(1) }\n\nfunc TestX(t *testing.T) {}\n",
	"mainfail": "func TestMain(m *testing.M) {\n\tprintln(\"setup\")\n\tif m.Run() == 0 {\n\t\tos.Exit(3)\n\t}\n}\n\nfunc TestX(t *testing.T) {}\n",
	"cleanup":  "func TestX(t *testing.T) {\n\tt.Cleanup(func() { t.Error(\"late\") })\n}\n",
	"fuzz":     "func FuzzX(f *testing.F) {\n\tf.Add(1)\n\tf.Fuzz(func(t *testing.T, n int) { t.Error(\"x\") })\n}\n",
	"nofail":   "func TestX(t *testing.T) { t.Log(\"l\") }\n",
	"parallel": "func TestX(t *testing.T) {\n\tt.Parallel()\n\tt.Error(\"x\")\n}\n",
}

func TestVerboseFailureLinesMatchGoTest(t *testing.T) {
	dir := repo(t)
	files := map[string]string{"ok/ok.go": "package ok\n", "ok/ok_test.go": "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n"}
	for name, body := range verboseFailBodies {
		files[name+"/p.go"] = "package " + name + "\n"
		files[name+"/p_test.go"] = "package " + name + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nvar _ = os.Exit\n\n" + body
	}
	write(t, dir, files)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "verbose failure fixture")
	for name := range verboseFailBodies {
		for _, flags := range [][]string{{"-v"}, {}, {"-json"}, {"-json", "-v"}} {
			for _, patterns := range [][]string{{"./" + name}, {"./ok", "./" + name}} {
				cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1"}, flags, patterns)...)
				cmd.Dir = dir
				want, _ := cmd.Output()
				for pass := range 2 {
					_, got, errOut := run(t, dir, slices.Concat([]string{"-all"}, patterns, []string{"--"}, flags)...)
					if slices.Contains(flags, "-json") {
						if w, g := normalizeJSON(string(want)), normalizeJSON(strings.ReplaceAll(got, "(cached)", "0.001s")); !slices.Equal(w, g) {
							t.Errorf("%v %v pass %d: go test printed\n%s\nvxtest printed\n%s", patterns, flags, pass, strings.Join(w, "\n"), strings.Join(g, "\n"))
						}
						continue
					}
					if w, g := verboseTiming.ReplaceAllString(string(want), "T\n"), verboseTiming.ReplaceAllString(got, "T\n"); w != g {
						t.Errorf("%v %v pass %d: go test printed\n%s\nvxtest printed\n%s\nstderr %q", patterns, flags, pass, w, g, errOut)
					}
				}
			}
		}
	}
}
