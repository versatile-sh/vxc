//go:build linux && amd64

package build

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

func workerForTest(dir string, free int64) BackgroundLinks {
	return BackgroundLinks{Dir: dir, Env: os.Environ(), Now: func() time.Time { return time.Unix(1, 0) }, Free: func() (int64, bool) { return free, true }}
}

func workForTest(t *testing.T, l *PatchLinks) {
	t.Helper()
	w := workerForTest(l.Dir, 1<<40)
	w.Now = l.Now
	if err := w.Run(t.Context()); err != nil {
		t.Error(err)
	}
}

func compareForTest(t *testing.T, links, pkg, linker string, at int64) *LinkJob {
	t.Helper()
	slot := filepath.Join(links, pkg)
	j := &LinkJob{Package: pkg, Slot: slot, Dir: filepath.Join(slot, ".job-1"), Links: links, Version: "v1", Saved: slot, Linker: linker, Env: linkEnv(os.Environ()), Paths: searchPaths(os.Environ()), Files: map[string]string{"main": "main.a"},
		Known: filepath.Join(links, "kinds", pkg), Results: t.TempDir(), Keep: filepath.Join(t.TempDir(), "kept", pkg)}
	if err := errors.Join(os.MkdirAll(j.Dir, 0o750), os.WriteFile(filepath.Join(j.Dir, "made.test"), []byte("binary\n"), 0o700), enqueue(links, queued{Compare: j}, time.Unix(at, 0))); err != nil {
		t.Fatal(err)
	}
	return j
}

func there(path string) bool { _, err := os.Stat(path); return err == nil }

func TestManyComparisonsAreMadeOneAtATime(t *testing.T) {
	links, seen := t.TempDir(), t.TempDir()
	linker := fakeLinker(t, "mkdir "+seen+"/one 2>/dev/null || echo >> "+seen+"/overlap\necho >> "+seen+"/count\necho binary > $2\nrmdir "+seen+"/one\n")
	var jobs []*LinkJob
	for i := range 40 {
		jobs = append(jobs, compareForTest(t, links, fmt.Sprintf("p%d", i), linker, int64(i)))
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := workerForTest(links, 1<<40).Run(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if b, _ := os.ReadFile(filepath.Join(seen, "count")); len(b) != len(jobs) || there(filepath.Join(seen, "overlap")) {
		t.Errorf("%d links for %d comparisons, two at once: %v", len(b), len(jobs), there(filepath.Join(seen, "overlap")))
	}
	for _, j := range jobs {
		if !there(j.Keep) || !there(j.Known) || there(j.Dir) {
			t.Fatalf("%s: kept %v, kind known %v, files left %v", j.Package, there(j.Keep), there(j.Known), there(j.Dir))
		}
	}
	if n := len(waiting(links)); n != 0 {
		t.Errorf("%d left in the queue", n)
	}
}

func TestAWorkerStopsItsLinkForARun(t *testing.T) {
	links, seen := t.TempDir(), t.TempDir()
	started := filepath.Join(seen, "started")
	j := compareForTest(t, links, "p", fakeLinker(t, "[ -e "+started+" ] && { echo binary > $2; exit 0; }\necho > "+started+"\nexec sleep 1000\n"), 1)
	done := make(chan error, 1)
	go func() { done <- workerForTest(links, 1<<40).Run(t.Context()) }()
	for !there(started) && t.Context().Err() == nil {
		if !pause(t.Context()) {
			t.Fatal("the link did not start")
		}
	}
	l := NewPatchLinks(PatchConfig{Linker: "x", Check: CheckNone, Now: func() time.Time { return time.Unix(1, 0) }})
	if why := l.Open(links); why != "" {
		t.Fatal(why)
	}
	for range 4 {
		pause(t.Context())
	}
	select {
	case err := <-done:
		t.Fatalf("ended beside a run: %v", err)
	default:
	}
	if there(j.Keep) {
		t.Fatal("compared beside a run")
	}
	l.Finish("", func(string) error { return nil })
	if err := <-done; err != nil || !there(j.Keep) {
		t.Fatalf("after the run: %v, kept %v", err, there(j.Keep))
	}
}

func TestTheWorkerLinksThoughTheTemporaryFolderOfTheRunIsGone(t *testing.T) {
	links, gone := t.TempDir(), filepath.Join(t.TempDir(), "gone")
	j := compareForTest(t, links, "p", fakeLinker(t, "touch \"$TMPDIR/x\" || exit 1\necho binary > $2\n"), 1)
	w := workerForTest(links, 1<<40)
	w.Env = append(slices.DeleteFunc(w.Env, func(e string) bool { return strings.HasPrefix(e, "TMPDIR=") }), "TMPDIR="+gone)
	if err := w.Run(t.Context()); err != nil || !there(j.Keep) {
		t.Fatalf("%v, kept %v", err, there(j.Keep))
	}
	if there(gone) || there(j.Dir) {
		t.Errorf("left: the folder of the run %v, the job %v", there(gone), there(j.Dir))
	}
}

func TestWhatCannotBeComparedStaysDue(t *testing.T) {
	for name, c := range map[string]struct {
		free   int64
		script string
	}{
		"little memory":  {1 << 20, "exit 0\n"},
		"linker failure": {1 << 40, "echo broken; exit 1\n"},
	} {
		t.Run(name, func(t *testing.T) {
			links := t.TempDir()
			j := compareForTest(t, links, "p", fakeLinker(t, c.script), 1)
			if err := workerForTest(links, c.free).Run(t.Context()); err == nil || !strings.Contains(err.Error(), "was not compared") {
				t.Fatalf("got %v", err)
			}
			if there(j.Keep) || there(j.Known) || there(j.Dir) || there(filepath.Join(j.Saved, comparedMark)) {
				t.Error("something counts as proven that was not compared")
			}
		})
	}
}

func TestADifferenceTurnsPatchedLinkingOff(t *testing.T) {
	links := t.TempDir()
	j := compareForTest(t, links, "p", fakeLinker(t, "echo other > $2\n"), 1)
	if err := workerForTest(links, 1<<40).Run(t.Context()); !errors.Is(err, errDiffers) {
		t.Fatalf("got %v", err)
	}
	l := NewPatchLinks(PatchConfig{Linker: "x", Check: CheckNone})
	if why := l.Open(links); !strings.Contains(why, "differs from a full link") || !l.isOff("v1") || there(j.Keep) {
		t.Errorf("said %q, off %v, kept %v", why, l.isOff("v1"), there(j.Keep))
	}
}

func TestARunSavesOnlySoManyLinks(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	for i := range savesPerRun + 1 {
		if l.plan(1) != (i < savesPerRun) {
			t.Fatalf("link %d", i)
		}
	}
	if l.plannedLinks = 0; l.plan(savedBytes / stateShare) {
		t.Error("saves above the limit in bytes")
	}
}

func TestLinksInUseAreNotGivenUpForNewOnes(t *testing.T) {
	now := time.Unix(1<<33, 0)
	for name, c := range map[string]struct {
		idle  time.Duration
		free  int64
		saves bool
	}{"in use": {time.Minute, 1 << 20, false}, "in use with room": {time.Minute, savedBytes / 4, true}, "unused for hours": {3 * time.Hour, 1 << 20, true}} {
		t.Run(name, func(t *testing.T) {
			links := t.TempDir()
			for _, slot := range []string{"a", "b"} {
				dir := filepath.Join(links, slot, savedPrefix+"1")
				state, current := filepath.Join(dir, "state"), filepath.Join(links, slot, "current")
				if err := errors.Join(os.MkdirAll(dir, 0o750), os.WriteFile(state, nil, 0o600), os.Truncate(state, (savedBytes-c.free)/2), os.WriteFile(current, []byte(savedPrefix+"1"), 0o600)); err != nil {
					t.Fatal(err)
				}
				when := now.Add(-c.idle)
				if err := errors.Join(os.Chtimes(dir, when, when), os.Chtimes(current, when, when)); err != nil {
					t.Fatal(err)
				}
			}
			share := linkShare{links, savedBytes}
			share.trim(now, false)
			l := NewPatchLinks(PatchConfig{Linker: "x", Check: CheckNone, Now: func() time.Time { return now }})
			l.Open(links)
			if kept := there(filepath.Join(links, "a")) && there(filepath.Join(links, "b")); kept != (c.idle < savedIdle) {
				t.Errorf("links used %v ago were kept: %v", c.idle, kept)
			}
			if l.plan(unknownBinary) != c.saves {
				t.Errorf("a full folder whose links were used %v ago: saves %v, want %v", c.idle, !c.saves, c.saves)
			}
		})
	}
}

func TestTheLimitCountsArchivesThatNobodyElseHolds(t *testing.T) {
	links, cache := t.TempDir(), t.TempDir()
	now := time.Unix(1<<33, 0)
	big := func(path string) {
		t.Helper()
		f, err := os.Create(path)
		if err == nil {
			err = errors.Join(f.Truncate(savedBytes/4*3), f.Close())
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	big(filepath.Join(cache, "a.a"))
	big(filepath.Join(cache, "b.a"))
	for i, slot := range []string{"old", "middle", "new"} {
		dir := filepath.Join(links, slot, savedPrefix+"1")
		archive := map[string]string{"old": "a.a", "middle": "a.a", "new": "b.a"}[slot]
		if err := errors.Join(os.MkdirAll(dir, 0o750), os.Link(filepath.Join(cache, archive), filepath.Join(dir, "0.a")), os.WriteFile(filepath.Join(links, slot, "current"), []byte(savedPrefix+"1"), 0o600)); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{dir, filepath.Join(links, slot, "current")} {
			when := now.Add(time.Duration(i-3) * time.Minute)
			if err := os.Chtimes(p, when, when); err != nil {
				t.Fatal(err)
			}
		}
	}
	share := linkShare{links, savedBytes}
	left := func() string {
		var out []string
		for _, s := range []string{"old", "middle", "new"} {
			if there(filepath.Join(links, s)) {
				out = append(out, s)
			}
		}
		return strings.Join(out, " ")
	}
	if share.trim(now, false); left() != "old middle new" {
		t.Fatalf("archives of the object cache were counted: left %q", left())
	}
	if err := os.Remove(filepath.Join(cache, "a.a")); err != nil {
		t.Fatal(err)
	}
	if share.trim(now, false); left() != "old middle new" {
		t.Fatalf("one archive of a held twice fits: left %q", left())
	}
	if err := os.Remove(filepath.Join(cache, "b.a")); err != nil {
		t.Fatal(err)
	}
	if share.trim(now, false); left() != "new" {
		t.Fatalf("left %q, want the newest", left())
	}
	if got := SavedLinkBytes(links); got < savedBytes/4*3 || got > savedBytes {
		t.Errorf("says it takes %d bytes", got)
	}
}

func TestASavedLinkWaitsForItsLinker(t *testing.T) {
	for name, c := range map[string]struct {
		leaves string
		kept   bool
	}{"state": {"state", true}, "refusal": {"state.no", false}, "nothing": {"", false}} {
		t.Run(name, func(t *testing.T) {
			l := patchLinksForTest(t, CheckNone)
			work := t.TempDir()
			archive, binary := filepath.Join(work, "main.a"), filepath.Join(work, "x.test")
			if err := errors.Join(os.WriteFile(archive, []byte("archive"), 0o600), os.WriteFile(binary, []byte("binary"), 0o700)); err != nil {
				t.Fatal(err)
			}
			gate := filepath.Join(work, "gate")
			leave := ""
			if c.leaves != "" {
				leave = `echo x > $(dirname "$VXSTATE")/` + c.leaves
			}
			linker := fakeLinker(t, `eval "printf x >&$VXDONE"; until [ -e `+gate+` ]; do :; done; `+leave+"\n")
			in := linkInput{pkg: "m/a", linker: l.Linker, files: map[string]string{"main": archive}, settled: compiler{}.settled, early: func(_ string, env []string, _ map[string]string, locks []*os.File) error {
				return compiler{}.startLinker(t.Context(), work, "m/a", linker, nil, append(os.Environ(), env...), locks)
			}}
			slot := filepath.Join(l.Dir, "slot")
			if err := os.MkdirAll(slot, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := l.save(t.Context(), in, slot, l.Linker, "v1", binary, nil); err != nil {
				t.Fatal(err)
			}
			l.Finish(t.TempDir(), func(string) error { return nil })
			done := make(chan error, 1)
			go func() { done <- workerForTest(l.Dir, 1<<40).Run(t.Context()) }()
			for range 4 {
				pause(t.Context())
			}
			if there(filepath.Join(slot, "current")) {
				t.Fatal("published while the linker was at work")
			}
			if err := os.WriteFile(gate, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := <-done; (err == nil) != c.kept || there(filepath.Join(slot, "current")) != c.kept {
				t.Fatalf("got %v, published %v", err, there(filepath.Join(slot, "current")))
			}
		})
	}
}

func TestALinkWithoutAPlaceIsSavedAfterTheRun(t *testing.T) {
	for name, c := range map[string]struct {
		script string
		free   int64
		kept   bool
	}{
		"saved":         {`echo state > "$VXSTATE"; echo binary > "$2"` + "\n", 1 << 40, true},
		"refused":       {`echo why > "$VXSTATE.no"; echo binary > "$2"` + "\n", 1 << 40, false},
		"failed":        {"exit 1\n", 1 << 40, false},
		"little memory": {"exit 0\n", 1 << 20, false},
	} {
		t.Run(name, func(t *testing.T) {
			l := patchLinksForTest(t, CheckNone)
			for {
				f := l.writer()
				if f == nil {
					break
				}
				defer f.Close()
			}
			work := t.TempDir()
			archive, binary := filepath.Join(work, "main.a"), filepath.Join(work, "x.test")
			if err := os.WriteFile(archive, []byte("archive"), 0o600); err != nil {
				t.Fatal(err)
			}
			stock, slot := 0, filepath.Join(l.Dir, "slot")
			if err := os.MkdirAll(slot, 0o750); err != nil {
				t.Fatal(err)
			}
			in := linkInput{pkg: "m/a", linker: "stock", env: os.Environ(), files: map[string]string{"main": archive}, settled: compiler{}.settled}
			err := l.save(t.Context(), in, slot, fakeLinker(t, c.script), "v1", binary, func(linker string, _ []string, _ map[string]string) error {
				if linker == "stock" {
					stock++
				}
				return os.WriteFile(binary, []byte("binary\n"), 0o700)
			})
			if err != nil || stock != 1 || len(l.saves) != 1 {
				t.Fatalf("got %v, %d links with the stock linker, %d to save", err, stock, len(l.saves))
			}
			if err := os.RemoveAll(work); err != nil {
				t.Fatal(err)
			}
			l.Finish("", func(string) error { return nil })
			if err := workerForTest(l.Dir, c.free).Run(t.Context()); (err == nil) != c.kept {
				t.Fatalf("got %v", err)
			}
			var said []string
			next := patchLinksForTest(t, CheckNone)
			next.Log = func(_, what string) { said = append(said, what) }
			if next.Open(l.Dir); len(said) > 0 == c.kept || !c.kept && !strings.Contains(said[0], "m/a: link not saved: ") {
				t.Errorf("the next run says %q", said)
			}
			current, _ := os.ReadFile(filepath.Join(slot, "current"))
			base, _ := os.ReadFile(filepath.Join(slot, string(current), "base.test"))
			if there(filepath.Join(slot, "current")) != c.kept || c.kept && string(base) != "binary\n" {
				t.Errorf("published %q with binary %q", current, base)
			}
			if left, _ := filepath.Glob(filepath.Join(slot, savedPrefix+"*")); len(left) > 0 != c.kept {
				t.Errorf("left %v", left)
			}
		})
	}
}

func TestLaterSavesEndPerRunAndOnceThePackageIsSaved(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	work := t.TempDir()
	archive, binary := filepath.Join(work, "main.a"), filepath.Join(work, "x.test")
	if err := errors.Join(os.WriteFile(archive, []byte("archive"), 0o600), os.WriteFile(binary, []byte("binary"), 0o700)); err != nil {
		t.Fatal(err)
	}
	in := linkInput{pkg: "m/a", linker: "stock", env: os.Environ(), files: map[string]string{"main": archive}, settled: compiler{}.settled}
	ran := filepath.Join(work, "ran")
	linker := fakeLinker(t, "echo >> "+ran+`; echo state > "$VXSTATE"; echo binary > "$2"`+"\n")
	slot := filepath.Join(l.Dir, "slot")
	if err := os.MkdirAll(slot, 0o750); err != nil {
		t.Fatal(err)
	}
	for range laterPerRun + 3 {
		if err := l.saveLater(in, slot, linker, binary, func(string, []string, map[string]string) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if len(l.saves) != laterPerRun {
		t.Fatalf("%d links to save after one run, want %d", len(l.saves), laterPerRun)
	}
	for _, j := range l.saves {
		if err := os.Chtimes(j.Dir, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
			t.Fatal(err)
		}
	}
	l.Finish("", func(string) error { return nil })
	if err := workerForTest(l.Dir, 1<<40).Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ran); len(b) != 1 {
		t.Errorf("%d links for one package", len(b))
	}
}

func TestTheNewestRunAndTheSlowestLinkComeFirst(t *testing.T) {
	job := func(took time.Duration) *SaveJob { return &SaveJob{Again: &LinkAgain{Took: took}} }
	ahead := func(order int) *SaveJob { return &SaveJob{Again: &LinkAgain{Took: 20, Ahead: true, Order: order}} }
	all := map[string]*SaveJob{"q/01-a": job(9), "q/02-b": job(3), "q/02-c": job(5), "q/02-d": job(4), "q/03-e": ahead(2), "q/03-f": ahead(1), "q/01-g": ahead(0)}
	var order []string
	for len(all) > 0 {
		n := nextAgain(all)
		order = append(order, n)
		delete(all, n)
	}
	if got := strings.Join(order, " "); got != "q/02-c q/02-d q/02-b q/01-a q/03-f q/03-e q/01-g" {
		t.Errorf("order: %s", got)
	}
}

func TestThePlacesForWritersCountTheLinkersOfAllRuns(t *testing.T) {
	first, work := patchLinksForTest(t, CheckNone), t.TempDir()
	gate := filepath.Join(work, "gate")
	linker := fakeLinker(t, `eval "printf x >&$VXDONE"; until [ -e `+gate+` ]; do sleep 0.01; done`+"\n")
	places := 0
	for {
		f := first.writer()
		if f == nil {
			break
		}
		places++
		err := compiler{}.startLinker(t.Context(), work, "p", linker, nil, os.Environ(), []*os.File{f})
		if cerr := f.Close(); err != nil || cerr != nil {
			t.Fatal(err, cerr)
		}
	}
	first.Finish("", func(string) error { return nil })
	next := NewPatchLinks(first.PatchConfig)
	next.Open(first.Dir)
	if places == 0 || places > statesAtOnce || next.writer() != nil {
		t.Fatalf("%d places, and the next run finds another one although the linkers live", places)
	}
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for next.writer() == nil {
		if !pause(t.Context()) {
			t.Fatal("the places stay taken")
		}
	}
}

func TestNothingOfTheEnvironmentIsWrittenButTheLinkersVariables(t *testing.T) {
	const secret = "marker-8c1f"
	l := patchLinksForTest(t, CheckAll)
	l.release()
	work := t.TempDir()
	archive, binary := filepath.Join(work, "main.a"), filepath.Join(work, "x.test")
	if err := errors.Join(os.WriteFile(archive, []byte("archive"), 0o600), os.WriteFile(binary, []byte("binary"), 0o700)); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "API_TOKEN="+secret, "GOPRIVATE="+secret, "GOPROXY=https://user:"+secret+"@host", "PATH=/"+secret, "HOME=/"+secret, "GOAMD64=v1")
	in := linkInput{pkg: "m/a", linker: l.Linker, env: env, files: map[string]string{"main": archive}, settled: compiler{}.settled}
	slot := filepath.Join(l.Dir, "slot")
	if err := os.MkdirAll(slot, 0o750); err != nil {
		t.Fatal(err)
	}
	l.choose(in, slot, slot, "v1", binary, []string{"kind"})
	if err := l.saveLater(in, slot, l.Linker, binary, func(string, []string, map[string]string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	l.Finish(t.TempDir(), func(string) error { return nil })
	if n := len(waiting(l.Dir)); n != 2 {
		t.Fatalf("%d in the queue, want a comparison and a link", n)
	}
	seen := 0
	err := filepath.WalkDir(l.Dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(name)
		if strings.Contains(string(b), secret) {
			t.Errorf("%s holds a value of the environment", name)
		}
		if strings.Contains(string(b), "GOAMD64=v1") {
			seen++
		}
		return err
	})
	if err != nil || seen != 2 {
		t.Errorf("%d files hold the linker's variables, want 2: %v", seen, err)
	}
}

func TestQueuesOfEarlierVersionsAreRemoved(t *testing.T) {
	links := t.TempDir()
	old := []string{filepath.Join(links, oldQueueDir, "0001"), filepath.Join(links, "slot", ".job-1", "job.json"), filepath.Join(links, "saves-x")}
	for _, f := range old {
		if err := errors.Join(os.MkdirAll(filepath.Dir(f), 0o750), os.WriteFile(f, []byte("API_TOKEN=x"), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	l := NewPatchLinks(PatchConfig{Linker: "x", Check: CheckNone, Now: func() time.Time { return time.Unix(1, 0) }})
	l.Open(links)
	l.Finish("", func(string) error { return nil })
	for _, f := range old {
		if there(f) {
			t.Errorf("%s stayed", f)
		}
	}
}

func TestALinkWithOtherSearchPathsIsNotCompared(t *testing.T) {
	links := t.TempDir()
	j := compareForTest(t, links, "p", fakeLinker(t, "echo other > $2\n"), 1)
	w := workerForTest(links, 1<<40)
	w.Env = append(w.Env, "LIBRARY_PATH=/other")
	if err := w.Run(t.Context()); err == nil || !strings.Contains(err.Error(), "search paths") || there(filepath.Join(links, offPrefix+"v1")) || there(j.Known) {
		t.Fatalf("got %v, off %v, known %v", err, there(filepath.Join(links, offPrefix+"v1")), there(j.Known))
	}
}

func TestARunTakesUpWhatAWorkerLeft(t *testing.T) {
	links := t.TempDir()
	compareForTest(t, links, "p", "x", 1)
	started := 0
	run := func() {
		l := NewPatchLinks(PatchConfig{Linker: "x", Check: CheckNone, Now: func() time.Time { return time.Unix(1, 0) }})
		l.Open(links)
		l.Finish("", func(string) error { started++; return nil })
	}
	if run(); started != 1 {
		t.Fatalf("%d workers started for what was left", started)
	}
	unlock, ok := tryLock(filepath.Join(links, workLock), true)
	if !ok {
		t.Fatal("no lock")
	}
	if run(); started != 1 {
		t.Error("a second worker was started beside the first")
	}
	unlock()
}

func TestAWorkerEndsThoughItsQueueCannotBeEmptied(t *testing.T) {
	if os.Getuid() == 0 {
		t.Fatal("this test needs a user whose files can be made read-only")
	}
	links := t.TempDir()
	for i := range 3 {
		compareForTest(t, links, fmt.Sprintf("p%d", i), fakeLinker(t, "echo binary > $2\n"), int64(i))
	}
	dir := filepath.Join(links, queueDir)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(dir, 0o700) }()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if err := workerForTest(links, 1<<40).Run(ctx); err != nil || ctx.Err() != nil {
		t.Fatalf("got %v, %v", err, ctx.Err())
	}
	if n := len(waiting(links)); n != 3 {
		t.Fatalf("%d files in the queue, the test wants them to stay", n)
	}
}

func TestAWorkerEndsWhenItsFolderIsRemoved(t *testing.T) {
	links := filepath.Join(t.TempDir(), "links")
	j := compareForTest(t, links, "p", fakeLinker(t, "echo binary > $2\n"), 1)
	unlock, ok := tryLock(filepath.Join(links, runLock), true)
	if !ok {
		t.Fatal("no lock")
	}
	defer unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- workerForTest(links, 1<<40).Run(ctx) }()
	for !workerRuns(links) && pause(ctx) {
	}
	if err := os.RemoveAll(links); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil || ctx.Err() != nil || there(links) || there(j.Keep) {
		t.Fatalf("got %v, out of time %v, folder there again %v, kept %v", err, ctx.Err(), there(links), there(j.Keep))
	}
}

func TestAWorkerWithoutTimeLeavesTheQueueToTheNext(t *testing.T) {
	links := t.TempDir()
	j := compareForTest(t, links, "p", fakeLinker(t, "echo binary > $2\n"), 1)
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if err := workerForTest(links, 1<<40).Run(ended); err != nil || len(waiting(links)) != 1 || !there(j.Dir) {
		t.Fatalf("got %v, %d in the queue, files %v", err, len(waiting(links)), there(j.Dir))
	}
	if err := workerForTest(links, 1<<40).Run(t.Context()); err != nil || len(waiting(links)) != 0 || !there(j.Keep) {
		t.Fatalf("the next worker: %v, %d in the queue, kept %v", err, len(waiting(links)), there(j.Keep))
	}
}

func firstLinksForTest(t *testing.T, l *PatchLinks, linker string, n int) {
	t.Helper()
	run, binary := filepath.Join(filepath.Dir(l.Dir), "bin", ".tmp-run-1"), ""
	work, lasting := filepath.Join(run, "0", ".native-1", "w"), filepath.Join(filepath.Dir(l.Dir), "obj.a")
	if err := errors.Join(os.MkdirAll(work, 0o750), os.WriteFile(lasting, []byte("archive"), 0o600)); err != nil {
		t.Fatal(err)
	}
	clock := time.Unix(1, 0)
	l.Now = func() time.Time { return clock }
	for i := range n {
		pkg := fmt.Sprintf("m/p%d", i)
		own := filepath.Join(work, strconv.Itoa(i)+".a")
		binary = filepath.Join(work, strconv.Itoa(i)+".test")
		if err := os.WriteFile(own, []byte("main"), 0o600); err != nil {
			t.Fatal(err)
		}
		slot := filepath.Join(l.Dir, "slot"+strconv.Itoa(i))
		if l.edited(slot) {
			t.Fatalf("%s counts as edited before its first link", pkg)
		}
		in := linkInput{pkg: pkg, linker: "stock", env: os.Environ(), files: map[string]string{"main": own, "dep": lasting}, settled: compiler{}.settled}
		if err := l.linkFirst(in, slot, linker, binary, func(string, []string, map[string]string) error {
			clock = clock.Add(time.Duration(n-i) * time.Millisecond)
			return os.WriteFile(binary, []byte("binary\n"), 0o700)
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(run); err != nil {
		t.Fatal(err)
	}
}

func TestALinkThatCannotBeSavedAheadSaysWhy(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	l.Ahead = true
	var said []string
	l.Log = func(_, what string) { said = append(said, what) }
	firstLinksForTest(t, l, "linker", 1)
	if err := os.Remove(filepath.Join(filepath.Dir(l.Dir), "obj.a")); err != nil {
		t.Fatal(err)
	}
	if l.Finish("", func(string) error { return nil }); len(said) != 1 || !strings.Contains(said[0], "link not saved ahead: ") {
		t.Errorf("said %q", said)
	}
	if left, _ := filepath.Glob(filepath.Join(l.Dir, "slot*", savedPrefix+"*")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

func TestARunHoldsTheArchivesOfSoManyFirstLinksOnly(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	l.Ahead = true
	firstLinksForTest(t, l, "linker", aheadHeld+3)
	if held, _ := filepath.Glob(filepath.Join(l.Dir, "slot*", savedPrefix+"*")); len(held) != aheadHeld || len(l.ahead) != aheadHeld {
		t.Errorf("%d links held, %d remembered, want %d", len(held), len(l.ahead), aheadHeld)
	}
}

func TestFirstLinksAreSavedAheadOfTheFirstEdit(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	l.Ahead = true
	l.Recent = func(pkg string) time.Time {
		if pkg == "m/p2" {
			return time.Unix(1000, 0)
		}
		return time.Unix(500, 0)
	}
	order := filepath.Join(t.TempDir(), "order")
	linker := fakeLinker(t, `echo "$2" >> `+order+`; echo state > "$VXSTATE"; echo binary > "$2"`+"\n")
	const n = aheadPerRun + 4
	firstLinksForTest(t, l, linker, n)
	for _, j := range l.ahead {
		if held, _ := filepath.Glob(filepath.Join(j.Dir, "*")); len(held) != 1 {
			t.Fatalf("%s holds %d files during the run, want only the one that goes with the build", j.Package, len(held))
		}
	}
	started := 0
	l.Finish("", func(string) error { started++; return nil })
	if got := len(waiting(l.Dir)); got != aheadPerRun || started != 1 {
		t.Fatalf("%d links to save and %d workers, want %d and 1", got, started, aheadPerRun)
	}
	if err := workerForTest(l.Dir, 1<<40).Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(order)
	if err != nil {
		t.Fatal(err)
	}
	var slots []string
	for line := range strings.Lines(string(b)) {
		slots = append(slots, filepath.Base(filepath.Dir(filepath.Dir(strings.TrimSpace(line)))))
	}
	want := []string{"slot2"}
	for i := n - 1; len(want) < aheadPerRun; i-- {
		want = append(want, "slot"+strconv.Itoa(i))
	}
	if !slices.Equal(slots, want) {
		t.Errorf("made for %v, want %v", slots, want)
	}
	for i := range n {
		slot := filepath.Join(l.Dir, "slot"+strconv.Itoa(i))
		kept := slices.Contains(want, filepath.Base(slot))
		left, _ := filepath.Glob(filepath.Join(slot, savedPrefix+"*"))
		if there(filepath.Join(slot, "current")) != kept || len(left) > 0 != kept {
			t.Errorf("package %d: saved %v, want %v, left %v", i, !kept, kept, left)
		}
	}
}

func TestLinksAreSavedAheadOnlyWhereItPays(t *testing.T) {
	for name, c := range map[string]struct {
		ahead, known, seen bool
		taken              int64
		want               int
	}{
		"asked for":                   {ahead: true, want: 2},
		"not asked for":               {want: 0},
		"no edit seen":                {known: true, want: 0},
		"an edit seen":                {known: true, seen: true, want: 2},
		"an edit seen, not asked for": {seen: true, want: 0},
		"the share is full":           {ahead: true, taken: savedBytes, want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			l := patchLinksForTest(t, CheckNone)
			l.Ahead, l.Edited = c.ahead, c.known
			if c.seen && (l.edited(filepath.Join(l.Dir, "other")) || !l.edited(filepath.Join(l.Dir, "other"))) {
				t.Fatal("the second link of a package does not count as one after an edit")
			}
			if err := os.WriteFile(filepath.Join(l.Dir, sizeFile), fmt.Appendf(nil, "%d %d", c.taken, c.taken), 0o600); err != nil {
				t.Fatal(err)
			}
			firstLinksForTest(t, l, "linker", 2)
			l.Finish("", func(string) error { return nil })
			if got := len(waiting(l.Dir)); got != c.want {
				t.Errorf("%d links to save, want %d", got, c.want)
			}
			if left, _ := filepath.Glob(filepath.Join(l.Dir, "slot*", savedPrefix+"*")); len(left) != c.want {
				t.Errorf("left %v", left)
			}
		})
	}
}

func TestGosCacheOutlivesTheBuild(t *testing.T) {
	for links, want := range map[string]string{"/c/gocache/vxtest/links": "/c/gocache/", "/c/vxt/links": "/c/vxt/"} {
		if got := (&PatchLinks{Dir: links}).caches(); got != want {
			t.Errorf("%s: %s, want %s", links, got, want)
		}
	}
}

func TestAFullShareIsCountedAnewWhenThatMayHelp(t *testing.T) {
	for name, c := range map[string]struct {
		age    time.Duration
		record string
		again  bool
	}{
		"counted long ago":       {2 * savedIdle, fmt.Sprintf("%d 0\n", savedBytes), true},
		"counted just now":       {time.Minute, fmt.Sprintf("%d 0\n", savedBytes), false},
		"announced by lost runs": {time.Minute, fmt.Sprintf("0 0\n%d\n", savedBytes), true},
		"full of unused links":   {time.Minute, fmt.Sprintf("%d 5\n", savedBytes), true},
		"torn":                   {time.Minute, "12", true},
		"without a record":       {time.Minute, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			links, now := t.TempDir(), time.Unix(1<<33, 0)
			file, when := filepath.Join(links, sizeFile), now.Add(-c.age)
			if err := errors.Join(os.WriteFile(file, []byte(c.record), 0o600), os.Chtimes(file, when, when)); err != nil {
				t.Fatal(err)
			}
			if c.record == "" {
				if err := errors.Join(os.Remove(file), os.Mkdir(filepath.Join(links, "slot"), 0o750)); err != nil {
					t.Fatal(err)
				}
			}
			open := func() *PatchLinks {
				l := NewPatchLinks(PatchConfig{Linker: "x", Check: CheckNone, Now: func() time.Time { return now }})
				l.Open(links)
				return l
			}
			l, started := open(), false
			if l.plan(1) {
				t.Fatal("saves into a full share")
			}
			l.Finish("", func(string) error { started = true; return nil })
			if started != c.again {
				t.Fatalf("a worker was started: %v, want %v", started, c.again)
			}
			if !started {
				return
			}
			w := workerForTest(links, 1<<40)
			w.Now = func() time.Time { return now }
			if err := w.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			if next := open(); !next.plan(1) {
				t.Error("the share still counts as full")
			}
		})
	}
}

func bytesBelow(t *testing.T, dir string) int64 {
	t.Helper()
	total, seen := int64(0), map[string]bool{}
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || strings.HasPrefix(d.Name(), sizeFile) {
			return err
		}
		fi, err := d.Info()
		if err == nil && !seen[inode(fi)] {
			seen[inode(fi)] = true
			total += fi.Size()
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return total
}

func TestTwoRunsAndAKilledOneStayWithinOneBound(t *testing.T) {
	const limit, binary = 8 << 20, 100 << 10
	first := patchLinksForTest(t, CheckNone)
	first.share.limit = limit
	second := patchLinksForTest(t, CheckNone)
	second.Open(first.Dir)
	second.share.limit = limit
	fill := func(l *PatchLinks, run int) error {
		for i := range 60 {
			pkg := fmt.Sprintf("m/%d-%d", run, i)
			if l.plan(binary) {
				dir := filepath.Join(l.Dir, fmt.Sprintf("slot-%d-%d", run, i), savedPrefix+"1")
				if err := errors.Join(os.MkdirAll(dir, 0o750), os.WriteFile(filepath.Join(dir, "state"), make([]byte, stateShare*binary), 0o600)); err != nil {
					return err
				}
			}
			l.mark(pkg, "v1")
			if dir, keep := l.BinaryDir(pkg, "", binary); keep {
				dir = filepath.Join(dir, fmt.Sprintf("%d-%d", run, i))
				if err := errors.Join(os.MkdirAll(dir, 0o750), os.WriteFile(filepath.Join(dir, "key"), make([]byte, binary), 0o600)); err != nil {
					return err
				}
			}
			if err := l.ResultsOf(pkg, cache.Dir(t.TempDir())).Put(cache.Key{byte(run), byte(i)}, make([]byte, 1000)); err != nil {
				return err
			}
		}
		return nil
	}
	errs := make(chan error, 2)
	go func() { errs <- fill(first, 1) }()
	go func() { errs <- fill(second, 2) }()
	if err := errors.Join(<-errs, <-errs); err != nil {
		t.Fatal(err)
	}
	took, says := bytesBelow(t, first.Dir), SavedLinkBytes(first.Dir)
	if took > limit || took < limit/2 || says < took || says > limit {
		t.Fatalf("the folder takes %d bytes and says %d, with a limit of %d", took, says, limit)
	}
	if !first.refused || !second.refused {
		t.Fatal("a run was refused nothing: the test stores too little")
	}
	first.release()
	worker := workerForTest(first.Dir, 1<<40)
	worker.Share, worker.Now = limit, time.Now
	if err := worker.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := SavedLinkBytes(first.Dir); got < says {
		t.Fatalf("a count beside a run forgets what it announced: %d bytes, before %d", got, says)
	}
	started := false
	second.Finish("", func(string) error { started = true; return nil })
	if !started {
		t.Fatal("nobody counts a full folder")
	}
	worker.Now = func() time.Time { return time.Now().Add(2 * leftoverAge) }
	if err := worker.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if took, says := bytesBelow(t, first.Dir), SavedLinkBytes(first.Dir); took > limit/4*3 || says != took {
		t.Errorf("after a count the folder takes %d bytes and says %d", took, says)
	}
}

func TestTheFirstLinkAfterAnEditIsSavedAtOnce(t *testing.T) {
	for name, c := range map[string]struct {
		built, edits bool
		packages     int
		want         int
	}{
		"a binary is kept":        {true, true, 1, 1},
		"never built":             {false, true, 1, 0},
		"where nobody edits":      {true, false, 1, 0},
		"everything linked again": {true, true, statesAtOnce + 3, statesAtOnce},
	} {
		t.Run(name, func(t *testing.T) {
			l := patchLinksForTest(t, CheckNone)
			l.Linker = fakeLinker(t, `echo state > "$VXSTATE"; echo binary > "$2"`+"\n")
			l.Edited, l.Built = c.edits, func(string) bool { return c.built }
			work := t.TempDir()
			archive := filepath.Join(work, "main.a")
			stock := filepath.Join(work, "stock")
			if err := errors.Join(os.WriteFile(archive, []byte("archive"), 0o600), os.WriteFile(stock, nil, 0o700)); err != nil {
				t.Fatal(err)
			}
			for i := range c.packages {
				binary := filepath.Join(work, strconv.Itoa(i)+".test")
				in := linkInput{pkg: fmt.Sprintf("m/p%d", i), linker: stock, env: os.Environ(), files: map[string]string{"main": archive}, settled: compiler{}.settled}
				if err := l.link(t.Context(), in, binary, func(string, []string, map[string]string) error {
					return os.WriteFile(binary, []byte("binary\n"), 0o700)
				}); err != nil {
					t.Fatal(err)
				}
			}
			if len(l.saves) != c.want {
				t.Errorf("%d links are saved, want %d", len(l.saves), c.want)
			}
		})
	}
}

func TestNoLinkIsSavedWithLittleMemory(t *testing.T) {
	for name, c := range map[string]struct {
		free  int64
		known bool
		saves int
	}{"enough": {linkNeed(unknownBinary) + linkReserve, true, 1}, "too little": {linkNeed(unknownBinary) + linkReserve - 1, true, 0}, "not known": {0, false, 1}} {
		t.Run(name, func(t *testing.T) {
			l := patchLinksForTest(t, CheckNone)
			l.Free = func() (int64, bool) { return c.free, c.known }
			work := t.TempDir()
			archive, binary, slot := filepath.Join(work, "main.a"), filepath.Join(work, "x.test"), filepath.Join(l.Dir, "slot")
			if err := errors.Join(os.WriteFile(archive, []byte("archive"), 0o600), os.MkdirAll(slot, 0o750)); err != nil {
				t.Fatal(err)
			}
			var used []string
			in := linkInput{pkg: "m/a", linker: "stock", env: os.Environ(), files: map[string]string{"main": archive}, settled: compiler{}.settled}
			if err := l.save(t.Context(), in, slot, "own", "v1", binary, func(linker string, _ []string, _ map[string]string) error {
				used = append(used, linker)
				return os.WriteFile(binary, []byte("binary"), 0o700)
			}); err != nil {
				t.Fatal(err)
			}
			want := "stock"
			if c.saves > 0 {
				want = "own"
			}
			if len(l.saves) != c.saves || len(used) != 1 || used[0] != want {
				t.Errorf("%d links saved, want %d; linked by %v, want %s", len(l.saves), c.saves, used, want)
			}
			if left, _ := filepath.Glob(filepath.Join(slot, savedPrefix+"*")); len(left) != c.saves {
				t.Errorf("left %v", left)
			}
		})
	}
}

func TestLinkersThatStartTogetherShareTheFreeMemory(t *testing.T) {
	l := patchLinksForTest(t, CheckNone)
	need := linkNeed(unknownBinary)
	l.Free = func() (int64, bool) { return linkReserve + 2*need, true }
	got := make(chan *savingLinker, statesAtOnce)
	for range statesAtOnce {
		go func() {
			s, _ := l.memoryFor(need)
			got <- s
		}()
	}
	var saving []*savingLinker
	for range statesAtOnce {
		if s := <-got; s != nil {
			saving = append(saving, s)
		}
	}
	if len(saving) != 2 || l.noMemory != statesAtOnce-2 {
		t.Fatalf("%d linkers got memory and %d did not, with room for two of %d", len(saving), l.noMemory, statesAtOnce)
	}
	lock := filepath.Join(t.TempDir(), linkerLock)
	alive, ok := lockedFile(lock, true)
	if !ok {
		t.Fatal("no lock")
	}
	l.linkerIn(saving[0], lock)
	if _, ok := l.memoryFor(need); ok {
		t.Fatal("the memory of a linker that still writes its state was given away")
	}
	if err := alive.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := l.memoryFor(need); !ok {
		t.Fatal("a linker that has ended still needs memory")
	}
	l.linkerIn(saving[1], "")
	if _, ok := l.memoryFor(need); !ok {
		t.Fatal("a linker that failed still needs memory")
	}
	var said []string
	l.Log = func(_, what string) { said = append(said, what) }
	if l.Finish("", func(string) error { return nil }); !slices.Contains(said, fmt.Sprintf("%d links not saved for want of memory", statesAtOnce-1)) {
		t.Errorf("the run says %q", said)
	}
}
