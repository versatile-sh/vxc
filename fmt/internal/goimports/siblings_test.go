package goimports

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type cachedSource struct {
	Source
	cache SiblingCache
}

func (s *cachedSource) Siblings() *SiblingCache { return &s.cache }

func TestSiblingsAreParsedOncePerDirectory(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"a.go":      "package p\n\nimport \"strings\"\n\nvar A = strings.ToUpper\n",
		"b.go":      "package p\n\nvar B = 1\n",
		"a_test.go": "package p\n\nvar T = 2\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	src := &cachedSource{}
	ctx := context.Background()
	fromA, err := siblingsOf(ctx, src, dir, filepath.Join(dir, "a.go"))
	if err != nil || len(fromA) != 1 || fromA[0].name != "b.go" {
		t.Fatalf("siblings of a.go: %v %v", fromA, err)
	}
	fromTest, _ := siblingsOf(ctx, src, dir, filepath.Join(dir, "a_test.go"))
	if len(fromTest) != 2 || fromTest[0].name != "a.go" || fromTest[1] != fromA[0] {
		t.Fatalf("siblings of a_test.go are not the shared summaries: %v", fromTest)
	}
	imports := fromTest[0].importInfos()
	imports[0].Name = "changed"
	refs := fromTest[0].references()
	refs["strings"]["Other"] = true
	if fromTest[0].imports[0].Name != "" || fromTest[0].refs["strings"]["Other"] {
		t.Fatal("a caller changed the shared summary")
	}
	src.cache.Forget(dir)
	again, _ := siblingsOf(ctx, src, dir, filepath.Join(dir, "a.go"))
	if again[0] == fromA[0] {
		t.Fatal("Forget kept the directory")
	}
}
