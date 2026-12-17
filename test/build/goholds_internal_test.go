package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const depID, userID = "example.com/m/d", "example.com/m/user"

type heldTree struct {
	t     *testing.T
	dir   string
	batch *schedBatch
	dep   *schedNode
	user  *schedNode
}

func (h heldTree) put(name, body string) string {
	h.t.Helper()
	path := filepath.Join(h.dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		h.t.Fatal(err)
	}
	return path
}

func (h heldTree) archive(name, export string) string {
	h.t.Helper()
	member := "go object\n$$B\n" + export
	return h.put(name, fmt.Sprintf("!<arch>\n%-16s%-12d%-6d%-6d%-8o%-10d`\n%s", "__.PKGDEF", 0, 0, 0, 0o644, len(member), member))
}

func newHeldTree(t *testing.T) heldTree {
	t.Helper()
	h := heldTree{t: t, dir: t.TempDir()}
	module := json.RawMessage(`{"Path": "example.com/m", "GoVersion": "1.27"}`)
	node := func(id, file string, imports ...string) *Node {
		h.put(file, "package x\n")
		return &Node{listed: listed{ImportPath: id, listedVet: listedVet{Dir: h.dir, GoFiles: []string{file}, Imports: imports, Module: module}}}
	}
	dep, user := node(depID, "d.go"), node(userID, "user.go", depID, "unsafe")
	answer := &GoHolds{began: time.Now().Add(time.Hour), done: make(chan struct{}), all: map[string]heldPackage{}}
	for _, n := range []*Node{dep, user} {
		l := n.listed
		l.Export = h.archive(n.GoFiles[0]+".a", n.ImportPath)
		answer.all[n.ImportPath] = heldPackage{listed: l}
	}
	close(answer.done)
	h.dep, h.user = &schedNode{pkg: dep, done: make(chan struct{})}, &schedNode{pkg: user, done: make(chan struct{})}
	h.batch = &schedBatch{
		c: compiler{objs: NewObjects(h.dir, time.Now), work: filepath.Join(h.dir, "work")}, holds: answer,
		graph: &Graph{nodes: map[string]*Node{depID: dep, userID: user}}, nodes: map[string]*schedNode{depID: h.dep, userID: h.user},
	}
	return h
}

func TestAnArchiveOfGoIsTakenOnlyForTheSourcesGoSaw(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(h heldTree)
		taken  bool
	}{
		"nothing changed":      {func(heldTree) {}, true},
		"a source was written": {func(h heldTree) { h.batch.holds.began = time.Now(); h.put("d.go", "package x // edited\n") }, false},
		"go.mod was written": {func(h heldTree) {
			h.batch.holds.began = time.Now()
			h.put("go.mod", "module example.com/m\n\ngo 1.21\n")
		}, false},
		"a file appeared": {func(h heldTree) { h.dep.pkg.GoFiles = append(h.dep.pkg.GoFiles, "user.go") }, false},
		"an assembly file went away": {func(h heldTree) {
			l := h.batch.holds.all[depID]
			l.SFiles = []string{"d.s"}
			h.batch.holds.all[depID] = l
		}, false},
		"another version of it": {func(h heldTree) { h.dep.pkg.Dir = h.t.TempDir() }, false},
		"go did not hold it":    {func(h heldTree) { l := h.batch.holds.all[depID]; l.Export = ""; h.batch.holds.all[depID] = l }, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHeldTree(t)
			old := time.Now().Add(-time.Hour)
			for _, f := range []string{"d.go", "user.go"} {
				if err := os.Chtimes(filepath.Join(h.dir, f), old, old); err != nil {
					t.Fatal(err)
				}
			}
			tc.change(h)
			out := filepath.Join(h.dir, "out.a")
			if got := h.batch.takeHeld(h.dep.pkg, out); got != tc.taken || exists(out) != tc.taken {
				t.Errorf("taken %v, want %v", got, tc.taken)
			}
		})
	}
}

func TestAnArchiveOfGoIsNotTakenBesideAnImportGoDidNotSee(t *testing.T) {
	h := newHeldTree(t)
	h.dep.settle(h.archive("other.a", "edited"), nil)
	if got := h.batch.held(h.user.pkg); got != "" {
		t.Errorf("%s was taken although its import has other export data now, so the link would fail", got)
	}
	h = newHeldTree(t)
	h.dep.settle(h.archive("same.a", depID), nil)
	if h.batch.held(h.user.pkg) == "" {
		t.Error("the archive was refused although its import has the export data go saw")
	}
}

func TestCoverageOverlaysAndTheRaceDetectorAskNothingOfGo(t *testing.T) {
	for name, in := range map[string]Instrument{"coverage": {Cover: &Cover{}}, "an overlay": {Overlay: map[string]string{"a": "b"}}, "race": {Race: true}, "fuzz": {Fuzz: true}, "trimpath": {Trimpath: true}} {
		if h := AskGoHolds(t.Context(), t.TempDir(), nil, in, nil, true, time.Now()); h != nil {
			h.Close()
			t.Errorf("%s: go was asked", name)
		}
	}
}

func TestOnlyAnEmptyCacheOnThisDiskIsKnownToHoldNothing(t *testing.T) {
	empty, filled := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(filled, "00"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filled, "00", "00ab-d"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		goEnv map[string]string
		env   []string
		want  bool
	}{
		"empty":                    {map[string]string{"GOCACHE": empty}, []string{"GOCACHEPROG="}, true},
		"filled":                   {map[string]string{"GOCACHE": filled}, nil, false},
		"unknown":                  {map[string]string{}, nil, false},
		"a program of go env -w":   {map[string]string{"GOCACHE": empty, "GOCACHEPROG": "prog"}, nil, false},
		"a program of the process": {map[string]string{"GOCACHE": empty}, []string{"GOCACHEPROG=prog"}, false},
	} {
		if got := HoldsNothing(tc.goEnv, tc.env) != nil; got != tc.want {
			t.Errorf("%s: holds nothing %v, want %v", name, got, tc.want)
		}
	}
}
