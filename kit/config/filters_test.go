package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheFilterKeysParseAndOverlay(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base.yml"), []byte("generated: lax\nnew-from-rev: main\nwhole-files: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Parse(filepath.Join(dir, "a.yml"), []byte("extends: [base.yml]\nnew-from-merge-base: origin/main\n"), Schema[struct{}]{Check: func(struct{}) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if c.Generated != "lax" || c.NewCode != (NewCode{FromMergeBase: "origin/main", WholeFiles: true}) {
		t.Fatalf("generated %q new code %+v", c.Generated, c.NewCode)
	}
}

func TestTheFilterKeysAreChecked(t *testing.T) {
	for data, want := range map[string]string{
		"generated: maybe\n":                           "a.yml:1: generated must be one of strict, lax, disable, got maybe",
		"new: true\nnew-from-rev: HEAD~1\n":            "a.yml:2: set only one of new, new-from-rev, new-from-merge-base and new-from-patch, got new and new-from-rev",
		"new-from-rev: main\nnew-from-patch: p.diff\n": "a.yml:2: set only one of new, new-from-rev, new-from-merge-base and new-from-patch, got new-from-rev and new-from-patch",
	} {
		_, err := Parse("a.yml", []byte(data), Schema[struct{}]{Check: func(struct{}) error { return nil }})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err %v, want %q", data, err, want)
		}
	}
}

func TestAChildConfigClearsTheNewCodeFilterOfItsBase(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base.yml"), []byte("new-from-rev: main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Parse(filepath.Join(dir, "a.yml"), []byte("extends: [base.yml]\nnew-from-rev: \"\"\n"), Schema[struct{}]{Check: func(struct{}) error { return nil }})
	if err != nil || c.NewCode != (NewCode{}) {
		t.Fatalf("new code %+v err %v, want the base filter cleared", c.NewCode, err)
	}
}
