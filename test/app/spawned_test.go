package app

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestTracedInputsKeepReadsUnderTheRootAndTheToolEnvironmentOnly(t *testing.T) {
	store := resultcache.Results{Root: "/repo", Ignore: resultcache.DefaultIgnore}
	got := tracedInputs(store, []resultcache.Input{{Op: "open", Name: "a.txt"}}, spawntrace.Trace{Reads: []spawntrace.Read{
		{Op: "open", Path: "/real/repo/s/ok.sh"},
		{Op: "stat", Path: "/repo/x"},
		{Op: "open", Path: "/repo/a.txt"},
		{Op: "open", Path: "/repository/other"},
		{Op: "open", Path: "/usr/bin/sh"},
	}}, []string{"/repo", "/real/repo"}, []string{"GOFLAGS=-v", "GOCACHE=/c", "HOME=/h", "LC_ALL=C", "EDITOR=vi"})
	want := []resultcache.Input{
		{Op: "getenv", Name: "GOFLAGS"}, {Op: "getenv", Name: "LC_ALL"},
		{Op: "open", Name: "a.txt"}, {Op: "open", Name: "s/ok.sh"}, {Op: "stat", Name: "x"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
