package app

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestOnlyTheScratchOfADeadRunIsSwept(t *testing.T) {
	if dir := os.Getenv("VXTEST_SCRATCH_OWNER"); dir != "" {
		own, _, err := binaries(dir).scratch(environment{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stdout.WriteString(own + "\n"); err != nil {
			t.Fatal(err)
		}
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		t.Fatal("the owner must be killed")
	}
	b := binaries(t.TempDir())
	living, drop, err := b.scratch(environment{})
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(string(b), scratchPrefix+"old")
	if err := os.Mkdir(old, 0o750); err != nil {
		t.Fatal(err)
	}
	owner := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestOnlyTheScratchOfADeadRunIsSwept$")
	owner.Env = append(os.Environ(), "VXTEST_SCRATCH_OWNER="+string(b))
	if _, err := owner.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := owner.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(out)
	lines.Scan()
	other := lines.Text()
	later := time.Now().Add(time.Hour)
	if b.sweep(later); !fileExists(living) || !fileExists(other) || !fileExists(old) {
		t.Errorf("while both runs live: own %t, of another process %t, without a lock %t", fileExists(living), fileExists(other), fileExists(old))
	}
	_ = owner.Process.Kill()
	_ = owner.Wait()
	if b.sweep(time.Now()); !fileExists(other) {
		t.Error("a directory a moment old is gone")
	}
	if b.sweep(later); !fileExists(living) || fileExists(other) || !fileExists(old) {
		t.Errorf("after the other run was killed: own %t, its %t, without a lock %t", fileExists(living), fileExists(other), fileExists(old))
	}
	if drop(); fileExists(living) {
		t.Error("a run that ends leaves its directory")
	}
}

func TestAScratchWithoutALockGoesAfterAWeekWithoutAChange(t *testing.T) {
	b := binaries(t.TempDir())
	week := time.Now().Add(-scratchOld - time.Hour)
	scratch := func(name string, file time.Time) string {
		t.Helper()
		dir := filepath.Join(string(b), scratchPrefix+name)
		if err := os.MkdirAll(filepath.Join(dir, "0"), 0o750); err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(dir, "0", "p.test")
		if err := os.WriteFile(bin, []byte("binary"), 0o600); err != nil {
			t.Fatal(err)
		}
		for path, at := range map[string]time.Time{bin: file, filepath.Join(dir, "0"): week, dir: week} {
			if err := os.Chtimes(path, at, at); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	idle, used := scratch("idle", week), scratch("used", time.Now().Add(-time.Hour))
	if b.sweep(time.Now()); fileExists(idle) || !fileExists(used) {
		t.Fatalf("unchanged for a week: there %t; a file in it an hour old: there %t", fileExists(idle), fileExists(used))
	}
}
