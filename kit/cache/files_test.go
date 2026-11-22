package cache_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

func TestStoreKeepsEntriesAndRejectsCorruptOnes(t *testing.T) {
	dir := t.TempDir()
	s, err := cache.Open(dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	k := cache.Sum([]byte("k"))
	if _, ok := s.Get(k); ok {
		t.Fatal("hit on an empty store")
	}
	if err := s.Put(k, []byte("value")); err != nil {
		t.Fatal(err)
	}
	if v, ok := s.Get(k); !ok || string(v) != "value" {
		t.Fatalf("Get = %q, %v", v, ok)
	}
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			b[len(b)-1] ^= 1
			return os.WriteFile(p, b, 0o600)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Get(k); ok {
		t.Fatal("a corrupt entry is a hit")
	}
}

func TestSumOfSeparatesItsParts(t *testing.T) {
	if cache.SumOf([]byte("ab"), []byte("c")) == cache.SumOf([]byte("a"), []byte("bc")) {
		t.Fatal("parts collide by concatenation")
	}
}

func TestTrimKeepsTheStoreUnderItsBoundAndDropsTheOldestFirst(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	s, err := cache.Open(dir, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	s.Max = 4000
	for i := range 40 {
		k := cache.Sum(fmt.Append(nil, i))
		if err := s.Put(k, make([]byte, 200)); err != nil {
			t.Fatal(err)
		}
		if _, ok := s.Get(k); !ok {
			t.Fatal("miss after Put")
		}
		now = now.Add(time.Second)
	}
	if err := s.Begin(dir, cache.Hash{}).Close(); err != nil {
		t.Fatal(err)
	}
	st, err := cache.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Bytes > s.Max {
		t.Fatalf("bytes = %d, bound %d", st.Bytes, s.Max)
	}
	if _, ok := s.Get(cache.Sum(fmt.Append(nil, 39))); !ok {
		t.Fatal("the newest entry was trimmed")
	}
	if _, ok := s.Get(cache.Sum(fmt.Append(nil, 0))); ok {
		t.Fatal("the oldest entry survived")
	}
}
