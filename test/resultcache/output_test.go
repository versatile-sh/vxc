package resultcache

import (
	"bytes"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

type countingStore struct {
	cache.Store
	read int
}

func (c *countingStore) Get(k cache.Key) ([]byte, bool, error) {
	b, ok, err := c.Store.Get(k)
	c.read += len(b)
	return b, ok, err
}

func TestAHitWithoutOutputReadsOnlyTheSmallEntries(t *testing.T) {
	store := &countingStore{Store: cache.Dir(t.TempDir())}
	s := Results{Store: store, Root: t.TempDir(), Getenv: func(string) (string, bool) { return "", false }}
	key, out := sum("binary"), bytes.Repeat([]byte(`{"Action":"output"}`+"\n"), 1<<16)
	if err := s.Put(key, nil, Result{Package: "p", Output: out, Elapsed: 1, NoTests: true}); err != nil {
		t.Fatal(err)
	}
	r, err := s.Get(key, false)
	if err != nil || r.Output != nil || !r.NoTests || r.Package != "p" {
		t.Fatalf("summary hit: package %q, %d output bytes, no tests %v, err %v", r.Package, len(r.Output), r.NoTests, err)
	}
	if store.read > 1024 {
		t.Fatalf("a hit that prints only the summary read %d bytes, want at most 1024: the output must stay unread", store.read)
	}
	if r, err := s.Get(key, true); err != nil || !bytes.Equal(r.Output, out) {
		t.Fatalf("a hit that prints the output must return it byte for byte: %v", err)
	}
}

func TestACoverageRunKeepsItsProfileAndAMissingProfileIsAMiss(t *testing.T) {
	store := cache.Dir(t.TempDir())
	s := Results{Store: store, Root: t.TempDir(), Getenv: func(string) (string, bool) { return "", false }}
	key, frag := sum("binary"), []byte("mode: set\nm/a/a.go:3.14,3.24 1 1\n")
	if err := s.Put(key, nil, Result{Package: "p", Coverage: "\tcoverage: 100.0% of statements", Profile: frag, HasProfile: true}); err != nil {
		t.Fatal(err)
	}
	r, err := s.Get(key, false)
	if err != nil || !r.HasProfile || !bytes.Equal(r.Profile, frag) || r.Coverage != "\tcoverage: 100.0% of statements" {
		t.Fatalf("coverage hit: %+v, err %v", r, err)
	}
	k2, err := s.inputsKey(key, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Store = hiding{Store: store, hide: profileKey(k2)}
	if _, err := s.Get(key, false); err != ErrMiss {
		t.Fatalf("a result whose profile is gone must miss, got %v", err)
	}
}

type hiding struct {
	cache.Store
	hide cache.Key
}

func (h hiding) Get(k cache.Key) ([]byte, bool, error) {
	if k == h.hide {
		return nil, false, nil
	}
	return h.Store.Get(k)
}
