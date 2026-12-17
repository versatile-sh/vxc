package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestTracedInputsKeepReadsUnderTheRootAndTheToolEnvironmentOnly(t *testing.T) {
	real := resolveLinks(t.TempDir())
	link := filepath.Join(t.TempDir(), "repo")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	store := resultcache.Results{Root: link}
	got, wrote := tracedInputs(store, []resultcache.Input{{Op: "open", Name: "a.txt"}}, spawntrace.Trace{Reads: []spawntrace.Read{
		{Op: "open", Path: real + "/s/ok.sh"},
		{Op: "stat", Path: link + "/x"},
		{Op: "open", Path: link + "/a.txt"},
		{Op: "open", Path: link + "sitory/other"},
		{Op: "open", Path: "/usr/bin/sh"},
		{Op: spawntrace.OpWrite, Path: real + "/out.txt"},
	}}, []string{"GOFLAGS=-v", "GOCACHE=/c", "HOME=/h", "LC_ALL=C", "EDITOR=vi"})
	want := []resultcache.Input{
		{Op: "getenv", Name: "GOFLAGS"}, {Op: "getenv", Name: "LC_ALL"},
		{Op: "open", Name: "a.txt"}, {Op: "read", Name: "a.txt"}, {Op: "read", Name: "s/ok.sh"}, {Op: "statbody", Name: "x"},
	}
	if !slices.Equal(got, want) || !slices.Equal(wrote, []string{"out.txt"}) {
		t.Fatalf("got %v, wrote %v, want %v", got, wrote, want)
	}
}

func TestTracedInputsKeyDescendantReadsOfModuleFilesByMeaning(t *testing.T) {
	store := resultcache.Results{Root: "/repo"}
	got, _ := tracedInputs(store, []resultcache.Input{{Op: "open", Name: "go.mod"}}, spawntrace.Trace{Reads: []spawntrace.Read{
		{Op: "open", Path: "/repo/go.mod"}, {Op: "stat", Path: "/repo/go.mod"}, {Op: "open", Path: "/repo/go.sum"}, {Op: "open", Path: "/repo/sub/go.mod"},
	}}, nil)
	want := []resultcache.Input{
		{Op: "open", Name: "go.mod"}, {Op: "openmod", Name: "go.mod"}, {Op: "openmod", Name: "sub/go.mod"},
		{Op: "opensum", Name: "go.sum"}, {Op: "statkind", Name: "go.mod"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
