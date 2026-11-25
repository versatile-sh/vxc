package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/app"
)

func TestListWriteAndDiffCombine(t *testing.T) {
	tr := newTree(t, map[string]string{"a.go": messy, "b.go": messy})
	out, _, err := tr.run("", "-l", "-d", "a.go")
	if !errors.Is(err, app.ErrChanged) || !strings.HasPrefix(out, "a.go\ndiff a.go.orig a.go\n") {
		t.Fatalf("-l -d: %q %v", out, err)
	}
	out, _, err = tr.run("", "-w", "-d", "b.go")
	if !errors.Is(err, app.ErrChanged) || !strings.HasPrefix(out, "diff b.go.orig b.go\n") || tr.read("b.go") != clean {
		t.Fatalf("-w -d: %q %v", out, err)
	}
	if tr.read("a.go") != messy {
		t.Fatal("-l -d wrote the file")
	}
}

func TestEnableAbsentOrEmptyRunsGofmtWithoutSimplify(t *testing.T) {
	for _, cfg := range []string{"enable: []\n", "exclusions:\n  generated: lax\n"} {
		tr := newTree(t, map[string]string{"a.go": unsimplified + "\nfunc G() {\nx :=1\n_ = x\n}\n", ".vxfmt.yml": cfg})
		out, _, err := tr.run("", "a.go")
		if err != nil || !strings.Contains(out, "for i, _ := range s") || !strings.Contains(out, "x := 1") {
			t.Fatalf("%q: %q %v", cfg, out, err)
		}
	}
}

func TestExclusionPathsAreRelativeToTheConfigDirectory(t *testing.T) {
	tr := newTree(t, map[string]string{"main.go": messy, "sub/s.go": messy, "third_party/x.go": messy, ".vxfmt.yml": "enable: [gofmt]\nexclusions:\n  paths: ['^third_party/']\n"})
	abs := filepath.Join(tr.dir, "third_party")
	out, _, err := tr.run("", "-l", abs, filepath.Join(tr.dir, "main.go"))
	if err != nil || out != filepath.Join(tr.dir, "main.go")+"\n" {
		t.Fatalf("absolute: %q %v", out, err)
	}
	t.Chdir("sub")
	out, _, err = tr.run("", "-l", "..")
	if err != nil || out != "../main.go\n../sub/s.go\n" {
		t.Fatalf("parent: %q %v", out, err)
	}
}

func TestWarnUnusedNamesThePatternsThatMatchedNothing(t *testing.T) {
	tr := newTree(t, map[string]string{"a.go": messy, "gen/g.go": messy, ".vxfmt.yml": "enable: [gofmt]\nexclusions:\n  warn-unused: true\n  paths: ['^gen/', 'nomatch']\n"})
	out, errOut, err := tr.run("", "-l", ".")
	if err != nil || out != "a.go\n" || errOut != "vxfmt: warning: exclusions.paths: the pattern \"nomatch\" matches no file\n" {
		t.Fatalf("%q %q %v", out, errOut, err)
	}
	put(t, ".vxfmt.yml", "enable: [gofmt]\nexclusions:\n  paths: ['nomatch']\n")
	if _, errOut, _ = tr.run("", "-l", "."); errOut != "" {
		t.Fatalf("warned without warn-unused: %q", errOut)
	}
}

func TestWriteThroughANamedSymlinkKeepsTheLink(t *testing.T) {
	tr := newTree(t, map[string]string{"real/c.go": messy})
	if err := os.Symlink(filepath.Join("real", "c.go"), "b.go"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tr.run("", "-w", "b.go"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat("b.go"); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v %v", info, err)
	}
	if got := tr.read("real/c.go"); got != clean {
		t.Fatalf("target not formatted: %q", got)
	}
}

func TestSAndLocalSpellTheConfigKeys(t *testing.T) {
	tr := newTree(t, map[string]string{"s.go": unsimplified, "i.go": "package p\n\nimport (\n\t\"example.com/m/x\"\n\t\"fmt\"\n\t\"github.com/a/b\"\n)\n\nvar _ = fmt.Sprint\nvar _ = x.X\nvar _ = b.B\n", ".vxfmt.yml": "enable: [gofmt]\nsettings:\n  gofmt:\n    simplify: false\n"})
	if out, _, err := tr.run("", "s.go"); err != nil || out != unsimplified {
		t.Fatalf("config: %q %v", out, err)
	}
	if out, _, err := tr.run("", "-s", "s.go"); err != nil || out != simplified {
		t.Fatalf("-s: %q %v", out, err)
	}
	out, _, err := tr.run("", "-enable", "goimports", "-local", "example.com/m", "i.go")
	if err != nil || !strings.Contains(out, "\t\"github.com/a/b\"\n\n\t\"example.com/m/x\"\n") {
		t.Fatalf("-local: %q %v", out, err)
	}
}

func TestLinesKeepsOneOfAdjacentChangesAndRefusesADirectory(t *testing.T) {
	tr := newTree(t, map[string]string{"a.go": "package p\n\nfunc  A() {}\nfunc  B() {}\nfunc  C() {}\n"})
	out, _, err := tr.run("", "-no-config", "-lines", "4:4", "a.go")
	if err != nil || out != "package p\n\nfunc  A() {}\nfunc B() {}\nfunc  C() {}\n" {
		t.Fatalf("got %q %v", out, err)
	}
	if _, _, err := tr.run("", "-no-config", "-lines", "1:2", "."); err == nil {
		t.Fatal("-lines on a directory accepted")
	}
}

func TestWriteKeepsTheInodeAndEveryHardLink(t *testing.T) {
	tr := newTree(t, map[string]string{"a.go": messy})
	if err := os.Link("a.go", "b.go"); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat("a.go")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := tr.run("", "-w", "a.go"); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat("a.go")
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("the inode changed: %v", err)
	}
	if got := tr.read("b.go"); got != clean {
		t.Fatalf("the other name stayed unformatted: %q", got)
	}
}

func TestWriteInAReadOnlyDirectoryFailsOnTheBackupLikeGofmt(t *testing.T) {
	if os.Getuid() == 0 {
		t.Fatal("run as a non-root user: root ignores directory permissions")
	}
	tr := newTree(t, map[string]string{"ro/a.go": messy})
	if err := os.Chmod("ro", 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(tr.dir, "ro"), 0o700) })
	_, stderr, err := tr.run("", "-w", "ro/a.go")
	if err == nil || !strings.Contains(stderr, "open ro/a.go.") || !strings.Contains(stderr, "permission denied") {
		t.Fatalf("err = %v, stderr %q", err, stderr)
	}
	if got := tr.read("ro/a.go"); got != messy {
		t.Fatalf("the file changed: %q", got)
	}
}

func TestWriteThroughASymlinkKeepsTheBackupBesideTheLinkAndLeavesNone(t *testing.T) {
	tr := newTree(t, map[string]string{"real/a.go": messy, "links/.keep": ""})
	if err := os.Symlink("../real/a.go", "links/a.go"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tr.run("", "-w", "links/a.go"); err != nil {
		t.Fatal(err)
	}
	if tr.read("real/a.go") != clean {
		t.Fatal("target not formatted")
	}
	for _, d := range []string{"real", "links"} {
		entries, _ := os.ReadDir(d)
		for _, e := range entries {
			if strings.Contains(e.Name(), ".go.") {
				t.Fatalf("leftover %s/%s", d, e.Name())
			}
		}
	}
}
