package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAnEntryOfGOCACHEIsReadOnlyAsGoWroteIt(t *testing.T) {
	dir, id, out := t.TempDir(), strings.Repeat("ab", 32), strings.Repeat("cd", 32)
	if err := os.MkdirAll(filepath.Join(dir, "ab"), 0o750); err != nil {
		t.Fatal(err)
	}
	g := &goVets{cache: dir}
	for body, want := range map[string]string{
		"v1 " + id + " " + out + "                   12  1797000000000000000\n":                       out,
		"v2 " + id + " " + out + "                   12  1797000000000000000\n":                       "",
		"v1 " + strings.Repeat("ef", 32) + " " + out + "                   12  1797000000000000000\n": "",
		"v1 " + id + " " + out[:10] + " 12 1797000000000000000\n":                                     "",
		"v1 " + id + " " + out + " 12 later\n":                                                        "",
		"":                                                                                            "",
	} {
		if err := os.WriteFile(filepath.Join(dir, "ab", id+"-a"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		got, at := g.entry(id)
		if got != want || want != "" && at.UnixNano() != 1797000000000000000 {
			t.Errorf("%q: got %q of %v, want %q", body, got, at, want)
		}
	}
	if _, ok := g.fullID("no build ID"); ok {
		t.Error("a text that is no build ID was completed")
	}
}

func TestFactsThatDoNotMatchTheirNameAreNotTaken(t *testing.T) {
	h, out := newHeldTree(t), strings.Repeat("cd", 32)
	if err := os.MkdirAll(filepath.Join(h.dir, "cd"), 0o750); err != nil {
		t.Fatal(err)
	}
	h.put("cd/"+out+"-d", "damaged")
	g := &goVets{cache: h.dir, known: map[string]string{depID: out}, holds: h.batch.holds, same: func(string) bool { return true }}
	if _, ok := g.result(depID, nil, nil, false); ok || g.taken.Load() != 0 {
		t.Error("a damaged facts file was taken")
	}
}

func TestAFileGoLeavesOutOfItsHashMustBeOlderThanTheVetResult(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x_windows.go")
	if err := os.WriteFile(file, []byte("package x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !youngerThan(file, time.Now()) {
		t.Error("a file written while vet may have run counts as older than its result")
	}
	if youngerThan(file, time.Now().Add(time.Hour)) {
		t.Error("a file written long before the result counts as younger")
	}
	if !youngerThan(file+".gone", time.Now().Add(time.Hour)) {
		t.Error("a file that is gone counts as seen by vet")
	}
}

func TestTheVetOfGoIsNotTakenBesideOtherFactsOfAnImport(t *testing.T) {
	h, out := newHeldTree(t), sumOf([]byte("facts"))
	if err := os.MkdirAll(filepath.Join(h.dir, out[:2]), 0o750); err != nil {
		t.Fatal(err)
	}
	h.put(out[:2]+"/"+out+"-d", "facts")
	g := &goVets{cache: h.dir, known: map[string]string{userID: out, depID: out}, holds: h.batch.holds, same: func(string) bool { return true }}
	if _, ok := g.result(userID, map[string]vetx{depID: {sum: out}}, nil, false); !ok {
		t.Error("facts made with the same facts of the import were refused")
	}
	if _, ok := g.result(userID, map[string]vetx{depID: {sum: sumOf([]byte("after an edit"))}}, nil, false); ok {
		t.Error("facts made with other facts of the import were taken")
	}
}
