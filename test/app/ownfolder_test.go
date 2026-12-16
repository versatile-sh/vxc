package app_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const readsOwn = "\tif out, err := exec.Command(\"grep\", \"-q\", \"good\", \"../.vtc/state\").CombinedOutput(); err != nil {\n\t\tt.Fatal(string(out))\n\t}\n}\n"

func newOwner(t *testing.T, reads bool) (h *heavy, source func(reads bool)) {
	t.Helper()
	h = newHeavy(t)
	h.seenStart()
	h.args = append(h.args, "-own-folder", filepath.Join(h.dir, ".vtc"))
	n := 0
	source = func(reads bool) {
		n++
		text := strings.Replace(heavyTest, "edition = 0", "edition = "+strings.Repeat("1", n), 1)
		if reads {
			text = strings.TrimSuffix(text, "}\n") + readsOwn
		}
		h.edit(map[string]string{"h/h_test.go": text})
	}
	h.edit(map[string]string{".vtc/state": "good\n"})
	source(reads)
	return h, source
}

func (h *heavy) own(text string) { h.t.Helper(); h.edit(map[string]string{".vtc/state": text}) }

func TestThePassOfAnUntracedRunOutlivesWhatTheCallerWritesToItsOwnFolder(t *testing.T) {
	h, source := newOwner(t, false)
	h.want("the first run", "traced", 0)
	source(false)
	h.want("an edit of the sources", "untraced", 0)
	h.own("good, and more\n")
	h.want("the caller wrote to its folder", "cached", 0)
	h.edit(map[string]string{".vtc2/state": "x\n"})
	h.want("a folder whose name only begins so", "traced", 0)
}

func TestWithoutANamedFolderEveryFileBelowTheRootCounts(t *testing.T) {
	h, source := newOwner(t, false)
	h.args = h.args[:len(h.args)-2]
	h.want("the first run", "traced", 0)
	source(false)
	h.want("an edit of the sources", "untraced", 0)
	h.own("good, and more\n")
	h.want("a file below .vtc changed", "traced", 0)
}

func TestATestWhoseChildReadTheOwnFolderOfTheCallerKeepsItInItsState(t *testing.T) {
	h, source := newOwner(t, true)
	h.want("the first run", "traced", 0)
	source(true)
	h.want("an edit of the sources", "untraced", 0)
	h.want("no change", "cached", 0)
	h.own("bad\n")
	h.want("what the child reads there changed", "traced", 1)
}

func TestAReadOfTheOwnFolderThatAnEditAddsIsNoticedByTheNextTrace(t *testing.T) {
	h, source := newOwner(t, false)
	h.want("the first run", "traced", 0)
	source(true)
	h.want("an edit that adds the read", "untraced", 0)
	h.own("good, and more\n")
	h.want("the gap: nobody has seen the read yet", "cached", 0)
	h.edit(map[string]string{"docs/note.txt": "other\n"})
	h.want("an edit elsewhere brings the trace back", "traced", 0)
	h.own("bad\n")
	h.want("now the read is known", "traced", 1)
}
