package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func settings(t *testing.T) (set func(lines ...string)) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "env")
	t.Setenv("GOENV", file)
	return func(lines ...string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func settingsRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	files["go.mod"] = "module example.com/m\n\ngo 1.22\n"
	dir := coverRepo(t, files)
	for _, name := range []string{"GOAMD64", "GOARCH", "GOEXPERIMENT", "GOFLAGS", "CGO_CFLAGS", "CGO_CFLAGS_DISALLOW", "CC"} {
		if v, ok := os.LookupEnv(name); ok {
			t.Setenv(name, v)
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

func TestToolsGetWhatGoEnvWHasSetAndTestsDoNot(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("runs tests for GOARCH=386 and GOAMD64=v2")
	}
	for _, c := range []struct{ setting, arch string }{{"GOAMD64=v2", "amd64"}, {"GOARCH=386", "386"}, {"GOEXPERIMENT=fieldtrack", "amd64"}} {
		t.Run(c.setting, func(t *testing.T) {
			name, _, _ := strings.Cut(c.setting, "=")
			dir := settingsRepo(t, map[string]string{
				"a/a.go": "package a\n\nimport \"runtime\"\n\nconst Arch = runtime.GOARCH\n",
				"a/a_test.go": fmt.Sprintf("package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) {\n\tif v, set := os.LookupEnv(%q); Arch != %q || set {\n\t\tt.Fatal(Arch, v, set)\n\t}\n}\n",
					name, c.arch),
			})
			t.Setenv("GOCACHE", t.TempDir())
			settings(t)(c.setting)
			for _, step := range []struct{ build, cache string }{{"scheduled", "empty"}, {"go test", ""}, {"scheduled", "filled"}, {"native", "filled"}, {"go", "filled"}} {
				if step.build == "go test" {
					if code, out := goTest(t, dir, "./..."); code != 0 {
						t.Fatalf("go test: %s", out)
					}
					continue
				}
				freshVxtestCaches(t)
				if code, out, errOut := run(t, dir, "-all", "-build", step.build, "-vet-engine", "go", "-cache", t.TempDir(), "./..."); code != 0 || !strings.Contains(out, "ok  \texample.com/m/a\t") {
					t.Errorf("-build %s over the %s cache of go: code %d out %q err %q", step.build, step.cache, code, out, errOut)
				}
			}
		})
	}
}

func TestAStoredResultEndsWithTheSettingItWasMadeWith(t *testing.T) {
	const cgo = "package c\n\n// #cgo CFLAGS: -DM=1\n// #ifndef N\n// #define N 1\n// #endif\n// static int n(void) { return N * M; }\nimport \"C\"\n\nfunc N() int { return int(C.n()) }\n"
	const wantOne = "package c\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {\n\tif n := N(); n != 1 {\n\t\tt.Fatal(n)\n\t}\n}\n"
	tagged := func(n int) string {
		return fmt.Sprintf("//go:build goexperiment.fieldtrack\n\npackage c\n\nfunc init() { v = %d }\n", n)
	}
	plain := map[string]string{"c/c.go": "package c\n\nvar v = 1\n\nfunc N() int { return v }\n", "c/c_test.go": wantOne, "c/x.go": tagged(1), "c/z.go": "//go:build goexperiment.fieldtrack\n\npackage c\n\nimport \"example.com/m/d\"\n\nfunc init() { v *= d.D }\n", "d/d.go": "package d\n\nconst D = 1\n", "c/y.go": "//go:build feat\n\npackage c\n\nfunc init() { v = 3 }\n"}
	for name, c := range map[string]struct {
		cgo           bool
		before, after []string
		edit          map[string]string
	}{
		"flags for C":                               {cgo: true, after: []string{"CGO_CFLAGS=-DN=2"}},
		"a flag of C that is refused":               {cgo: true, after: []string{"CGO_CFLAGS_DISALLOW=-DM.*"}},
		"a C compiler that fails":                   {cgo: true, after: []string{"CC=false"}},
		"tags in GOFLAGS":                           {after: []string{"GOFLAGS=-tags=feat"}},
		"a package that only an experiment imports": {before: []string{"GOEXPERIMENT=fieldtrack"}, after: []string{"GOEXPERIMENT=fieldtrack"}, edit: map[string]string{"d/d.go": "package d\n\nconst D = 2\n"}},
		"a file that only an experiment uses":       {before: []string{"GOEXPERIMENT=fieldtrack"}, after: []string{"GOEXPERIMENT=fieldtrack"}, edit: map[string]string{"c/x.go": tagged(2)}},
	} {
		for _, build := range []string{"go", "scheduled"} {
			t.Run(name+"/"+build, func(t *testing.T) {
				files := cloneFiles(plain)
				if c.cgo {
					needCC(t)
					files = map[string]string{"c/c.go": cgo, "c/c_test.go": wantOne}
				}
				dir := settingsRepo(t, files)
				args := []string{"-all", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./..."}
				set := settings(t)
				set(c.before...)
				for i := range 2 {
					if code, out, errOut := run(t, dir, args...); code != 0 || i > 0 && !strings.Contains(out, "(cached)") {
						t.Fatalf("run %d: code %d out %q err %q", i, code, out, errOut)
					}
				}
				set(c.after...)
				write(t, dir, c.edit)
				if code, out := goTest(t, dir, "./..."); code == 0 {
					t.Fatalf("go test passes: %s", out)
				}
				if code, out, errOut := run(t, dir, args...); code == 0 {
					t.Errorf("passes where go test fails: out %q err %q", out, errOut)
				}
			})
		}
	}
}

func TestAStoredResultTellsAVariableFromASettingOfTheSameValue(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("needs GOAMD64")
	}
	dir := settingsRepo(t, map[string]string{
		"a/a.go":      "package a\n\nvar level = 1\n",
		"a/v2.go":     "//go:build amd64.v2\n\npackage a\n\nfunc init() { level = 2 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif level != 1 {\n\t\tt.Fatal(level)\n\t}\n}\n",
	})
	for _, build := range []string{"go", "scheduled"} {
		t.Run(build, func(t *testing.T) {
			args := []string{"-all", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./..."}
			set := settings(t)
			for _, as := range []string{"setting", "variable"} {
				if as == "setting" {
					set("GOAMD64=v2")
				} else {
					set()
					t.Setenv("GOAMD64", "v2")
				}
				want, goOut := goTest(t, dir, "./...")
				if code, out, errOut := run(t, dir, args...); code != want || (want != 0) != (as == "variable") {
					t.Errorf("as a %s: code %d out %q err %q, go test %d %s", as, code, out, errOut, want, goOut)
				}
			}
		})
	}
}

func TestCodeIsCompiledForTheProcessorThatGoEnvWHasSet(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("reads the machine code of amd64")
	}
	dir := settingsRepo(t, map[string]string{
		"a/a.go": "package a\n\nimport \"math/bits\"\n\n//go:noinline\nfunc Count(n uint64) int { return bits.OnesCount64(n) }\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"bytes\"\n\t\"reflect\"\n\t\"testing\"\n\t\"unsafe\"\n)\n\nfunc TestA(t *testing.T) {\n" +
			"\tcode := unsafe.Slice((*byte)(unsafe.Pointer(reflect.ValueOf(Count).Pointer())), 4)\n\tt.Log(\"counts at once:\", bytes.Equal(code, []byte{0xf3, 0x48, 0x0f, 0xb8}))\n}\n",
	})
	t.Setenv("GOCACHE", t.TempDir())
	freshVxtestCaches(t)
	atOnce := func(out string) string {
		_, answer, _ := strings.Cut(out, "counts at once: ")
		answer, _, _ = strings.Cut(answer, "\n")
		return answer
	}
	set, cache := settings(t), t.TempDir()
	for _, c := range []struct{ setting, want string }{{"", "false"}, {"GOAMD64=v2", "true"}, {"", "false"}} {
		set(c.setting)
		for _, build := range []string{"scheduled", "native", "go"} {
			if code, out, errOut := run(t, dir, "-all", "-build", build, "-vet-engine", "go", "-cache", cache, "./...", "--", "-v"); code != 0 || atOnce(out) != c.want {
				t.Errorf("%q, -build %s: code %d out %q err %q, want %s", c.setting, build, code, out, errOut, c.want)
			}
		}
		if code, out := goTest(t, dir, "-v", "./..."); code != 0 || atOnce(out) != c.want {
			t.Fatalf("%q, go test: %d %s, want %s", c.setting, code, out, c.want)
		}
	}
}
