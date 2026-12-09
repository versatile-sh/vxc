package app

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

const binPkg = "example.com/m/pkg"

func linkFake(t *testing.T, b binaries, k cache.Key, body string) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "pkg.test")
	if err := os.WriteFile(bin, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := b.keep(binPkg, k, bin, false); err != nil {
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
	b.trim(20)
	if taken(t, b, old) {
		t.Fatal("over the byte cap, the least recently used version must be evicted")
	}
	if !taken(t, b, recent) || !taken(t, b, newest) {
		t.Fatal("trimming must stop once the store fits the cap")
	}
	b.trim(0)
	if n := len(versions(b.dir(binPkg), "")); n != 1 {
		t.Fatalf("a zero cap must leave the most recently used version of the package, %d left", n)
	}
}

func TestEvictedVersionDropsItsInertMark(t *testing.T) {
	b := binaries(t.TempDir())
	first := cache.Key{1}
	bin := filepath.Join(t.TempDir(), "pkg.test")
	if err := os.WriteFile(bin, []byte("first"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := b.keep(binPkg, first, bin, true); err != nil {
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
