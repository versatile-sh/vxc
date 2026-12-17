package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/build"
)

const binPkg = "example.com/m/pkg"

func linkFake(t *testing.T, b binaries, k cache.Key, body string) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "pkg.test")
	if err := os.WriteFile(bin, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := b.keep(nil, binPkg, k, bin, false); err != nil {
		t.Fatal(err)
	}
}

func taken(t *testing.T, b binaries, k cache.Key) bool {
	t.Helper()
	return b.take(binPkg, k, filepath.Join(t.TempDir(), "run", "pkg.test"))
}

func age(t *testing.T, b binaries, k cache.Key, ago time.Duration) {
	t.Helper()
	at := time.Now().Add(-ago)
	if err := os.Chtimes(filepath.Join(b.dir(binPkg), k.String()), at, at); err != nil {
		t.Fatal(err)
	}
}

func TestKeptBinarySurvivesSwitchBack(t *testing.T) {
	b := binaries(t.TempDir())
	a, other := cache.Key{1}, cache.Key{2}
	linkFake(t, b, a, "version A")
	if !taken(t, b, a) {
		t.Fatal("A must be kept after it is linked")
	}
	linkFake(t, b, other, "version B")
	if !taken(t, b, other) {
		t.Fatal("B must be kept after it is linked")
	}
	if !taken(t, b, a) {
		t.Fatal("switching back to A must reuse its kept binary, not link it again")
	}
}

func TestKeptBinariesEvictLeastRecentlyUsed(t *testing.T) {
	b := binaries(t.TempDir())
	keys := make([]cache.Key, keptVersions)
	for i := range keys {
		keys[i] = cache.Key{byte(i + 1)}
		linkFake(t, b, keys[i], "version "+strconv.Itoa(i))
		age(t, b, keys[i], time.Duration(keptVersions-i)*time.Hour)
	}
	if !taken(t, b, keys[0]) {
		t.Fatal("the oldest kept version must still be there before the bound is reached")
	}
	linkFake(t, b, cache.Key{0xff}, "newest")
	if taken(t, b, keys[1]) {
		t.Fatalf("past %d versions, the least recently used one must be evicted", keptVersions)
	}
	for _, k := range []cache.Key{keys[0], keys[2], keys[3], {0xff}} {
		if !taken(t, b, k) {
			t.Fatalf("version %x was used more recently and must be kept", k[0])
		}
	}
}

func TestKeptBinariesTrimToByteCap(t *testing.T) {
	b := binaries(t.TempDir())
	old, recent, newest := cache.Key{1}, cache.Key{2}, cache.Key{3}
	linkFake(t, b, old, "0123456789")
	age(t, b, old, 3*time.Hour)
	linkFake(t, b, recent, "0123456789")
	age(t, b, recent, 2*time.Hour)
	linkFake(t, b, newest, "0123456789")
	b.trim(20, 20)
	if taken(t, b, old) {
		t.Fatal("over the byte cap, the least recently used version must be evicted")
	}
	if !taken(t, b, recent) || !taken(t, b, newest) {
		t.Fatal("trimming must stop once the store fits the cap")
	}
	age(t, b, recent, 2*time.Hour)
	b.trim(0, 0)
	if n := len(versions(b.dir(binPkg), "")); n != 1 {
		t.Fatalf("a zero cap must leave a version used within the hour, %d left", n)
	}
	age(t, b, newest, 2*time.Hour)
	b.trim(0, 0)
	if n := len(versions(b.dir(binPkg), "")); n != 0 {
		t.Fatalf("over the cap, the last version of a package goes too once it is idle, %d left", n)
	}
}

func TestEvictedVersionDropsItsInertMark(t *testing.T) {
	b := binaries(t.TempDir())
	first := cache.Key{1}
	bin := filepath.Join(t.TempDir(), "pkg.test")
	if err := os.WriteFile(bin, []byte("first"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := b.keep(nil, binPkg, first, bin, true); err != nil {
		t.Fatal(err)
	}
	if !b.inert(binPkg, first) {
		t.Fatal("a kept inert binary must carry its mark")
	}
	age(t, b, first, time.Hour)
	for i := 0; i < keptVersions; i++ {
		linkFake(t, b, cache.Key{byte(0x10 + i)}, "later "+strconv.Itoa(i))
	}
	if b.inert(binPkg, first) {
		t.Fatal("an evicted version must not leave its inert mark behind")
	}
}

func TestTrimIgnoresInertMarksAndDotEntries(t *testing.T) {
	b := binaries(t.TempDir())
	old, newest := cache.Key{1}, cache.Key{2}
	linkFake(t, b, old, "0123456789")
	age(t, b, old, 2*time.Hour)
	linkFake(t, b, newest, "0123456789")
	dir := b.dir(binPkg)
	mark := filepath.Join(dir, newest.String()+inertSuffix)
	hidden := filepath.Join(dir, ".tmp-leftover")
	for _, p := range []string{mark, hidden} {
		if err := os.WriteFile(p, []byte("0123456789"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	scratch := filepath.Join(string(b), ".tmp-run-1")
	if err := os.MkdirAll(scratch, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "pkg.test"), []byte("0123456789"), 0o700); err != nil {
		t.Fatal(err)
	}
	b.trim(10, 10)
	if taken(t, b, old) {
		t.Fatal("marks and dot entries must not count towards the cap, so the older binary alone must go")
	}
	if !taken(t, b, newest) {
		t.Fatal("the latest binary must stay")
	}
	for _, p := range []string{mark, hidden, filepath.Join(scratch, "pkg.test")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("trim must leave %s alone: %v", filepath.Base(p), err)
		}
	}
}

func TestTouchRefreshesTheModTimeAndToleratesAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kept")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	touch(path)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().After(past.Add(time.Minute)) {
		t.Fatalf("touch left the mod time at %v", info.ModTime())
	}
	gone := filepath.Join(t.TempDir(), "gone")
	touch(gone)
	if _, err := os.Stat(gone); err == nil {
		t.Fatal("touch must never create the file")
	}
}

func TestTakeRefreshesTheModTimeOfTheKeptBinary(t *testing.T) {
	b := binaries(t.TempDir())
	k := cache.Key{7}
	linkFake(t, b, k, "bin")
	age(t, b, k, 5*time.Hour)
	if !taken(t, b, k) {
		t.Fatal("kept binary must be taken")
	}
	info, err := os.Stat(filepath.Join(b.dir(binPkg), k.String()))
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(info.ModTime()) > time.Hour {
		t.Fatalf("take must refresh the mod time, got %v", info.ModTime())
	}
}

func TestDropNeverRemovesOutsideTheCacheDir(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "bin")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(base, "victim")
	inner := filepath.Join(dir, "kept")
	for _, p := range []string{victim, victim + inertSuffix, inner, inner + inertSuffix} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	drop(dir, "../victim")
	for _, p := range []string{victim, victim + inertSuffix} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("drop removed %s outside the cache dir: %v", p, err)
		}
	}
	drop(dir, "kept")
	for _, p := range []string{inner, inner + inertSuffix} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("drop kept %s: %v", p, err)
		}
	}
}

func TestTheByteCapCoversTheWholeSharedDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vxtest")
	b := binaries(filepath.Join(root, "bin"))
	old, newest := cache.Key{1}, cache.Key{2}
	linkFake(t, b, old, "0123456789")
	age(t, b, old, 2*time.Hour)
	linkFake(t, b, newest, "0123456789")
	if err := os.MkdirAll(filepath.Join(root, "obj", "slot"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "obj", "slot", "x.a"), []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.trim(25, 25)
	if taken(t, b, old) {
		t.Fatal("the objects next to the binaries count against the cap: the old version must go")
	}
	if !taken(t, b, newest) {
		t.Fatal("the newest version must stay")
	}
}

func TestOverCapObjectsAndVetFactsAreEvictedOldestFirst(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vxtest")
	b := binaries(filepath.Join(root, "bin"))
	if err := os.MkdirAll(string(b), 0o750); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	files := map[string]time.Duration{
		filepath.Join(root, "obj", "slot", "old.a"):    3 * time.Hour,
		filepath.Join(root, "vet", "older.vetx"):       4 * time.Hour,
		filepath.Join(root, "obj", "slot", "recent.a"): time.Hour,
		filepath.Join(root, "vet", "recent.vetx"):      time.Minute,
	}
	for p, ago := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("0123456789"), 0o600); err != nil {
			t.Fatal(err)
		}
		at := now.Add(-ago)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	b.trim(20, 20)
	for p, ago := range files {
		_, err := os.Stat(p)
		gone := err != nil
		if want := ago >= 3*time.Hour; gone != want {
			t.Errorf("%s: gone = %v, want %v", filepath.Base(p), gone, want)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(root, "vet"))
	for _, e := range entries {
		if e.Name()[0] == '.' {
			t.Errorf("an eviction left %s behind", e.Name())
		}
	}
}

func TestNothingUsedWithinTheLastHourIsEvictedEvenOverTheCap(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vxtest")
	b := binaries(filepath.Join(root, "bin"))
	first, second := cache.Key{1}, cache.Key{2}
	linkFake(t, b, first, "0123456789")
	age(t, b, first, 30*time.Minute)
	linkFake(t, b, second, "0123456789")
	vet := filepath.Join(root, "vet", "fact.vetx")
	if err := os.MkdirAll(filepath.Dir(vet), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vet, []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-59 * time.Minute)
	if err := os.Chtimes(vet, at, at); err != nil {
		t.Fatal(err)
	}
	b.trim(0, 0)
	if !taken(t, b, first) || !taken(t, b, second) {
		t.Fatal("a binary used within the hour must survive a cap of zero")
	}
	if _, err := os.Stat(vet); err != nil {
		t.Fatal("a vet fact used within the hour must survive a cap of zero")
	}
}

func TestTheByteCapCoversTheRememberedStandardArchivesAndEvictsASetWhole(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vxtest")
	b := binaries(filepath.Join(root, "bin"))
	kept := cache.Key{1}
	linkFake(t, b, kept, "0123456789")
	set := func(name string, idle time.Duration) string {
		t.Helper()
		dir := filepath.Join(root, "obj", "std", name)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"0.a", "1.a", "archives.json"} {
			path := filepath.Join(dir, f)
			if err := os.WriteFile(path, []byte("0123456789"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(path, time.Now(), time.Now().Add(-idle)); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	idle, used := set("idle", 3*time.Hour), set("used", time.Minute)
	b.trim(70, 70)
	if _, err := os.Stat(idle); err != nil {
		t.Fatalf("70 bytes fit the cap: %v", err)
	}
	b.trim(69, 69)
	if _, err := os.Stat(idle); err == nil {
		t.Fatal("the sets count against the cap: the idle one must go")
	}
	b.trim(0, 0)
	if left, err := os.ReadDir(used); err != nil || len(left) != 3 {
		t.Fatalf("a set used within the hour must stay whole, got %d files, %v", len(left), err)
	}
	if left, err := os.ReadDir(filepath.Dir(used)); err != nil || len(left) != 1 {
		t.Fatalf("the evicted set left something behind: %v, %v", left, err)
	}
}

func TestTheLimitHoldsOverManyRunsThoughFewOfThemWalkTheCache(t *testing.T) {
	const limit, binary = 8 << 30, 100 << 20
	b := binaries(t.TempDir())
	mark, walks, last := filepath.Join(string(b), trimMark), 0, ""
	for run := range 300 {
		bin := filepath.Join(t.TempDir(), "pkg.test")
		if err := os.WriteFile(bin, nil, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(bin, binary); err != nil {
			t.Fatal(err)
		}
		pkg, k := binPkg+strconv.Itoa(run%40), cache.Key{byte(run), byte(run >> 8)}
		if err := b.keep(b.room(limit), pkg, k, bin, false); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-5*time.Hour + time.Duration(run)*time.Second)
		if err := os.Chtimes(filepath.Join(b.dir(pkg), k.String()), old, old); err != nil {
			t.Fatal(err)
		}
		b.trimNow(limit)
		raw, err := os.ReadFile(mark)
		if err != nil {
			t.Fatal(err)
		}
		if head, _, _ := strings.Cut(string(raw), "\n"); strings.Count(string(raw), "\n") == 1 {
			walks, last = walks+1, head
		}
		total := int64(0)
		entries, err := filepath.Glob(filepath.Join(string(b), "*", strings.Repeat("?", 64)))
		if err != nil {
			t.Fatal(err)
		}
		for range entries {
			total += binary
		}
		if total > limit+binary {
			t.Fatalf("run %d: %d bytes kept, the limit is %d: %s", run, total, int64(limit), last)
		}
	}
	if walks < 2 || walks > 100 {
		t.Fatalf("%d of 300 runs walked the cache, want a few", walks)
	}
}

func TestAWalkIsDueWhenTheRecordIsOldUnreadableOrNearTheLimit(t *testing.T) {
	now := time.Now().Unix()
	for name, c := range map[string]struct {
		record string
		added  int64
		walks  bool
	}{
		"room left":                           {fmt.Sprintf("%d 10\n5\n5\n", now), 10, false},
		"no record":                           {"", 0, true},
		"runs since may have filled it":       {fmt.Sprintf("%d 10\n50\n", now), 41, true},
		"a day old":                           {fmt.Sprintf("%d 10\n", now-25*3600), 0, true},
		"from the future":                     {fmt.Sprintf("%d 10\n", now+7200), 0, true},
		"so long that reading it costs":       {fmt.Sprintf("%d 10\n", now) + strings.Repeat("0\n", walkLines), 0, true},
		"cut short":                           {fmt.Sprintf("%d 10\n5\nx\n", now), 0, true},
		"full of entries in use, just now":    {fmt.Sprintf("%d 200\n", now), 10, false},
		"full of entries in use, a while ago": {fmt.Sprintf("%d 200\n", now-700), 10, true},
	} {
		t.Run(name, func(t *testing.T) {
			b := binaries(t.TempDir())
			mark := filepath.Join(string(b), trimMark)
			if c.record != "" {
				if err := os.WriteFile(mark, []byte(c.record), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if c.added > 0 {
				b.note(strconv.FormatInt(c.added, 10))
			}
			b.trimNow(100)
			raw, err := os.ReadFile(mark)
			if err != nil {
				t.Fatal(err)
			}
			if walked := strings.Count(string(raw), "\n") == 1 && strings.HasSuffix(string(raw), " 0\n"); walked != c.walks {
				t.Fatalf("walked %v, want %v, the record is %q", walked, c.walks, raw)
			}
		})
	}
}

func TestAFileWithSeveralNamesCountsOnceAndFreesItsBytesWithTheLast(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vxtest")
	b := binaries(filepath.Join(root, "bin"))
	linkFake(t, b, cache.Key{1}, "0123456789")
	slot := filepath.Join(root, "obj", "slot")
	if err := os.MkdirAll(slot, 0o750); err != nil {
		t.Fatal(err)
	}
	put := func(name, from string, idle time.Duration) string {
		t.Helper()
		path := filepath.Join(slot, name)
		err := os.WriteFile(path, []byte("0123456789"), 0o600)
		if from != "" {
			err = errors.Join(os.Remove(path), os.Link(from, path))
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, time.Now(), time.Now().Add(-idle)); err != nil {
			t.Fatal(err)
		}
		return path
	}
	shared := put("a.a", "", 4*time.Hour)
	also := put("b.a", shared, 4*time.Hour)
	single := put("c.a", "", 3*time.Hour)
	if total, err := b.trim(30, 30); err != nil || total != 30 || !fileExists(shared) || !fileExists(also) {
		t.Fatalf("%d bytes in three files, want 30 and nothing evicted: %v", total, err)
	}
	if total, err := b.trim(29, 20); err != nil || total != 20 || fileExists(shared) || fileExists(also) || !fileExists(single) {
		t.Fatalf("%d bytes stay, want 20: both names of the oldest file go before its bytes are free: %v", total, err)
	}
}

func TestWhatOtherRunsNotedDuringAWalkStaysInTheNewRecord(t *testing.T) {
	b := binaries(t.TempDir())
	mark := filepath.Join(string(b), trimMark)
	if err := os.WriteFile(mark, []byte("1 2\n3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, ok := readWalk(mark)
	if !ok || before.lines != 2 {
		t.Fatalf("record %+v %v", before, ok)
	}
	b.room(keptBytes).add(5 << 20)
	if err := appendLine(mark, "7"); err != nil {
		t.Fatal(err)
	}
	b.walked(mark, before, 100)
	after, ok := readWalk(mark)
	if !ok || after.found != 100 || after.since != 5<<20+7 || time.Since(after.at) > time.Minute {
		t.Fatalf("record %+v %v, want what was noted during the walk", after, ok)
	}
}

func TestTheCacheStaysBoundedThroughKilledRunsRunsAtOnceAndDeletedFiles(t *testing.T) {
	const limit, binary = 4 << 30, 40 << 20
	b := binaries(t.TempDir())
	add := func(run int) {
		t.Helper()
		bin := filepath.Join(t.TempDir(), "pkg.test")
		if err := os.WriteFile(bin, nil, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(bin, binary); err != nil {
			t.Fatal(err)
		}
		pkg, k := binPkg+strconv.Itoa(run%60), cache.Key{byte(run), byte(run >> 8)}
		if err := b.keep(b.room(limit), pkg, k, bin, false); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-5*time.Hour + time.Duration(run)*time.Second)
		if err := os.Chtimes(filepath.Join(b.dir(pkg), k.String()), old, old); err != nil {
			t.Fatal(err)
		}
	}
	highest := int64(0)
	for run := 0; run < 400; run += 2 {
		add(run)
		if run%6 == 0 {
			continue
		}
		add(run + 1)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { b.trimNow(limit) })
		}
		wg.Wait()
		switch run % 50 {
		case 10:
			if err := os.RemoveAll(b.dir(binPkg + "3")); err != nil {
				t.Fatal(err)
			}
		case 20:
			if err := os.Remove(filepath.Join(string(b), trimMark)); err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
		}
		entries, err := filepath.Glob(filepath.Join(string(b), "*", strings.Repeat("?", 64)))
		if err != nil {
			t.Fatal(err)
		}
		total := int64(len(entries)) * binary
		if highest = max(highest, total); total > limit+4*binary {
			t.Fatalf("after run %d the cache holds %d bytes, the limit is %d", run, total, int64(limit))
		}
	}
	if highest < limit*9/10 {
		t.Fatalf("the cache never held more than %d bytes, so the limit was not tried", highest)
	}
}

type fakeRuns struct {
	t     *testing.T
	b     binaries
	limit int64
	bytes int64
	count int
}

func (f *fakeRuns) run(packages int, age time.Duration) (walked bool) {
	f.t.Helper()
	r := f.b.room(f.limit)
	f.count++
	for i := range packages {
		bin := filepath.Join(f.t.TempDir(), "pkg.test")
		if err := os.WriteFile(bin, nil, 0o700); err != nil {
			f.t.Fatal(err)
		}
		if err := os.Truncate(bin, f.bytes); err != nil {
			f.t.Fatal(err)
		}
		pkg, k := binPkg+strconv.Itoa(i), cache.Key{byte(f.count), byte(f.count >> 8), byte(i)}
		walked = f.walks(func() {
			if err := f.b.keep(r, pkg, k, bin, false); err != nil {
				f.t.Fatal(err)
			}
		}) || walked
		used := time.Now().Add(-age + time.Duration(f.count)*time.Second)
		if err := os.Chtimes(filepath.Join(f.b.dir(pkg), k.String()), used, used); err != nil && !errors.Is(err, os.ErrNotExist) {
			f.t.Fatal(err)
		}
	}
	return walked
}

func (f *fakeRuns) walks(do func()) bool {
	f.t.Helper()
	before, err := os.Stat(f.b.mark())
	do()
	after, aerr := os.Stat(f.b.mark())
	return aerr == nil && (err != nil || !os.SameFile(before, after))
}

func (f *fakeRuns) held() int64 {
	f.t.Helper()
	entries, err := filepath.Glob(filepath.Join(string(f.b), "*", strings.Repeat("?", 64)))
	if err != nil {
		f.t.Fatal(err)
	}
	return int64(len(entries)) * f.bytes
}

func TestKilledRunsLeaveAtMostTheLimitAndWhatOneOfThemAdds(t *testing.T) {
	const packages = 30
	f := &fakeRuns{t: t, b: binaries(t.TempDir()), limit: 4 << 30, bytes: 100 << 20}
	f.b.trimNow(f.limit)
	highest, walks := int64(0), 0
	for range 6 {
		if f.run(packages, 20*time.Hour) {
			walks++
		}
		highest = max(highest, f.held())
	}
	if highest <= f.limit || highest > f.limit+packages*f.bytes {
		t.Fatalf("killed runs left up to %d bytes, want more than the limit %d, or the test proves nothing, and at most one run more", highest, f.limit)
	}
	if walks == 0 || walks > 4 {
		t.Fatalf("%d of 6 starts after killed runs walked, want those that found the limit passed", walks)
	}
}

func TestACacheFullOfFreshEntriesIsNotWalkedInFrontOfEveryRun(t *testing.T) {
	const packages = 60
	f := &fakeRuns{t: t, b: binaries(t.TempDir()), limit: 4 << 30, bytes: 100 << 20}
	f.b.trimNow(f.limit)
	starts, ends := 0, 0
	for range 20 {
		if f.run(1, 0) {
			starts++
		}
		if f.walks(func() { f.b.trimNow(f.limit) }) {
			ends++
		}
	}
	f.run(packages, 0)
	f.b.trimNow(f.limit)
	if f.held() <= f.limit {
		t.Fatalf("%d bytes of fresh entries, want more than the limit %d", f.held(), f.limit)
	}
	for range 20 {
		if f.run(1, 0) {
			starts++
		}
		if f.walks(func() { f.b.trimNow(f.limit) }) {
			ends++
		}
	}
	if starts != 0 || ends > 2 {
		t.Fatalf("40 runs that ended walked %d times at the start and %d times at the end, want never and at most twice", starts, ends)
	}
	w, ok := readWalk(f.b.mark())
	if !ok {
		t.Fatal("no record")
	}
	past := fmt.Sprintf("%d %d\n", time.Now().Add(-walkFull).Unix(), w.found)
	if err := os.WriteFile(f.b.mark(), []byte(past), 0o600); err != nil {
		t.Fatal(err)
	}
	if !f.run(1, 0) {
		t.Fatal("the start after killed runs must walk a full cache again after a while")
	}
	f.b.trimNow(f.limit)
	if f.run(1, 0) {
		t.Fatal("a start after a run that ended walked")
	}
}

type bigProject struct {
	t     *testing.T
	b     binaries
	limit int64
	count int
}

func (p *bigProject) store(r *room, files int, size int64) {
	p.t.Helper()
	for range files {
		p.count++
		file := filepath.Join(filepath.Dir(string(p.b)), "obj", "slot", strconv.Itoa(p.count)+".a")
		r.add(size)
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			p.t.Fatal(err)
		}
		if err := os.Truncate(file, size); err != nil {
			p.t.Fatal(err)
		}
		used := time.Now().Add(-5*time.Hour + time.Duration(p.count)*time.Second)
		if err := os.Chtimes(file, used, used); err != nil {
			p.t.Fatal(err)
		}
	}
}

func (p *bigProject) held() int64 {
	p.t.Helper()
	files, err := filepath.Glob(filepath.Join(filepath.Dir(string(p.b)), "obj", "slot", "*.a"))
	if err != nil {
		p.t.Fatal(err)
	}
	total := int64(0)
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			p.t.Fatal(err)
		}
		total += info.Size()
	}
	return total
}

func newBigProject(t *testing.T) *bigProject {
	t.Helper()
	root := filepath.Join(t.TempDir(), "vxtest")
	for _, d := range []string{"bin", filepath.Join("obj", "slot")} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	p := &bigProject{t: t, b: binaries(filepath.Join(root, "bin")), limit: 4 << 30}
	p.b.trimNow(p.limit)
	return p
}

func TestTheArchivesOfALargeProjectStayWithinTheLimitAndOneRun(t *testing.T) {
	const first, edit = 1950 << 20, 160 << 20
	for name, killed := range map[string]bool{"every run ends": false, "every run is killed": true} {
		t.Run(name, func(t *testing.T) {
			p := newBigProject(t)
			highest, walks, f := int64(0), 0, &fakeRuns{t: t, b: p.b}
			for run := range 80 {
				r := p.b.room(p.limit)
				if f.walks(func() {
					if run == 0 {
						p.store(r, 650, first/650)
					} else {
						p.store(r, 40, edit/40)
					}
				}) {
					walks++
				}
				highest = max(highest, p.held())
				if !killed && f.walks(r.end) {
					walks++
				}
			}
			if highest > p.limit+edit || highest < p.limit/2 {
				t.Fatalf("the cache held up to %d bytes, the limit is %d", highest, p.limit)
			}
			if walks < 3 || walks > 25 {
				t.Fatalf("%d walks in 80 runs, want a few", walks)
			}
		})
	}
}

func TestSmallRunsNoteAboutWhatTheyStore(t *testing.T) {
	p := newBigProject(t)
	for range 100 {
		p.store(p.b.room(p.limit), 3, 100<<10)
	}
	if w, ok := readWalk(p.b.mark()); !ok || w.since < p.held() || w.since > 100<<20 {
		t.Fatalf("%d bytes noted for %d stored: %v", w.since, p.held(), ok)
	}
}

func TestACreditIsNotedAgainAfterAWalkOfAnotherRun(t *testing.T) {
	p := newBigProject(t)
	walk := func() {
		t.Helper()
		w, ok := readWalk(p.b.mark())
		if !ok {
			t.Fatal("no record")
		}
		p.b.walk(p.limit, w)
	}
	r := p.b.room(p.limit)
	p.store(r, 1, 100<<10)
	walk()
	before := p.held()
	p.store(r, 1, 100<<10)
	if w, ok := readWalk(p.b.mark()); !ok || w.found+w.since < p.held() || w.found != before {
		t.Fatalf("found %d and noted %d for %d bytes: the credit went with the old record (%v)", w.found, w.since, p.held(), ok)
	}
	walk()
	p.store(r, 1, 100<<10)
	if w, ok := readWalk(p.b.mark()); !ok || w.found+w.since < p.held() {
		t.Fatalf("found %d and noted %d for %d bytes after a second walk (%v)", w.found, w.since, p.held(), ok)
	}
}

func TestKilledRunsWithoutARecordAreWalkedAfterToo(t *testing.T) {
	const edit = 160 << 20
	for name, record := range map[string]string{"none": "", "torn": "17", "not ours": "a line\n5\n"} {
		t.Run(name, func(t *testing.T) {
			p := newBigProject(t)
			if err := os.Remove(p.b.mark()); err != nil {
				t.Fatal(err)
			}
			if record != "" {
				if err := os.WriteFile(p.b.mark(), []byte(record), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			highest := int64(0)
			for range 60 {
				p.store(p.b.room(p.limit), 40, edit/40)
				highest = max(highest, p.held())
			}
			if highest > p.limit+edit || highest < p.limit/2 {
				t.Fatalf("the cache held up to %d bytes, the limit is %d", highest, p.limit)
			}
		})
	}
}

func TestTheRecordOfAnotherWalkStaysWithWhatWasNotedSince(t *testing.T) {
	p := newBigProject(t)
	for range 20 {
		p.store(p.b.room(p.limit), 1, 100<<10)
	}
	slow, ok := readWalk(p.b.mark())
	if !ok {
		t.Fatal("no record")
	}
	counted := p.held()
	p.b.walk(p.limit, slow)
	p.store(p.b.room(p.limit), 3, 10<<20)
	p.b.walked(p.b.mark(), slow, counted)
	if w, ok := readWalk(p.b.mark()); !ok || w.found+w.since < p.held() {
		t.Fatalf("found %d and noted %d for %d bytes: the slower walk dropped what was noted since (%v)", w.found, w.since, p.held(), ok)
	}
	missing := walkRecord{}
	p.b.walked(p.b.mark(), missing, 0)
	if w, ok := readWalk(p.b.mark()); !ok || w.found+w.since < p.held() {
		t.Fatalf("found %d and noted %d for %d bytes: a walk that began without a record replaced one (%v)", w.found, w.since, p.held(), ok)
	}
}

func TestARunThatStoresNothingDoesNotTouchTheRecord(t *testing.T) {
	b := binaries(filepath.Join(t.TempDir(), "vxtest", "bin"))
	b.room(keptBytes).end()
	binaries("").room(keptBytes).end()
	binaries("").room(keptBytes).add(1)
	if _, err := os.Stat(string(b)); !os.IsNotExist(err) {
		t.Fatalf("a run without a store made %s: %v", b, err)
	}
	r := b.room(keptBytes)
	r.add(1)
	r.end()
	if w, ok := readWalk(b.mark()); !ok || w.since < 1 {
		t.Fatalf("the first store of a new cache is not in its record: %+v %v", w, ok)
	}
}

func TestAStoreWithItsOwnRecordTakesItsPartOfTheLimit(t *testing.T) {
	p := newBigProject(t)
	other := int64(0)
	run := func(files int) *room {
		r := p.b.room(p.limit)
		r.elsewhere = func() int64 { return other }
		p.store(r, files, 100<<20)
		return r
	}
	f := &fakeRuns{t: t, b: p.b}
	run(35).end()
	if f.walks(run(1).end) {
		t.Fatal("3.5 GB alone are within the limit of 4 GB: no walk")
	}
	r := run(1)
	other = 1 << 30
	if !f.walks(r.end) || p.held() > p.limit-other {
		t.Fatalf("the other store grew during the run: %d bytes stay beside its %d, the limit is %d", p.held(), other, p.limit)
	}
	if w, ok := readWalk(p.b.mark()); !ok || w.found != p.held() {
		t.Fatalf("the record says %d bytes for %d: what is elsewhere does not belong in it (%v)", w.found, p.held(), ok)
	}
	run(1)
	other = p.limit - p.held() + 50<<20
	if !f.walks(func() { run(1) }) {
		t.Fatal("it grew after the run: the next one must walk before its first store")
	}
}

func TestSavedLinksCountInTheCommonLimit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vxtest")
	b := binaries(filepath.Join(root, "bin"))
	old, newest := cache.Key{1}, cache.Key{2}
	linkFake(t, b, old, "0123456789")
	age(t, b, old, 2*time.Hour)
	linkFake(t, b, newest, "0123456789")
	links := filepath.Join(root, "links")
	r := b.room(30)
	r.used, r.elsewhere = true, func() int64 { return build.SavedLinkBytes(links) }
	if r.end(); len(versions(b.dir(binPkg), "")) != 2 {
		t.Fatal("trimmed below the limit")
	}
	if err := os.MkdirAll(links, 0o750); err != nil {
		t.Fatal(err)
	}
	walked := time.Now().Add(-2 * walkFull).Unix()
	if err := errors.Join(os.WriteFile(filepath.Join(links, "bytes"), []byte("15 0\n"), 0o600), os.WriteFile(b.mark(), fmt.Appendf(nil, "%d 20\n", walked), 0o600)); err != nil {
		t.Fatal(err)
	}
	if r.end(); len(versions(b.dir(binPkg), "")) != 1 {
		t.Fatal("20 bytes of binaries and 15 of saved links pass a limit of 30")
	}
}

func TestOnlyTheNewestUnprovedBinaryOfAPackageIsKept(t *testing.T) {
	links := build.NewPatchLinks(build.PatchConfig{Linker: "x", Now: time.Now, Share: 25})
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("patched linking is for linux/amd64")
	}
	if links == nil {
		t.Fatal("no patched linking here")
	}
	dir := t.TempDir()
	if why := links.Open(dir); why != "" {
		t.Fatal(why)
	}
	links.Took(binPkg, filepath.Join(dir, "unproved", "v1", "bin"))
	b, bin := binaries(t.TempDir()), filepath.Join(t.TempDir(), "x.test")
	if err := os.WriteFile(bin, []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := func(k cache.Key) binaries {
		own := b.forLink(links, binPkg, k, bin)
		if err := own.keep(nil, binPkg, k, bin, false); err != nil {
			t.Fatal(err)
		}
		return own
	}
	store(cache.Key{1})
	own := store(cache.Key{2})
	if vs := versions(own.dir(binPkg), ""); own == b || own == "" || len(vs) != 1 || vs[0].name != (cache.Key{2}).String() {
		t.Fatalf("kept in %q: %v", own, vs)
	}
	if last := store(cache.Key{3}); last != "" {
		t.Fatalf("a third binary of ten bytes was kept in %q with a limit of 25", last)
	}
	if vs := versions(b.dir(binPkg), ""); len(vs) != 0 {
		t.Errorf("unproved binaries among the proven: %v", vs)
	}
	if got := b.forLink(links, "m/stock", cache.Key{4}, bin); got != b {
		t.Errorf("a binary of the toolchain's own linker goes to %q", got)
	}
}

func TestARunOfManyBinariesKeepsOnlyWhatFitsBelowTheLimit(t *testing.T) {
	b := binaries(filepath.Join(t.TempDir(), "vxtest", "bin"))
	r := b.room(4 << 20)
	bin := filepath.Join(t.TempDir(), "pkg.test")
	for i := range 20 {
		if err := os.WriteFile(bin+strconv.Itoa(i), append(make([]byte, 1<<20), byte(i)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := b.keep(r, "example.com/p"+strconv.Itoa(i), cache.Key{byte(i + 1)}, bin+strconv.Itoa(i), false); err != nil {
			t.Fatal(err)
		}
	}
	r.end()
	kept := 0
	for i := range 20 {
		kept += len(versions(b.dir("example.com/p"+strconv.Itoa(i)), ""))
	}
	if kept == 0 || kept > 4 {
		t.Fatalf("%d binaries of 1 MB were kept below a limit of 4 MB", kept)
	}
}

func TestTheRoomOfARunIsTakenOncePerBinary(t *testing.T) {
	b := binaries(filepath.Join(t.TempDir(), "vxtest", "bin"))
	r := b.room(3 << 20)
	bin := filepath.Join(t.TempDir(), "pkg.test")
	if err := os.WriteFile(bin, make([]byte, 2<<20), 0o700); err != nil {
		t.Fatal(err)
	}
	if !r.reserve(sizeOf(bin)) || r.reserve(sizeOf(bin)) {
		t.Fatal("a limit of 3 MB has room for one binary of 2 MB and not for two")
	}
	if err := b.store(r, binPkg, cache.Key{1}, bin, false); err != nil {
		t.Fatal(err)
	}
	if !b.holds(binPkg, cache.Key{1}) || b.holds(binPkg, cache.Key{2}) {
		t.Fatal("only what was stored is held")
	}
}

func TestWhatIsKnownOfABinaryOutlivesTheBinaryThatHadNoRoom(t *testing.T) {
	b := binaries(filepath.Join(t.TempDir(), "vxtest", "bin"))
	k := cache.Key{7}
	if err := b.markOnly(binPkg, k); err != nil {
		t.Fatal(err)
	}
	if !b.inert(binPkg, k) || b.holds(binPkg, k) {
		t.Fatal("the mark must say what the run learned, without a binary")
	}
	if _, err := b.trim(0, 0); err != nil || !b.inert(binPkg, k) {
		t.Fatalf("a recent mark must survive a trim: %v", err)
	}
	old := time.Now().Add(-markFor - time.Hour)
	if err := os.Chtimes(filepath.Join(b.dir(binPkg), k.String()+inertSuffix), old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := b.trim(0, 0); err != nil || b.inert(binPkg, k) {
		t.Fatalf("a mark nobody wrote for a month goes: %v", err)
	}
}
