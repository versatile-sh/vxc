package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
)

func TestTheNativeBuildRunsNoMoreCompilesAtOnceThanItsGate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake toolchain is a set of shell scripts")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip(err)
	}
	tools, active, peak := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "peak")
	fakeGo := "#!/bin/sh\nif [ \"$1\" = env ] && [ \"$2\" = GOTOOLDIR ]; then " + goBin + " \"$@\" | sed '1s|.*|" + tools + "|'; exit 0; fi\nexec " + goBin + " \"$@\"\n"
	compile := "#!/bin/sh\ntouch " + active + "/$$\necho $(ls " + active + " | wc -l) >> " + peak + "\nsleep 0.2\nrm " + active + "/$$\nexit 1\n"
	bin := t.TempDir()
	for name, body := range map[string]string{filepath.Join(bin, "go"): fakeGo, filepath.Join(tools, "compile"): compile} {
		if err := os.WriteFile(name, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	mod := t.TempDir()
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.27\n"}
	var pkgs []*load.Package
	for _, n := range []string{"a", "b", "c", "d"} {
		files[n+"/"+n+".go"] = "package " + n + "\n"
		files[n+"/"+n+"_test.go"] = "package " + n + "\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {}\n"
		pkgs = append(pkgs, &load.Package{ImportPath: "example.com/m/" + n, Dir: filepath.Join(mod, n), GoFiles: []string{n + ".go"}, TestGoFiles: []string{n + "_test.go"},
			Module: &load.Module{Path: "example.com/m", Dir: mod, GoVersion: "1.27", Main: true}})
	}
	for name, body := range files {
		p := filepath.Join(mod, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	left, why, _ := nativeBuild(t.Context(), t.TempDir(), pkgs, build.Instrument{Fuzz: true}, false, nativeRun{gate: make(chan struct{}, 1)})
	if len(left) != len(pkgs) || len(why) != len(pkgs) {
		t.Fatalf("%d packages left to go test -c with %d reasons, want all %d (the fake compile fails)", len(left), len(why), len(pkgs))
	}
	for i, w := range why {
		if !strings.HasPrefix(w, left[i].ImportPath+": ") {
			t.Fatalf("reason %q does not name %s", w, left[i].ImportPath)
		}
	}
	data, err := os.ReadFile(peak)
	if err != nil {
		t.Fatal(err)
	}
	counts := strings.Fields(string(data))
	if len(counts) != len(pkgs) {
		t.Fatalf("%d compiles ran, want %d", len(counts), len(pkgs))
	}
	for _, c := range counts {
		if n, _ := strconv.Atoi(c); n != 1 {
			t.Fatalf("compiles at once: %v, want 1 under a gate of 1", counts)
		}
	}
}
