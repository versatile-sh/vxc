package gocritic

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/go-critic/go-critic/linter"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestSelectingCheckersStartsNoGoCommand(t *testing.T) {
	bin, marker := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n: > "+marker+"\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if _, err := Linter(typedapi.GocriticSettings{EnabledTags: []string{"performance"}, DisabledChecks: []string{"hugeParam"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("building gocritic from its settings started the go command")
	}
}

func TestCheckersAreKnownWithoutLoadingTheEmbeddedRules(t *testing.T) {
	early := gocriticAll()
	if err := gocriticEmbedded(); err != nil {
		t.Fatal(err)
	}
	loaded := linter.GetCheckersInfo()
	if len(early) != len(loaded) {
		t.Fatalf("%d checkers known before loading the embedded rules, %d after", len(early), len(loaded))
	}
	for i, want := range loaded {
		got := early[i]
		if got.Name != want.Name || !slices.Equal(got.Tags, want.Tags) || got.EmbeddedRuleguard != want.EmbeddedRuleguard || len(got.Params) != len(want.Params) {
			t.Errorf("checker %d: got %s %v embedded=%t params=%d, want %s %v embedded=%t params=%d", i, got.Name, got.Tags, got.EmbeddedRuleguard, len(got.Params), want.Name, want.Tags, want.EmbeddedRuleguard, len(want.Params))
		}
	}
}
