package app_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestARunNotesAtLeastTheBytesItLeavesInTheSharedCaches(t *testing.T) {
	env(t)
	goCache, dir := t.TempDir(), t.TempDir()
	t.Setenv("GOCACHE", goCache)
	t.Setenv("VXTEST_PATCH_LINK", "off")
	for _, name := range []string{"VXTEST_BINARY_CACHE", "VXTEST_OBJECT_CACHE", "VXTEST_VET_CACHE"} {
		t.Setenv(name, "")
	}
	shared := filepath.Join(goCache, "vxtest")
	source := func(n int) map[string]string {
		return map[string]string{
			"go.mod":      "module example.com/b\n\ngo 1.22\n",
			"d/d.go":      fmt.Sprintf("package d\n\nfunc V() int { return %d }\n", n),
			"u/u.go":      "package u\n\nimport \"example.com/b/d\"\n\nfunc W() int { return d.V() }\n",
			"u/u_test.go": "package u\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) { t.Log(W()) }\n",
		}
	}
	write(t, dir, source(1))
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	args := []string{"-all", "-build", "scheduled", "-cache", t.TempDir(), "./u"}
	if code, out, errOut := run(t, dir, args...); code != 0 {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	held := func() int64 {
		t.Helper()
		total, seen := int64(0), map[uint64]bool{}
		err := filepath.WalkDir(shared, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Base(p) == ".trimmed" {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if st, ok := info.Sys().(*syscall.Stat_t); ok && !seen[st.Ino] {
				seen[st.Ino] = true
				total += info.Size()
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return total
	}
	for _, name := range []string{"obj", "vet"} {
		if err := os.RemoveAll(filepath.Join(shared, name)); err != nil {
			t.Fatal(err)
		}
	}
	noted := func() int64 {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(shared, "bin", ".trimmed"))
		if err != nil {
			t.Fatal(err)
		}
		total := int64(0)
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
			n, err := strconv.ParseInt(line, 10, 64)
			if err != nil {
				t.Fatalf("record %q: %v", raw, err)
			}
			total += n
		}
		return total
	}
	before, told := held(), noted()
	write(t, dir, source(2))
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("second run: code %d out %q err %q", code, out, errOut)
	}
	if stored, wrote := held()-before, noted()-told; stored < 1<<20 || wrote < stored || wrote > 6*stored {
		t.Fatalf("the run stored %d bytes and noted %d", stored, wrote)
	}
}
