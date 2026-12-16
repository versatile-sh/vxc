package build

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWhatGoesIntoACacheIsCountedAndWhatComesOutIsNot(t *testing.T) {
	dir, total := t.TempDir(), int64(0)
	count := Counter(func(n int64) { total += n })
	file, data := filepath.Join(dir, "a.a"), []byte("0123456789")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	objs := NewObjects(filepath.Join(dir, "obj"), time.Now)
	objs.Storing = func(n int64) {
		if found, err := filepath.Glob(filepath.Join(objs.Dir(), "*", "*.a")); err != nil || len(found) != 0 {
			t.Errorf("told after the entry was there: %v %v", found, err)
		}
		count(n)
	}
	slot := objs.slot("p", "p")
	objs.keep(slot, "key", file)
	if total != 10 {
		t.Fatalf("%d bytes counted for an object of 10", total)
	}
	if !objs.take(slot, "key", filepath.Join(dir, "out.a")) || total != 10 {
		t.Fatalf("%d bytes counted after an object was taken out, want 10 still", total)
	}
	if err := publish(count, dir, filepath.Join(dir, "facts"), data); err != nil || total != 20 {
		t.Fatalf("%d bytes counted after facts of 10: %v", total, err)
	}
	if err := publish(nil, dir, filepath.Join(dir, "more"), data); err != nil {
		t.Fatal(err)
	}
}
