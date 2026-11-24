package bundle

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/debug"
)

func TestReplayArgs(t *testing.T) {
	tests := []struct {
		argv []string
		want string
		err  bool
	}{
		{[]string{"/bin/vxc", "lint", "-no-cache", "."}, "lint -no-cache .", false},
		{[]string{"vxlint", "-full-parse", "."}, "lint -full-parse .", false},
		{[]string{"/x/vxfmt", "-l", "."}, "fmt -l .", false},
		{[]string{"vxtest", "./..."}, "test ./...", false},
		{[]string{"/x/vxc-typed", "serve"}, "", true},
	}
	for _, tt := range tests {
		got, err := replayArgs(tt.argv)
		if (err != nil) != tt.err || strings.Join(got, " ") != tt.want {
			t.Errorf("replayArgs(%q) = %q, %v", tt.argv, got, err)
		}
	}
}

func TestReplayEnv(t *testing.T) {
	current := []string{"HOME=/h", "GOGC=50", "GOFLAGS=-mod=vendor", "GOAUTH=netrc", "GOPROXY=https://u:p@proxy", "VXC_DEBUG_PARENT=/p", "VXC_DEBUG=cpu"}
	recorded := map[string]string{"GOGC": "100", "GOPROXY": "https://REDACTED@proxy", "VXC_DEBUG": "counters", "VXC_DEBUG_DIR": "/old", "VXC_DEBUG_PARENT": "/old"}
	got := replayEnv(current, recorded, "/new")
	slices.Sort(got)
	want := []string{"GOAUTH=netrc", "GOGC=100", "GOPROXY=https://u:p@proxy", "HOME=/h", "VXC_DEBUG=counters", "VXC_DEBUG_DIR=/new"}
	if !slices.Equal(got, want) {
		t.Errorf("replayEnv =\n%q\nwant\n%q", got, want)
	}
}

func TestReplayRunsTheRecordedCommandInItsDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake vxc is a shell script")
	}
	work := t.TempDir()
	exe := filepath.Join(t.TempDir(), "vxc")
	script := "#!/bin/sh\nmkdir -p \"$VXC_DEBUG_DIR\"\necho '{\"wall_s\": 1}' > \"$VXC_DEBUG_DIR/report.json\"\necho \"$PWD $GOGC $VXC_DEBUG $*\"\nexit 3\n"
	if err := os.WriteFile(exe, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	tree, _ := debug.TreeHash(work)
	recorded := Bundle{Dir: "rec", Manifest: &debug.Manifest{Argv: []string{"/elsewhere/vxc", "lint", "."}, Cwd: work, TreeXXH3: tree, Env: map[string]string{"GOGC": "77"}}}
	out := filepath.Join(t.TempDir(), "replay")
	var stdout, stderr bytes.Buffer
	code, err := Replay(context.Background(), recorded, exe, out, []string{"PATH=" + os.Getenv("PATH"), "GOGC=1"}, &stdout, &stderr)
	if err != nil || code != 3 {
		t.Fatalf("Replay = %d, %v; stderr %s", code, err, stderr.String())
	}
	if got, want := strings.TrimSpace(stdout.String()), work+" 77 counters lint ."; got != want {
		t.Errorf("replayed command printed %q, want %q", got, want)
	}
	if strings.Contains(stderr.String(), "changed") {
		t.Errorf("an unchanged tree was reported changed: %s", stderr.String())
	}
	if _, err := Load(out); err != nil {
		t.Errorf("the replay wrote no bundle: %v", err)
	}
	if err := os.WriteFile(filepath.Join(work, "x.go"), []byte("package x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if _, err := Replay(context.Background(), recorded, exe, out, nil, &stdout, &stderr); err != nil || !strings.Contains(stderr.String(), "changed since the recorded run") {
		t.Errorf("a changed tree went unreported: %v %s", err, stderr.String())
	}
	secret := Bundle{Dir: "rec", Manifest: &debug.Manifest{Argv: []string{"vxc", "test", "-remote", "https://REDACTED@cache.example/x"}, Cwd: work}}
	if _, err := Replay(context.Background(), secret, exe, out, nil, &stdout, &stderr); err == nil || !strings.Contains(err.Error(), "redacted") {
		t.Errorf("a run whose argument was redacted replayed: %v", err)
	}
	if _, err := Replay(context.Background(), Bundle{Dir: "none"}, exe, out, nil, &stdout, &stderr); err == nil {
		t.Error("a bundle without a manifest replayed")
	}
}
