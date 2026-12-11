package app

import (
	"path/filepath"
	"testing"
)

func TestLoadIndexLivesBesideTheGoBuildCacheNotTheResultCache(t *testing.T) {
	gocache := filepath.Join(t.TempDir(), "go-build")
	results := filepath.Join(t.TempDir(), "results")
	got := loadCacheDir(map[string]string{"GOCACHE": gocache}, results)
	if want := filepath.Join(gocache, "vxtest-load"); got != want {
		t.Fatalf("with a go build cache, the load index is %q, want %q: a fresh result cache must not lose it", got, want)
	}
	if other := loadCacheDir(map[string]string{"GOCACHE": gocache}, filepath.Join(t.TempDir(), "other")); other != got {
		t.Fatalf("two result caches over one go build cache must share the load index: %q and %q", got, other)
	}
}

func TestLoadIndexFallsBackToTheResultCacheWithoutAGoBuildCache(t *testing.T) {
	results := filepath.Join(t.TempDir(), "results")
	for _, gocache := range []string{"", "off"} {
		if got, want := loadCacheDir(map[string]string{"GOCACHE": gocache}, results), filepath.Join(results, "load"); got != want {
			t.Errorf("GOCACHE %q: load index %q, want %q", gocache, got, want)
		}
	}
	if got := loadCacheDir(map[string]string{}, ""); got != "" {
		t.Errorf("with no cache at all there is no load index, got %q", got)
	}
}
