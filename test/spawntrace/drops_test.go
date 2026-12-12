//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"errors"
	"os/exec"
	"testing"
)

func TestAFailedProcLinkMakesTheTraceIncomplete(t *testing.T) {
	prev := readlink
	readlink = func(string) (string, error) { return "", errors.New("injected") }
	defer func() { readlink = prev }()
	tr, err := traced(t, fixture(t), exec.Command("sh", "-c", "cat a.txt >/dev/null"))
	if err != nil {
		t.Fatal(err)
	}
	if tr.Complete {
		t.Fatalf("a read whose path could not be resolved must make the trace incomplete: %v", tr.Reads)
	}
}

func TestAPathLongerThanTheLimitMakesTheTraceIncomplete(t *testing.T) {
	tr, err := traced(t, fixture(t), exec.Command("sh", "-c", "p=$(head -c 5000 /dev/zero | tr '\\0' a); cat \"/$p\" 2>/dev/null; true"))
	if err != nil {
		t.Fatal(err)
	}
	if tr.Complete {
		t.Fatalf("a path the tracer could not read whole must make the trace incomplete: %v", tr.Reads)
	}
}
