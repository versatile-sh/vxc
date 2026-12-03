package app

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUnitIssuesMatchesTheSequentialScanInOrder(t *testing.T) {
	root := t.TempDir()
	var units []typecheckUnit
	for i := range 40 {
		dir := filepath.Join(root, fmt.Sprintf("p%02d", i))
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		src := "package p\n"
		if i%3 == 0 {
			src = "package p\nfunc (\n"
		}
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		units = append(units, typecheckUnit{pkg: listedPackage{Dir: dir, ImportPath: fmt.Sprintf("x/p%02d", i)}, files: []string{"a.go"}})
	}
	name := func(f string) string { return f }
	got := unitIssues(units, name, true, nil)
	broken := 0
	for i, u := range units {
		if want := u.issues(name, true, nil); !reflect.DeepEqual(got[i], want) {
			t.Fatalf("unit %d: got %v, want %v", i, got[i], want)
		}
		if len(got[i]) > 0 {
			broken++
		}
	}
	if broken != 14 {
		t.Fatalf("%d units reported a syntax error, want 14", broken)
	}
}
