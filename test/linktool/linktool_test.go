package linktool

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const file = "a\nb\nc\nd\nb\nc\n"

func apply(t *testing.T, patch string) (string, error) {
	t.Helper()
	out, err := applyPatch(patch, func(string) (string, error) { return file, nil })
	return out["x.go"], err
}

func TestApplyPatch(t *testing.T) {
	got, err := apply(t, "--- a/x.go\n+++ b/x.go\n@@ -1,2 +1,3 @@\n a\n+new\n b\n@@ -4 +5 @@\n-d\n+D\n")
	if want := "a\nnew\nb\nc\nD\nb\nc\n"; err != nil || got != want {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestApplyPatchRefusesWhatDoesNotFitOnce(t *testing.T) {
	for name, hunk := range map[string]string{"absent": " z\n+new\n", "twice": " b\n+new\n c\n", "no context": "+new\n"} {
		if _, err := apply(t, "--- a/x.go\n+++ b/x.go\n@@ -1 +1 @@\n"+hunk); err == nil {
			t.Errorf("%s: applied", name)
		}
	}
}

func toolchain(t *testing.T, goroot string) Toolchain {
	t.Helper()
	tools := filepath.Join(goroot, "pkg", "tool", "linux_amd64")
	if err := os.MkdirAll(tools, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "link"), []byte("stock"), 0o600); err != nil {
		t.Fatal(err)
	}
	return Toolchain{GOROOT: goroot, Version: "go1.27.1", Tools: tools}
}

func TestUnknownSourcesAreTriedOnce(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		if _, err := Path(t.TempDir(), Toolchain{}); !errors.Is(err, ErrNotCovered) {
			t.Fatalf("got %v", err)
		}
		return
	}
	tc := toolchain(t, t.TempDir())
	path, err := Path(t.TempDir(), tc)
	if err != nil {
		t.Fatal(err)
	}
	if ready, wanted := Ready(path); ready || !wanted {
		t.Fatalf("before the build: ready %v, wanted %v", ready, wanted)
	}
	if err := Build(t.Context(), path, tc, nil); !errors.Is(err, ErrNotCovered) {
		t.Fatalf("no sources: got %v", err)
	}
	if ready, wanted := Ready(path); ready || wanted {
		t.Fatalf("after the failure: ready %v, wanted %v", ready, wanted)
	}
	if err := os.WriteFile(filepath.Join(tc.Tools, "link"), []byte("another"), 0o600); err != nil {
		t.Fatal(err)
	}
	other, err := Path(filepath.Dir(filepath.Dir(path)), tc)
	if err != nil || other == path {
		t.Fatalf("another linker has the same place: %v", err)
	}
}

func TestTheChangesFitTheKnownSources(t *testing.T) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	goroot := strings.TrimSpace(string(out))
	sum, err := SourceSum(goroot)
	if err != nil {
		t.Fatal(err)
	}
	known := false
	for _, k := range knownSources {
		known = known || k == sum
	}
	if !known {
		t.Fatalf("the linker of %s is not in the list of checked sources: %s", runtime.Version(), sum)
	}
	dir := t.TempDir()
	if _, err := writeOverlay(dir, goroot); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "cmd_link_internal_ld_main.go"))
	if err != nil || !strings.Contains(string(b), "vxFinish(") {
		t.Fatalf("main.go is not changed: %v", err)
	}
}

func TestSweepBoundsWhatStays(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "mine", "link")
	for i, name := range []string{"mine", "a", "b", "c", "d", "e", filepath.Join("mine", building+"1")} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		when := time.Unix(int64(1000+i), 0)
		if err := os.Chtimes(dir, when, when); err != nil {
			t.Fatal(err)
		}
	}
	sweep(path)
	left, err := filepath.Glob(filepath.Join(root, "*"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range left {
		left[i] = filepath.Base(left[i])
	}
	if got := strings.Join(left, " "); got != "c d e mine" {
		t.Errorf("left: %s", got)
	}
	if _, err := os.Stat(filepath.Join(root, "mine", building+"1")); err == nil {
		t.Error("the remains of a killed build stayed")
	}
}
