package build_test

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

var cgoOfStd = []string{"net", "os/user", "plugin", "runtime/cgo"}

var stdCgo = fixture{goVersion: "1.27", files: map[string]string{
	"p/p.go":      "package p\n\nimport (\n\t\"net\"\n\t\"os/user\"\n\t\"plugin\"\n)\n\nfunc P() (string, bool, bool) {\n\t_, missing := plugin.Open(\"nowhere.so\")\n\tu, err := user.Current()\n\treturn net.JoinHostPort(\"::1\", \"80\"), missing != nil, err == nil && u.Uid != \"\"\n}\n",
	"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) {\n\tif host, missing, known := P(); host != \"[::1]:80\" || !missing || !known {\n\t\tt.Fatal(host, missing, known)\n\t}\n}\n",
}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}

func needOwnCgo(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("go compiles the cgo packages here")
	}
	withCgo(t)
	t.Setenv("GOCACHE", t.TempDir())
}

func cgoBinary(t *testing.T, dir, objects string, in build.Instrument) []byte {
	t.Helper()
	bin, err := scheduledBuild(t, stdCgo, dir, build.NewObjects(objects, time.Now), in)
	if err != nil {
		t.Fatal(err)
	}
	if code, out := runBinary(t, bin, filepath.Join(dir, "p")); code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	raw, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestOurCgoArchivesOfTheStandardLibraryEqualTheOnesOfGo(t *testing.T) {
	needOwnCgo(t)
	dir, objects := setup(t, stdCgo), t.TempDir()
	log := loggedGo(t)
	cgoBinary(t, dir, objects, build.Instrument{KeepDebug: true, Vet: &build.Vet{Dir: t.TempDir()}})
	if got := log(); strings.Contains(got, "-export") {
		t.Fatalf("go was asked to compile:\n%s", got)
	}
	ours := map[string]bool{}
	if err := filepath.WalkDir(objects, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".a" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err == nil {
			ours[string(members(t, raw))] = true
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, pkg := range cgoOfStd {
		if !ours[string(goArchive(t, dir, pkg))] {
			t.Errorf("none of our %d archives holds what go's archive of %s holds", len(ours), pkg)
		}
	}
}

func TestTheBinaryIsTheSameWhoeverCompilesTheCgoPackagesOfTheStandardLibrary(t *testing.T) {
	needOwnCgo(t)
	dir, objects := setup(t, stdCgo), t.TempDir()
	ours := cgoBinary(t, dir, objects, build.Instrument{})
	log := loggedGo(t)
	if again := cgoBinary(t, dir, objects, build.Instrument{}); !bytes.Equal(again, ours) {
		t.Error("the archives that were remembered link another binary")
	}
	if got := log(); strings.Contains(got, "-export") {
		t.Errorf("the second build asked go for archives:\n%s", got)
	}
	compile := exec.CommandContext(t.Context(), "go", append([]string{"build"}, cgoOfStd...)...)
	compile.Dir = dir
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	log()
	if theirs := cgoBinary(t, dir, t.TempDir(), build.Instrument{}); !bytes.Equal(theirs, ours) {
		t.Errorf("the archives of go link another binary (%d and %d bytes)", len(theirs), len(ours))
	}
	if got := log(); !strings.Contains(got, "-export") {
		t.Errorf("the archives of go were not asked for:\n%s", got)
	}
}

func TestGoCompilesTheCgoPackagesThatWeCannot(t *testing.T) {
	needOwnCgo(t)
	cc, err := exec.CommandContext(t.Context(), "go", "env", "CC").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir, objects, script := setup(t, stdCgo), t.TempDir(), filepath.Join(t.TempDir(), "cc")
	body := "#!/bin/sh\ncase \"$PWD $*\" in *'" + objects + "'*) echo 'refused' >&2; exit 1 ;; esac\nexec " + strings.TrimSpace(string(cc)) + " \"$@\"\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", script)
	log := loggedGo(t)
	cgoBinary(t, dir, objects, build.Instrument{Vet: &build.Vet{Dir: t.TempDir()}})
	if got := log(); !strings.Contains(got, "-export") {
		t.Errorf("the C compiler refused us and go was not asked:\n%s", got)
	}
	cgoBinary(t, dir, objects, build.Instrument{})
	if got := log(); strings.Contains(got, "-export") {
		t.Errorf("the archives of go were not remembered:\n%s", got)
	}
}

func TestFlagsOutsideOurListLeaveTheCgoPackagesToGo(t *testing.T) {
	needOwnCgo(t)
	t.Setenv("CGO_CFLAGS", "-O1 -fno-inline")
	dir := setup(t, stdCgo)
	log := loggedGo(t)
	cgoBinary(t, dir, t.TempDir(), build.Instrument{})
	if got := log(); !strings.Contains(got, "-export") {
		t.Errorf("we compiled with flags we do not know:\n%s", got)
	}
}

func TestGoCompilesTheCgoPackagesWhereATestMayStartIt(t *testing.T) {
	for name, tc := range map[string]struct {
		test string
		byGo bool
	}{
		"no go command": {"import \"testing\"\n\nfunc TestP(t *testing.T) {\n\tP()\n}\n", false},
		"go by a name":  {"import (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n\ttool := \"go\"\n\tif err := exec.Command(tool, \"version\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n", true},
		"another tool":  {"import (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n\tif err := exec.Command(\"true\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n", false},
		"go/importer":   {"import (\n\t\"go/importer\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n\timporter.Default()\n}\n", true},
	} {
		t.Run(name, func(t *testing.T) {
			needOwnCgo(t)
			f := stdCgo
			f.files = map[string]string{"p/p.go": stdCgo.files["p/p.go"], "p/p_test.go": "package p\n\n" + tc.test}
			dir := setup(t, f)
			log := loggedGo(t)
			bin, err := scheduledBuild(t, f, dir, build.NewObjects(t.TempDir(), time.Now), build.Instrument{})
			if err != nil {
				t.Fatal(err)
			}
			if code, out := runBinary(t, bin, filepath.Join(dir, "p")); code != 0 {
				t.Fatalf("exit %d\n%s", code, out)
			}
			if got := log(); strings.Contains(got, "-export") != tc.byGo {
				t.Errorf("go compiled the closure: %v, want %v\n%s", !tc.byGo, tc.byGo, got)
			}
		})
	}
}
