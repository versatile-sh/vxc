package app_test

import (
	"debug/elf"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func keptBinary(t *testing.T) string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(os.Getenv("VXTEST_BINARY_CACHE"), "*", strings.Repeat("?", 64)))
	if err != nil || len(found) != 1 {
		t.Fatalf("kept binaries %q, %v", found, err)
	}
	return found[0]
}

func rewrite(t *testing.T, bin string, change func([]byte) []byte) {
	t.Helper()
	b, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin+".new", change(b), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(bin+".new", bin); err != nil {
		t.Fatal(err)
	}
}

func TestADamagedKeptBinaryIsLinkedAgain(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("ELF")
	}
	damages := map[string]func(t *testing.T, bin string){
		"cut in half": func(t *testing.T, bin string) {
			t.Helper()
			rewrite(t, bin, func(b []byte) []byte { return b[:len(b)/2] })
		},
		"empty": func(t *testing.T, bin string) {
			t.Helper()
			rewrite(t, bin, func([]byte) []byte { return nil })
		},
		"zeros in its code": func(t *testing.T, bin string) {
			t.Helper()
			e, err := elf.Open(bin)
			if err != nil {
				t.Fatal(err)
			}
			text := e.Section(".text")
			e.Close()
			rewrite(t, bin, func(b []byte) []byte {
				clear(b[text.Offset : text.Offset+text.Size])
				return b
			})
		},
	}
	for name, damage := range damages {
		t.Run(name, func(t *testing.T) {
			dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": "package a\n\n" + passing})
			if code, out, errOut := run(t, dir, "-all", "-build", "go"); code != 0 {
				t.Fatalf("code %d\n%s%s", code, out, errOut)
			}
			damage(t, keptBinary(t))
			for _, args := range []string{"TestA", "TestA$"} {
				if code, out, errOut := run(t, dir, "-all", "-build", "go", "./...", "--", "-run", args); code != 0 {
					t.Errorf("code %d with a damaged kept binary, want it linked again\n%s%s", code, out, errOut)
				}
			}
		})
	}
}

func TestACrashOfASoundKeptBinaryStaysAFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signals")
	}
	const crash = "package a\n\nimport (\n\t\"os\"\n\t\"syscall\"\n\t\"testing\"\n)\n\nfunc TestCrash(t *testing.T) {\n\tif _, err := os.Stat(\"crash\"); err == nil {\n\t\tif err := os.Remove(\"crash\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tif err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tselect {}\n\t}\n}\n"
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": crash})
	if code, out, errOut := run(t, dir, "-all", "-build", "go"); code != 0 {
		t.Fatalf("code %d\n%s%s", code, out, errOut)
	}
	write(t, dir, map[string]string{"crash": ""})
	if code, out, errOut := run(t, dir, "-all", "-build", "go"); code == 0 || strings.Contains(errOut, "damaged") {
		t.Errorf("code %d: a crash of the test itself must not be run again\n%s%s", code, out, errOut)
	}
}
