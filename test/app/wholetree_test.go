package app_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

const heavyTest = "package h\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nconst edition = 0\n\nfunc TestScript(t *testing.T) {\n\tif out, err := exec.Command(\"sh\", \"../scripts/ok.sh\").CombinedOutput(); err != nil {\n\t\tt.Fatal(string(out))\n\t}\n}\n"

type heavy struct {
	t          *testing.T
	dir, seen  string
	args       []string
	n, edition int
}

func newHeavy(t *testing.T) *heavy {
	t.Helper()
	env(t)
	t.Setenv("VXTEST_SPAWNTRACE", "late")
	if _, err := spawntrace.Run(exec.Command("true"), nil); testing.Short() || errors.Is(err, spawntrace.ErrUnsupported) {
		t.Skip("ptrace unavailable here")
	}
	h := &heavy{t: t, dir: t.TempDir(), seen: filepath.Join(t.TempDir(), "seen"), args: []string{"-all", "-cache", t.TempDir()}}
	write(t, h.dir, map[string]string{
		"go.mod": "module example.com/h\n\ngo 1.22\n", "h/h.go": "package h\n", "h/h_test.go": heavyTest, "docs/note.txt": "note\n", "scripts/data": "good\n", ".gitignore": "*.ign\n",
		"scripts/ok.sh": "grep TracerPid /proc/self/status >>" + h.seen + " || exit 9\ni=0\nwhile [ $i -lt 4000 ]; do [ -e ../docs ]; i=$((i+1)); done\n[ -e ../scripts/wait ] && while [ ! -e " + h.seen + ".go ]; do sleep 0.01; done\ngrep -q good ../scripts/data || exit 1\n[ $(ls ../list | wc -l) = 1 ] || exit 1\n[ \"$GOFLAGS\" != -tags=bad ] || exit 1\n[ ! -e ../bad.ign ]\n", "list/one": "",
	})
	git(t, h.dir, "init", "-q", "-b", "main")
	git(t, h.dir, "add", ".")
	git(t, h.dir, "commit", "-q", "-m", "base")
	h.settle()
	return h
}

func (h *heavy) settle() { time.Sleep(120 * time.Millisecond) }

func (h *heavy) edit(files map[string]string) {
	h.t.Helper()
	write(h.t, h.dir, files)
	h.settle()
}

func (h *heavy) source() {
	h.t.Helper()
	h.edition++
	h.edit(map[string]string{"h/h_test.go": strings.Replace(heavyTest, "edition = 0", "edition = "+strconv.Itoa(h.edition), 1)})
}

func (h *heavy) run(code int) string {
	h.t.Helper()
	got, out, errOut := run(h.t, h.dir, h.args...)
	if got != code {
		h.t.Fatalf("code %d, want %d: out %q err %q", got, code, out, errOut)
	}
	b, _ := os.ReadFile(h.seen)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	ran := len(lines) - h.n
	h.n = len(lines)
	switch {
	case strings.Contains(out, "(cached)") && ran == 0:
		return "cached"
	case ran != 1:
		h.t.Fatalf("the test ran %d times: out %q", ran, out)
	case strings.HasSuffix(lines[len(lines)-1], "\t0"):
		return "untraced"
	}
	return "traced"
}

func (h *heavy) want(what, how string, code int) {
	h.t.Helper()
	if got := h.run(code); got != how {
		h.t.Fatalf("%s: the test was %s, want %s", what, got, how)
	}
}

func TestARunAnEditForcesIsNotTracedAndItsPassHoldsOnlyWhileNothingChanges(t *testing.T) {
	h := newHeavy(t)
	h.n = 1
	h.seenStart()
	h.want("the first run", "traced", 0)
	h.source()
	h.want("an edit of the sources", "untraced", 0)
	h.want("no change", "cached", 0)
	h.edit(map[string]string{"scripts/data": "evil\n"})
	h.want("a file the child reads, of the same size", "traced", 1)
	h.edit(map[string]string{"scripts/data": "good\n"})
	h.want("the file put back", "traced", 0)
	h.edit(map[string]string{"docs/note.txt": "other\n"})
	h.want("a file nobody reads after a traced run", "cached", 0)
}

func TestAnIgnoredFileAndAPassLostToAnEditElsewhere(t *testing.T) {
	h := newHeavy(t)
	h.seenStart()
	h.want("the first run", "traced", 0)
	h.source()
	h.want("an edit of the sources", "untraced", 0)
	h.edit(map[string]string{"bad.ign": "x"})
	h.want("a new ignored file the child asks for", "traced", 1)
	if err := os.Remove(filepath.Join(h.dir, "bad.ign")); err != nil {
		t.Fatal(err)
	}
	h.want("it is gone again", "cached", 0)
	h.edit(map[string]string{"docs/note.txt": "other\n"})
	h.want("an edit elsewhere", "traced", 0)
	h.edit(map[string]string{"docs/note.txt": "third\n"})
	h.want("another one", "cached", 0)
	h.source()
	h.want("the next edit of the sources", "traced", 0)
}

func TestAnEditWhileAnUntracedTestRunsIsNeverStored(t *testing.T) {
	h := newHeavy(t)
	h.seenStart()
	h.want("the first run", "traced", 0)
	h.edit(map[string]string{"scripts/wait": ""})
	h.source()
	done := make(chan error, 1)
	go func() {
		time.Sleep(time.Second)
		for range 2000 {
			if b, _ := os.ReadFile(h.seen); strings.Count(string(b), "\n") > h.n {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		p := filepath.Join(h.dir, "scripts/data")
		done <- errors.Join(os.WriteFile(p, []byte("good!\n"), 0o600), os.WriteFile(h.seen+".go", nil, 0o600))
	}()
	h.want("an edit of the sources", "untraced", 0)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	h.settle()
	if how := h.run(0); how == "cached" {
		t.Fatal("a pass whose inputs changed while it ran was served")
	}
}

func (h *heavy) seenStart() {
	h.t.Helper()
	if err := os.WriteFile(h.seen, []byte("start\n"), 0o600); err != nil {
		h.t.Fatal(err)
	}
	h.n = 1
}

func TestWhatAnUntracedPassIsKeyedBy(t *testing.T) {
	for name, change := range map[string]func(h *heavy){
		"content of the same size":       func(h *heavy) { h.edit(map[string]string{"scripts/data": "evil\n"}) },
		"a new name in a directory":      func(h *heavy) { h.edit(map[string]string{"list/two": ""}) },
		"a missing file that appears":    func(h *heavy) { h.edit(map[string]string{"bad.ign": ""}) },
		"a tool variable of the process": func(h *heavy) { h.t.Setenv("GOFLAGS", "-tags=bad") },
		"a script without permission": func(h *heavy) {
			if err := os.Chmod(filepath.Join(h.dir, "scripts/data"), 0); err != nil {
				h.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHeavy(t)
			h.seenStart()
			t.Setenv("GOFLAGS", "")
			h.want("the first run", "traced", 0)
			h.source()
			h.want("an edit of the sources", "untraced", 0)
			h.want("no change", "cached", 0)
			change(h)
			if how := h.run(1); how == "cached" {
				t.Fatal("served from the cache")
			}
		})
	}
}

func TestATestThatLeavesFilesBelowTheRootIsAlwaysTraced(t *testing.T) {
	h := newHeavy(t)
	h.seenStart()
	script, err := os.ReadFile(filepath.Join(h.dir, "scripts/ok.sh"))
	if err != nil {
		t.Fatal(err)
	}
	h.edit(map[string]string{"scripts/ok.sh": "date +%N >../docs/left.txt\n" + string(script)})
	h.want("the first run", "traced", 0)
	for i := range 3 {
		h.source()
		h.want(fmt.Sprintf("edit %d of the sources", i), "traced", 0)
		h.want("no change", "cached", 0)
	}
}

func TestAFileWrittenByAnyoneElseDuringTheRunCostsOneRun(t *testing.T) {
	h := newHeavy(t)
	h.seenStart()
	h.want("the first run", "traced", 0)
	h.edit(map[string]string{"scripts/wait": ""})
	h.source()
	done := make(chan error, 1)
	go func() {
		for range 2000 {
			if b, _ := os.ReadFile(h.seen); strings.Count(string(b), "\n") > h.n {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		done <- errors.Join(os.WriteFile(filepath.Join(h.dir, "docs/report.txt"), []byte("x"), 0o600), os.WriteFile(h.seen+".go", nil, 0o600))
	}()
	h.want("an edit of the sources", "untraced", 0)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	h.settle()
	h.want("no change", "traced", 0)
	h.want("no change again", "cached", 0)
	h.source()
	h.want("the next edit", "traced", 0)
	h.want("no change after it", "cached", 0)
}

func TestATreeWhoseStateCannotBeToldIsNotWalkedAgain(t *testing.T) {
	h := newHeavy(t)
	h.seenStart()
	if err := os.Symlink(t.TempDir(), filepath.Join(h.dir, "docs/out")); err != nil {
		t.Fatal(err)
	}
	h.want("the first run", "traced", 0)
	h.source()
	h.want("an edit of the sources", "traced", 0)
	h.want("no change", "cached", 0)
	if !bookHolds(t, h.args[2], `"lost":256`) {
		t.Error("the refusal is not in the book: the next run would walk the tree for nothing")
	}
}

func (h *heavy) took(seconds, best float64) {
	h.t.Helper()
	book := cost.Open(h.args[2], h.dir)
	e, ok := book.Get("example.com/h/h")
	if !ok || e.Stops < 4000 {
		h.t.Fatalf("the book does not know the trace: %+v", e)
	}
	e.Seconds, e.Best = seconds, best
	book.Record("example.com/h/h", e)
	if err := book.Save(); err != nil {
		h.t.Fatal(err)
	}
}

func TestOneSlowRunDoesNotBringTheTraceBack(t *testing.T) {
	h := newHeavy(t)
	t.Setenv("VXTEST_SPAWNTRACE", "")
	h.seenStart()
	h.want("the first run", "traced", 0)
	h.took(40, 40)
	h.source()
	h.want("the edit after a run of 40 s", "traced", 0)
	h.took(4, 4)
	h.source()
	h.want("the edit after a run of 4 s", "untraced", 0)
	h.took(40, 4)
	h.source()
	h.want("the edit after a slow untraced run", "untraced", 0)
	h.want("no change", "cached", 0)
	h.edit(map[string]string{"scripts/data": "evil\n"})
	h.want("a file the child reads", "traced", 1)
}
