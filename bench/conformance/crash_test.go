package conformance

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandFailsOnAPanicQuotedIntoARunningError(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "vxlint")
	script := "#!/bin/sh\nprintf '%s\\n' 'level=error msg=\"Running error: stderr: # example.com/m\\npanic: runtime error: index out of range\\n\"' >&2\nexit 3\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := command(context.Background(), t.TempDir(), os.Environ(), bin)
	if err == nil || !strings.Contains(err.Error(), "crashed") {
		t.Errorf("command returned %v for a run whose Running error quotes a panic", err)
	}
}

func TestCommandFailsOnARecoveredFormatterPanic(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "vxfmt")
	script := "#!/bin/sh\nprintf '%s\\n' 'a.go: formatter panic: runtime error: slice bounds out of range' >&2\nexit 2\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := command(context.Background(), t.TempDir(), os.Environ(), bin)
	if err == nil || !strings.Contains(err.Error(), "crashed") {
		t.Errorf("command returned %v for a run that recovered a formatter panic", err)
	}
}

func TestCrashFindsAQuotedPanicAfterAStrayQuote(t *testing.T) {
	out := `level=info msg=5" tall level=error msg="Running error: stderr: # example.com/m\npanic: boom\n"`
	if got := Crash(out, 3); got != "panic: boom" {
		t.Errorf("Crash = %q, want the quoted panic", got)
	}
}
