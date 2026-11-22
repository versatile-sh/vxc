package cache_test

import (
	"crypto/sha256"
	"path/filepath"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

func TestStoresKeepWhatTheyAreGiven(t *testing.T) {
	for name, s := range map[string]cache.Store{"dir": cache.Dir(filepath.Join(t.TempDir(), "c")), "memory": cache.NewMemory()} {
		t.Run(name, func(t *testing.T) {
			k := cache.Key(sha256.Sum256([]byte("k")))
			if _, ok, err := s.Get(k); ok || err != nil {
				t.Fatalf("empty store: ok=%v err=%v", ok, err)
			}
			var wg sync.WaitGroup
			for range 8 {
				wg.Go(func() {
					if err := s.Put(k, []byte("value")); err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
			v, ok, err := s.Get(k)
			if !ok || err != nil || string(v) != "value" {
				t.Fatalf("Get = %q, %v, %v", v, ok, err)
			}
		})
	}
}

func TestDirSpreadsEntriesByKeyPrefix(t *testing.T) {
	dir := t.TempDir()
	k := cache.Key(sha256.Sum256([]byte("k")))
	if err := cache.Dir(dir).Put(k, nil); err != nil {
		t.Fatal(err)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, k.String()[:2], k.String())); len(m) != 1 {
		t.Fatalf("entry not at %s/%s", k.String()[:2], k.String())
	}
}

func TestLayeredFillsTheFastStoreFromTheSlowOne(t *testing.T) {
	fast, slow := cache.NewMemory(), cache.NewMemory()
	k := cache.Key(sha256.Sum256([]byte("k")))
	if err := slow.Put(k, []byte("v")); err != nil {
		t.Fatal(err)
	}
	l := cache.Layered{Fast: fast, Slow: slow}
	if v, ok, err := l.Get(k); !ok || err != nil || string(v) != "v" || fast.Len() != 1 {
		t.Fatalf("Get = %q %v %v, fast has %d", v, ok, err, fast.Len())
	}
	k2 := cache.Key(sha256.Sum256([]byte("k2")))
	if err := l.Put(k2, []byte("w")); err != nil || slow.Len() != 2 || fast.Len() != 2 {
		t.Fatalf("Put: %v, slow %d, fast %d", err, slow.Len(), fast.Len())
	}
}
