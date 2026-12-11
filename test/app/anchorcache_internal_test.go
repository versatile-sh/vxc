package app

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func anchorFixture(t *testing.T) (pkgs []*load.Package, dir string) {
	t.Helper()
	dir = t.TempDir()
	files := map[string]string{
		"a.go":      "package p\n\nimport \"os/exec\"\n\nfunc Run() { _ = exec.Command(\"x\") }\n",
		"b.go":      "package p\n\nfunc Quiet() int { return 1 }\n",
		"broken.go": "package p\n\nfunc (\n",
	}
	var names []string
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	return []*load.Package{{ImportPath: "example.com/p", Dir: dir, GoFiles: names, Imports: []string{"os/exec"}}}, dir
}

func entryFiles(t *testing.T, cache string) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(filepath.Join(cache, anchorStoreDir), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != anchorTrimMark && !strings.HasPrefix(d.Name(), anchorTmpPrefix) {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func TestAnchorsOfUnchangedFilesAreNotParsedAgain(t *testing.T) {
	pkgs, dir := anchorFixture(t)
	cache := t.TempDir()
	cold := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
	if !cold["example.com/p.Run"] || !cold["example.com/p.init"] {
		t.Fatalf("cold anchors %v lack the process maker and the conservative mark of the unparsable file", cold)
	}
	files := entryFiles(t, cache)
	if len(files) != 3 {
		t.Fatalf("a cold run stored %d entries, want 3", len(files))
	}
	for _, f := range files {
		if err := os.WriteFile(f, []byte(encodeAnchorEntry([]string{"example.com/p.Cached"})), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	warm := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
	if !warm["example.com/p.Cached"] || warm["example.com/p.Run"] {
		t.Errorf("a second run did not take the stored entries as they are: %v", warm)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte("package p\n\nfunc Quiet() int { return 2 }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	changed := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
	if !changed["example.com/p.Cached"] {
		t.Errorf("unchanged files were parsed again: %v", changed)
	}
	if n := len(entryFiles(t, cache)); n != 4 {
		t.Errorf("one changed file left %d entries, want 4", n)
	}
	newAnchors(pkgs, openAnchorStore(cache, "build-2"))
	if n := len(entryFiles(t, cache)); n != 7 {
		t.Errorf("another vxtest build left %d entries, want 7", n)
	}
}

func TestAnchorsOfUnchangedFilesKeepTheirResult(t *testing.T) {
	pkgs, _ := anchorFixture(t)
	cache := t.TempDir()
	cold := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
	warm := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
	if !maps.Equal(cold, warm) {
		t.Errorf("anchors changed with the cache: cold %v, warm %v", cold, warm)
	}
}

func TestAnchorsWorkWithoutAStore(t *testing.T) {
	pkgs, _ := anchorFixture(t)
	if a := newAnchors(pkgs, nil); !a["example.com/p.Run"] {
		t.Fatalf("anchors %v", a)
	}
}

func TestAnchorStoreTrimsOldEntriesTemporaryFilesAndOverflow(t *testing.T) {
	cache := t.TempDir()
	store := openAnchorStore(cache, "build-1")
	keys := map[string]time.Duration{
		store.key("p", []byte("old")):   40 * 24 * time.Hour,
		store.key("p", []byte("fresh")): time.Hour,
	}
	for k := range keys {
		store.put(k, []string{"p.X"})
	}
	store.flush()
	root := filepath.Join(cache, anchorStoreDir)
	for k, age := range keys {
		at := time.Now().Add(-age)
		if err := os.Chtimes(filepath.Join(root, entryName(k)), at, at); err != nil {
			t.Fatal(err)
		}
	}
	stale := filepath.Join(root, "ab", anchorTmpPrefix+"crashed")
	if err := os.MkdirAll(filepath.Dir(stale), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-3 * time.Hour)
	_ = os.Chtimes(stale, old, old)
	mark := filepath.Join(root, anchorTrimMark)
	if err := os.Chtimes(mark, old.Add(-48*time.Hour), old.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	openAnchorStore(cache, "build-1").flush()
	if _, err := os.Stat(stale); err == nil {
		t.Error("the temporary file of a crashed writer was kept")
	}
	var left []string
	for k := range keys {
		if _, err := os.Stat(filepath.Join(root, entryName(k))); err == nil {
			left = append(left, k)
		}
	}
	if len(left) != 1 || left[0] != store.key("p", []byte("fresh")) {
		t.Errorf("trim kept %v, want only the fresh entry", left)
	}
}

func TestAnchorStoreTrimsOnlyOncePerDay(t *testing.T) {
	cache := t.TempDir()
	store := openAnchorStore(cache, "build-1")
	k := store.key("p", []byte("old"))
	store.put(k, []string{"p.X"})
	store.flush()
	root := filepath.Join(cache, anchorStoreDir)
	at := time.Now().Add(-40 * 24 * time.Hour)
	if err := os.Chtimes(filepath.Join(root, entryName(k)), at, at); err != nil {
		t.Fatal(err)
	}
	openAnchorStore(cache, "build-1").flush()
	if _, err := os.Stat(filepath.Join(root, entryName(k))); err != nil {
		t.Errorf("a second trim within the day removed an entry: %v", err)
	}
}

func TestAnchorStoreCapsItsTotalSize(t *testing.T) {
	cache := t.TempDir()
	store := openAnchorStore(cache, "build-1")
	big := strings.Repeat("p.Name\n", 1<<10)
	var keys []string
	for i := range 3 {
		k := store.key("p", []byte{byte(i)})
		keys = append(keys, k)
		store.put(k, strings.Split(strings.TrimSuffix(big, "\n"), "\n"))
	}
	store.flush()
	root := filepath.Join(cache, anchorStoreDir)
	for i, k := range keys {
		at := time.Now().Add(-time.Duration(3-i) * time.Hour)
		_ = os.Chtimes(filepath.Join(root, entryName(k)), at, at)
	}
	now := time.Now().Add(anchorTrimEvery + time.Minute)
	opened, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	trimAnchorsWith(opened, now, 2*int64(len(encodeAnchorEntry(strings.Split(strings.TrimSuffix(big, "\n"), "\n")))), 1<<20)
	var left int
	for _, k := range keys {
		if _, err := os.Stat(filepath.Join(root, entryName(k))); err == nil {
			left++
		}
	}
	if left != 2 {
		t.Errorf("%d entries left under a cap of two, want 2", left)
	}
	if _, err := os.Stat(filepath.Join(root, entryName(keys[0]))); err == nil {
		t.Error("the oldest entry survived the cap")
	}
}

func TestAnchorStoreCountsEveryEntryAsAtLeastOneBlock(t *testing.T) {
	cache := t.TempDir()
	store := openAnchorStore(cache, "build-1")
	var keys []string
	for i := range 5 {
		k := store.key("p", []byte{byte(i)})
		keys = append(keys, k)
		store.put(k, nil)
	}
	store.flush()
	root := filepath.Join(cache, anchorStoreDir)
	for i, k := range keys {
		at := time.Now().Add(-time.Duration(5-i) * time.Hour)
		_ = os.Chtimes(filepath.Join(root, entryName(k)), at, at)
	}
	opened, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	trimAnchorsWith(opened, time.Now().Add(anchorTrimEvery+time.Minute), 2*anchorBlock, 1<<20)
	if n := len(entryFiles(t, cache)); n != 2 {
		t.Errorf("%d tiny entries left under a cap of two blocks, want 2", n)
	}
}

func TestAnchorStoreCapsTheNumberOfEntries(t *testing.T) {
	cache := t.TempDir()
	store := openAnchorStore(cache, "build-1")
	for i := range 6 {
		store.put(store.key("p", []byte{byte(i)}), []string{"p.X"})
	}
	store.flush()
	root := filepath.Join(cache, anchorStoreDir)
	opened, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	trimAnchorsWith(opened, time.Now().Add(anchorTrimEvery+time.Minute), 1<<30, 4)
	if n := len(entryFiles(t, cache)); n != 4 {
		t.Errorf("%d entries left under a cap of four, want 4", n)
	}
}

func TestAnchorEntriesThatDoNotValidateAreMisses(t *testing.T) {
	pkgs, _ := anchorFixture(t)
	cache := t.TempDir()
	cold := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
	damage := map[string]func(whole string) string{
		"empty":        func(string) string { return "" },
		"magic only":   func(string) string { return anchorMagic },
		"no trailer":   func(w string) string { return w[:len(anchorMagic)+8] },
		"cut in half":  func(w string) string { return w[:len(w)/2] },
		"no final eol": func(w string) string { return strings.TrimSuffix(w, "\n") },
		"bad checksum": func(w string) string { return strings.Replace(w, "end ", "end 9", 1) },
		"other names":  func(w string) string { return strings.Replace(w, "p.", "q.", 1) },
	}
	for name, hurt := range damage {
		for _, f := range entryFiles(t, cache) {
			if err := os.WriteFile(f, []byte(hurt(encodeAnchorEntry([]string{"p.Run"}))), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		got := newAnchors(pkgs, openAnchorStore(cache, "build-1"))
		if !got["example.com/p.Run"] || !maps.Equal(got, cold) {
			t.Errorf("%s: anchors %v after a damaged entry, want %v", name, got, cold)
		}
	}
}

func TestAnchorStoreSurvivesConcurrentWritersAndTrims(t *testing.T) {
	cache := t.TempDir()
	root := filepath.Join(cache, anchorStoreDir)
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 20 {
				s := openAnchorStore(cache, "build-1")
				s.put(s.key("p", []byte{byte(w), byte(i)}), []string{"p.X"})
				s.flush()
				if r, err := os.OpenRoot(root); err == nil {
					trimAnchorsWith(r, time.Now().Add(time.Duration(i+1)*anchorTrimEvery), 1<<30, 1<<20)
					r.Close()
				}
			}
		}()
	}
	wg.Wait()
}
