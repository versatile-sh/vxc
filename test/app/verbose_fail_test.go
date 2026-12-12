package app_test

import (
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var verboseTiming = regexp.MustCompile(`\(\d+\.\d+s\)|\t\d+\.\d+s\n|\t\(cached\)\n`)

var traceNoise = regexp.MustCompile(`0x[0-9a-f]+\??|goroutine \d+|\d+ minutes|\[\d+ (seconds|minutes)\]|\(\d+(\.\d+)?s\)`)

func normalizeTrace(s string) string {
	return traceNoise.ReplaceAllString(verboseTiming.ReplaceAllString(s, "T\n"), "N")
}

var verboseFailBodies = map[string]string{
	"fatal":    "func TestX(t *testing.T) {\n\tt.Log(\"hi\")\n\tt.Fatal(\"boom\")\n}\n",
	"sub":      "func TestX(t *testing.T) {\n\tt.Run(\"a\", func(t *testing.T) { t.Error(\"x\") })\n\tt.Run(\"b\", func(t *testing.T) {})\n}\n",
	"panic":    "func TestX(t *testing.T) { panic(\"boom\") }\n",
	"timeout":  "func TestX(t *testing.T) { time.Sleep(5 * time.Second) }\n",
	"banner":   "func TestMain(m *testing.M) {\n\tos.Stdout.WriteString(\"=== banner\\n\")\n\tos.Exit(m.Run())\n}\n\nfunc TestX(t *testing.T) { t.Error(\"x\") }\n",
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
		files[name+"/p_test.go"] = "package " + name + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nvar _, _ = os.Exit, time.Second\n\n" + body
	}
	write(t, dir, files)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "verbose failure fixture")
	for name := range verboseFailBodies {
		traceShape := name == "panic" || name == "timeout"
		limit := []string{}
		if name == "timeout" {
			limit = []string{"-timeout=1s"}
		}
		for _, flags := range [][]string{append([]string{"-v"}, limit...), limit, {"-json"}, {"-json", "-v"}} {
			if traceShape && slices.Contains(flags, "-json") {
				continue
			}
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
					if w, g := normalizeTrace(string(want)), normalizeTrace(got); w != g {
						t.Errorf("%v %v pass %d: go test printed\n%s\nvxtest printed\n%s\nstderr %q", patterns, flags, pass, w, g, errOut)
					}
				}
			}
		}
	}
}
