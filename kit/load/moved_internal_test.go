package load

import (
	"path/filepath"
	"testing"

	"golang.org/x/mod/module"
)

func TestTheModuleCacheIsNotAskedAgain(t *testing.T) {
	a := newAsked()
	m := &modules{asked: a, cache: t.TempDir()}
	_, _, err := m.summary(module.Version{Path: "example.com/dep", Version: "v1.0.0"})
	if err == nil {
		t.Fatal("an empty module cache has the module")
	}
	for path := range a.files {
		if underDir(path, m.cache) {
			t.Errorf("%s is kept to be read at every look", filepath.Base(path))
		}
	}
}
