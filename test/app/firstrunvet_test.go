package app_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var wrappersInAModule = map[string]string{
	"go.mod":         "module example.com/p\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
	"dep/go.mod":     "module example.com/dep\n\ngo 1.22\n",
	"dep/w/w.go":     "package w\n\nimport \"fmt\"\n\nfunc Logf(format string, args ...any) string { return fmt.Sprintf(format, args...) }\n",
	"dep/dep.go":     "package dep\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/dep/w\"\n)\n\nvar Status = http.StatusOK\n\nfunc Infof(format string, args ...any) string { return w.Logf(format, args...) }\n",
	"a/a.go":         "package a\n\nimport \"example.com/dep\"\n\nfunc A() string { return dep.Infof(\"%s\", \"fine\") }\n",
	"a/a_test.go":    "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { t.Log(A()) }\n",
	"bad/b.go":       "package bad\n\nimport \"example.com/dep\"\n\nfunc B() string { return dep.Infof(\"%d\", \"no number\") }\n",
	"bad/b_test.go":  "package bad\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { t.Log(B()) }\n",
	"ext/e_test.go":  "package ext_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/dep\"\n)\n\nfunc TestE(t *testing.T) { t.Log(dep.Infof(\"%d %d\", 1)) }\n",
	"std/s_test.go":  "package std\n\nimport (\n\t\"log\"\n\t\"testing\"\n)\n\nfunc TestS(t *testing.T) { log.Printf(\"%d\", \"x\") }\n",
	"fail/f_test.go": "package fail\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(\"fails\") }\n",
}

func TestAFirstRunOverTheCacheOfGoFindsWhatTheVetOfGoTestFinds(t *testing.T) {
	for _, flags := range [][]string{nil, {"-vet=printf"}, {"-vet=off"}, {"-tags=x"}, {"-race"}} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			dir, cache := coverRepo(t, wrappersInAModule), t.TempDir()
			t.Setenv("GOCACHE", t.TempDir())
			freshVxtestCaches(t)
			for _, step := range []struct{ name, file, content string }{
				{"first run", "", ""},
				{"edit of a clean package", "a/a.go", "package a\n\nimport \"example.com/dep\"\n\nfunc A() string { return dep.Infof(\"%d\", \"now wrong\") }\n"},
				{"new import", "std/s.go", "package std\n\nimport \"net/http/httptest\"\n\nvar R = httptest.NewRecorder\n"},
			} {
				if step.file != "" {
					if err := os.WriteFile(filepath.Join(dir, step.file), []byte(step.content), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				wantCode, out := goTest(t, dir, append(slices.Clone(flags), "./...")...)
				want := verdictLines(t, out, false)
				if wantCode != 1 || strings.Contains(out, "dep.Infof format") == slices.Contains(flags, "-vet=off") {
					t.Fatalf("%s: go test exits %d, so the case proves nothing:\n%s", step.name, wantCode, out)
				}
				code, stdout, stderr := run(t, dir, append([]string{"-all", "-no-tui", "-build", "scheduled", "-cache", cache, "./...", "--", "-count=1"}, flags...)...)
				if got := verdictLines(t, stdout+stderr, false); code != wantCode || !slices.Equal(got, want) {
					t.Errorf("%s: exit %d, go test exits %d\nvxtest:\n%s\ngo test:\n%s", step.name, code, wantCode, strings.Join(got, "\n"), strings.Join(want, "\n"))
				}
			}
		})
	}
}
