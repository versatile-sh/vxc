//go:build linux && amd64

package build

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func patchLinksForTest(t *testing.T, check string) *PatchLinks {
	t.Helper()
	dir := t.TempDir()
	linker := filepath.Join(dir, "link")
	if err := os.WriteFile(linker, []byte("linker"), 0o700); err != nil {
		t.Fatal(err)
	}
	l := NewPatchLinks(PatchConfig{Linker: linker, Check: check, Now: func() time.Time { return time.Unix(1, 0) }})
	if l == nil {
		t.Fatal("no patched linking on linux/amd64")
	}
	if why := l.Open(filepath.Join(dir, "links")); why != "" {
		t.Fatal(why)
	}
	return l
}

func savedForTest(t *testing.T) (slot string, files map[string]string) {
	t.Helper()
	dir := t.TempDir()
	slot = filepath.Join(dir, "slot")
	made := filepath.Join(slot, savedPrefix+"1")
	if err := os.MkdirAll(made, 0o750); err != nil {
		t.Fatal(err)
	}
	put := func(path, s string) string {
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	files, kept := map[string]string{}, map[string]string{}
	for i, p := range []string{"a", "main"} {
		files[p] = put(filepath.Join(dir, p+".a"), "archive "+p)
		kept[p] = filepath.Join(made, strconv.Itoa(i)+".a")
		if err := os.Link(files[p], kept[p]); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(made, "state"), "state")
	held := put(filepath.Join(made, "made.test"), "binary")
	s := savedLink{Format: savedFormat, Modinfo: []byte("info"), Boot: bootID(), Files: map[string]savedFile{}}
	if err := s.finish(slot, made, held, kept, fileSum); err == nil {
		return slot, files
	} else {
		t.Fatal(err)
	}
	return "", nil
}

func TestASavedLinkIsUsedOnlyForWhatItWasMadeFrom(t *testing.T) {
	current := func(slot string) string {
		b, err := os.ReadFile(filepath.Join(slot, "current"))
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(slot, string(b))
	}
	rewrite := func(path, s string) {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	restart := func(dir string) {
		p := filepath.Join(dir, "link.json")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		rewrite(p, strings.Replace(string(b), `"Boot":"`, `"Boot":"another`, 1))
	}
	copied := func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if p := filepath.Join(dir, e.Name()); e.Type().IsRegular() {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(p, filepath.Join(t.TempDir(), "before")); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, b, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	for _, tc := range []struct {
		name, modinfo, reason, changed string
		do                             func(slot string, files map[string]string)
	}{
		{name: "nothing changed"},
		{name: "renewed time", do: func(_ string, f map[string]string) { _ = os.Chtimes(f["a"], time.Unix(9, 0), time.Unix(9, 0)) }},
		{name: "same content in another file", do: func(_ string, f map[string]string) { rewrite(f["a"], "archive a") }},
		{name: "other content of the same size", changed: "a", do: func(_ string, f map[string]string) { rewrite(f["a"], "archive b") }},
		{name: "package added", reason: "other packages", do: func(_ string, f map[string]string) { f["b"] = f["a"] }},
		{name: "package replaced", reason: "other packages", do: func(_ string, f map[string]string) { f["b"] = f["a"]; delete(f, "a") }},
		{name: "build information", modinfo: "other", reason: "build information changed"},
		{name: "after a restart", do: func(slot string, _ map[string]string) { restart(current(slot)) }},
		{name: "archive damaged by a restart", reason: "saved link was damaged: an archive has changed", do: func(slot string, _ map[string]string) {
			restart(current(slot))
			rewrite(filepath.Join(current(slot), "0.a"), "archive ?")
		}},
		{name: "archive lost in a copy", reason: "saved link was damaged: ", do: func(slot string, _ map[string]string) {
			copied(current(slot))
			_ = os.Remove(filepath.Join(current(slot), "1.a"))
		}},
		{name: "copied with the cache", do: func(slot string, f map[string]string) { copied(current(slot)); copied(filepath.Dir(f["a"])) }},
		{name: "touched by a backup", do: func(slot string, _ map[string]string) { _ = os.Chmod(filepath.Join(current(slot), "state"), 0o400) }},
		{name: "torn record", reason: "saved link of another format", do: func(slot string, _ map[string]string) { rewrite(filepath.Join(current(slot), "link.json"), "{") }},
		{name: "gone", reason: "no saved link", do: func(slot string, _ map[string]string) { _ = os.RemoveAll(current(slot)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			slot, files := savedForTest(t)
			if tc.do != nil {
				tc.do(slot, files)
			}
			modinfo := "info"
			if tc.modinfo != "" {
				modinfo = tc.modinfo
			}
			_, changed, reason := saved(slot, modinfo, files, rememberedSums())
			if reason != tc.reason && (tc.reason == "" || !strings.HasPrefix(reason, tc.reason) || !strings.HasSuffix(tc.reason, " ")) {
				t.Fatalf("reason %q, want %q", reason, tc.reason)
			}
			if _, again, later := saved(slot, modinfo, files, func(string) (string, error) { return "", errors.New("read again") }); tc.reason == "" && tc.changed == "" && tc.name != "same content in another file" && tc.name != "copied with the cache" && (later != "" || len(again) > 0) {
				t.Errorf("the next run reads the archives once more: %q", later)
			}
			if _, ok := changed[tc.changed]; len(changed) > 1 || ok != (tc.changed != "") || len(changed) == 1 && !ok {
				t.Fatalf("changed %v, want %q", changed, tc.changed)
			}
		})
	}
}

func TestAFailedBuildDropsTheComparisonOfItsPatchedBinary(t *testing.T) {
	l := patchLinksForTest(t, CheckAll)
	p := newPatched(t, l)
	p.patch("m/a", "saved a", "binary", "kind")
	p.patch("m/b", "saved b", "binary", "kind")
	gone := l.jobs[0].Dir
	if err := Build(context.Background(), Request{Package: Package{ImportPath: "m/a", Dir: filepath.Join(t.TempDir(), "missing"), GoFiles: []string{"a.go"}}, Work: t.TempDir(), Patch: l}); err == nil {
		t.Fatal("a package without its files was built")
	}
	if len(l.jobs) != 1 || l.jobs[0].Package != "m/b" {
		t.Fatalf("comparisons left: %d", len(l.jobs))
	}
	if _, err := os.Stat(gone); err == nil {
		t.Error("its files are left")
	}
	if l.unproved("m/a") != "" || l.unproved("m/b") == "" {
		t.Error("the binary that takes the place of the patched one counts as patched, or another package's does not")
	}
	var started []string
	l.Finish(t.TempDir(), func(links string) error { started = append(started, links); return nil })
	left := waiting(l.Dir)
	if len(started) != 1 || started[0] != l.Dir || len(left) != 1 {
		t.Fatalf("started %v, waiting %v", started, left)
	}
	if b, err := os.ReadFile(left[0]); err != nil || !strings.Contains(string(b), "m/b") {
		t.Errorf("waiting: %s, %v", b, err)
	}
}

func TestNothingIsKeptOfALinkFromUnsoundArchives(t *testing.T) {
	for name, unsound := range map[string]error{"sound": nil, "unsound": errors.New("unsound"), "nobody says": errors.New("unset")} {
		t.Run(name, func(t *testing.T) {
			l := patchLinksForTest(t, CheckAll)
			slot, binary := filepath.Join(l.Dir, "slot"), filepath.Join(t.TempDir(), "x.test")
			if err := os.MkdirAll(slot, 0o750); err != nil {
				t.Fatal(err)
			}
			answer := make(chan struct{})
			in := linkInput{pkg: "m/a", linker: l.Linker, files: map[string]string{"main": l.Linker}, settled: func() error { <-answer; return unsound }}
			if name == "nobody says" {
				in.settled = nil
			}
			err := l.save(context.Background(), in, slot, l.Linker, "v1", binary, func(_ string, env []string, _ map[string]string) error {
				state := strings.TrimPrefix(env[len(env)-1], "VXSTATE=")
				return errors.Join(os.WriteFile(state, []byte("state"), 0o600), os.WriteFile(binary, []byte("binary"), 0o700))
			})
			if err != nil {
				t.Fatal(err)
			}
			j, err := l.check(in, slot, binary)
			if err != nil {
				t.Fatal(err)
			}
			j.Saved, j.Links, j.Version = slot, l.Dir, "v1"
			l.jobs = append(l.jobs, j)
			if _, err := os.Stat(filepath.Join(slot, "current")); err == nil {
				t.Error("published before the answer")
			}
			close(answer)
			started := 0
			l.Finish(t.TempDir(), func(links string) error { started++; return nil })
			if left := len(waiting(l.Dir)); (left == 2) != (unsound == nil) || left != 0 && unsound != nil {
				t.Errorf("%d in the queue", left)
			}
			if _, err := os.Stat(j.Dir); (err == nil) != (unsound == nil) {
				t.Error("files of the comparison left or lost")
			}
			_ = workerForTest(l.Dir, 0).Run(t.Context())
			_, err = os.Stat(filepath.Join(slot, "current"))
			if kept := err == nil; kept != (unsound == nil) || (started == 1) != (unsound == nil) {
				t.Errorf("kept %v, workers started %d", kept, started)
			}
		})
	}
}

func TestASavedLinkOutlivesTheWorkFolderOfItsBuild(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	work := t.TempDir()
	archive, binary := filepath.Join(work, "main.a"), filepath.Join(work, "x.test")
	if err := os.WriteFile(archive, []byte("archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	answer := make(chan struct{})
	in := linkInput{pkg: "m/a", linker: l.Linker, files: map[string]string{"main": archive}, settled: func() error { <-answer; return nil }}
	var linked map[string]string
	full := func(_ string, env []string, files map[string]string) error {
		linked = files
		state, saves := strings.CutPrefix(env[len(env)-1], "VXSTATE=")
		if !saves {
			return errors.New("not the state-saving linker")
		}
		return errors.Join(os.WriteFile(state, []byte("state"), 0o600), os.WriteFile(binary, []byte("binary"), 0o700))
	}
	slot := filepath.Join(l.Dir, "slot")
	l.edited(slot)
	if !l.edited(slot) {
		t.Fatal("the second link does not count as an edit")
	}
	if err := l.save(context.Background(), in, slot, l.Linker, "v1", binary, full); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(work); err != nil {
		t.Fatal(err)
	}
	close(answer)
	l.Finish(t.TempDir(), func(string) error { return nil })
	workForTest(t, l)
	if b, err := os.ReadFile(linked["main"]); err != nil || string(b) != "archive" {
		t.Errorf("the archive that the state names: %q, %v", b, err)
	}
	name, err := os.ReadFile(filepath.Join(slot, "current"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(slot, string(name), "base.test")); err != nil || string(b) != "binary" {
		t.Errorf("base binary: %q, %v", b, err)
	}
}
