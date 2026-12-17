package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func coverFixture(t *testing.T) (*coverRun, string) {
	t.Helper()
	work := t.TempDir()
	f, err := os.Create(filepath.Join(work, "out.prof"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("mode: set\n"); err != nil {
		t.Fatal(err)
	}
	return &coverRun{mode: "set", work: t.TempDir(), profile: f, place: map[string]int{"m/a": 0, "m/b": 1}, parts: make([]string, 2)}, work
}

func fragment(t *testing.T, work, body string) coverSession {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "gocoverdir"), 0o750); err != nil {
		t.Fatal(err)
	}
	prof := filepath.Join(dir, "coverprofile")
	if body != "" {
		if err := os.WriteFile(prof, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return coverSession{dir: filepath.Join(dir, "gocoverdir"), profile: prof}
}

func TestMergeOfAMalformedFragmentFailsTheRunAndKeepsTheProfileWhole(t *testing.T) {
	c, work := coverFixture(t)
	if _, err := c.merge(&load.Package{ImportPath: "m/a"}, fragment(t, work, "mode: count\nm/a.go:1.1,2.2 1 1\n")); err == nil || !strings.Contains(err.Error(), "malformed coverage profile") {
		t.Fatalf("a fragment of another mode: %v", err)
	}
	if !c.failed.Load() {
		t.Fatal("the run was not marked failed")
	}
	if _, err := c.merge(&load.Package{ImportPath: "m/a"}, fragment(t, work, "m/a.go:1.1,2.2 1 1\n")); err == nil {
		t.Fatal("a fragment without a header was accepted")
	}
	_ = c.close()
	data, err := os.ReadFile(filepath.Join(work, "out.prof"))
	if err == nil && string(data) != "mode: set\n" {
		t.Fatalf("a malformed fragment reached the profile: %q", data)
	}
}

func TestMergeAppendsAGoodFragmentAndIgnoresAMissingOne(t *testing.T) {
	c, work := coverFixture(t)
	if _, err := c.merge(&load.Package{ImportPath: "m/a"}, fragment(t, work, "mode: set\nm/a.go:1.1,2.2 1 1\n")); err != nil {
		t.Fatal(err)
	}
	if stored, err := c.merge(&load.Package{ImportPath: "m/b"}, fragment(t, work, "")); err != nil || stored != nil || c.failed.Load() {
		t.Fatalf("a package that wrote no profile: %v failed %v stored %d bytes", err, c.failed.Load(), len(stored))
	}
	if err := c.close(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(work, "out.prof"))
	if string(data) != "mode: set\nm/a.go:1.1,2.2 1 1\n" {
		t.Fatalf("profile %q", data)
	}
}

func TestCloseAndSessionRemoveTakeTheirDirectoriesWithThem(t *testing.T) {
	c, work := coverFixture(t)
	s := fragment(t, work, "mode: set\n")
	s.remove()
	if _, err := os.Stat(filepath.Dir(s.dir)); !os.IsNotExist(err) {
		t.Fatalf("the session directory is still there: %v", err)
	}
	if err := c.close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(c.work); !os.IsNotExist(err) {
		t.Fatalf("the work directory is still there: %v", err)
	}
}
