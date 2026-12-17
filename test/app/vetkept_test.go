package app_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pkgSlot(pkg string) string {
	h := sha256.Sum256([]byte(pkg))
	return hex.EncodeToString(h[:8])
}

func TestABinaryIsKeptOnlyAfterItsPackagePassedVet(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	goCache := strings.TrimSpace(string(out))
	const good = "package a\n\nfunc A() string { return \"x\" }\n"
	for _, mode := range []string{"go", "native", "scheduled"} {
		t.Run(mode, func(t *testing.T) {
			module := fmt.Sprintf("example.com/p%d", time.Now().UnixNano())
			dir := coverRepo(t, map[string]string{
				"go.mod":      "module " + module + "\n\ngo 1.22\n",
				"a/a.go":      "package a\n\nimport \"fmt\"\n\nfunc A() string { return fmt.Sprintf(\"%d\", \"x\") }\n",
				"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { A() }\n",
			})
			freshVxtestCaches(t)
			kept := t.TempDir()
			t.Setenv("VXTEST_BINARY_CACHE", kept)
			unprovedSlots := filepath.Join(goCache, "vxtest", "links", "unproved", "*", "bin", pkgSlot(module+"/a"))
			t.Cleanup(func() {
				slots, _ := filepath.Glob(unprovedSlots)
				for _, slot := range slots {
					_ = os.RemoveAll(slot)
				}
			})
			binaries := func() (n int) {
				unproved, err := filepath.Glob(unprovedSlots)
				if err != nil {
					t.Fatal(err)
				}
				for _, root := range append(unproved, kept) {
					err := filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
						if errors.Is(err, fs.ErrNotExist) {
							return nil
						}
						if err != nil || !d.Type().IsRegular() {
							return err
						}
						info, err := d.Info()
						if errors.Is(err, fs.ErrNotExist) {
							return nil
						}
						if err == nil && info.Size() > 1<<20 {
							n++
						}
						return err
					})
					if err != nil {
						t.Fatal(err)
					}
				}
				return n
			}
			args := []string{"-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", t.TempDir(), "./..."}
			for _, round := range []string{"first", "repeated"} {
				if code, out, errOut := run(t, dir, args...); code != 1 || !strings.Contains(out, "FAIL\t"+module+"/a [build failed]") {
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
