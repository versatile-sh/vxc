package app_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestABinaryIsKeptOnlyAfterItsPackagePassedVet(t *testing.T) {
	const good = "package a\n\nfunc A() string { return \"x\" }\n"
	for _, mode := range []string{"go", "native", "scheduled"} {
		t.Run(mode, func(t *testing.T) {
			dir := coverRepo(t, map[string]string{
				"go.mod":      "module example.com/p\n\ngo 1.22\n",
				"a/a.go":      "package a\n\nimport \"fmt\"\n\nfunc A() string { return fmt.Sprintf(\"%d\", \"x\") }\n",
				"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { A() }\n",
			})
			freshVxtestCaches(t)
			kept := t.TempDir()
			t.Setenv("VXTEST_BINARY_CACHE", kept)
			binaries := func() (n int) {
				err := filepath.WalkDir(kept, func(_ string, d fs.DirEntry, err error) error {
					if err == nil && d.Type().IsRegular() {
						if info, err := d.Info(); err == nil && info.Size() > 1<<20 {
							n++
						}
					}
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
				return n
			}
			args := []string{"-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", t.TempDir(), "./..."}
			for _, round := range []string{"first", "repeated"} {
				if code, out, errOut := run(t, dir, args...); code != 1 || !strings.Contains(out, "FAIL\texample.com/p/a [build failed]") {
					t.Errorf("%s run: exit %d, go test fails on the vet finding\n%s%s", round, code, out, errOut)
				}
				if n := binaries(); n != 0 {
					t.Errorf("%s run: %d binaries kept of a package that vet rejects; a kept binary is never vetted again", round, n)
				}
			}
			write(t, dir, map[string]string{"a/a.go": good})
			if code, out, errOut := run(t, dir, args...); code != 0 {
				t.Errorf("exit %d after the repair\n%s%s", code, out, errOut)
			}
			if binaries() == 0 {
				t.Error("no binary is kept of a package that passes, so the counts above prove nothing")
			}
		})
	}
}
