package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestABinaryStillOpenForWritingRunsOnceItIsClosed(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "busy.test")
	f, err := os.OpenFile(bin, os.O_CREATE|os.O_WRONLY, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("#!/bin/sh\necho ran\n"); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(100*time.Millisecond, func() { f.Close() })
	var out bytes.Buffer
	cmd, err := converted(toolConv(exec.Command("cat")), func() *exec.Cmd { return exec.Command(bin) }, "p", false, false, &out, plainRun, plainRun, noNote)
	if err != nil || cmd.ProcessState == nil || !strings.HasPrefix(out.String(), "ran\nok  \tp\t") {
		t.Fatalf("a binary busy while written must run once closed, as go test retries ETXTBSY: err %v out %q", err, out.String())
	}
}
