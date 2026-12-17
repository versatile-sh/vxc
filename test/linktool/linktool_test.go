package linktool

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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

func stockGoroot(t *testing.T) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestTheChangesFitTheKnownSources(t *testing.T) {
	for name, c := range map[string]struct {
		changes
		marks map[string]string
	}{
		"saving":  {saving, map[string]string{"cmd_link_internal_ld_main.go": "vxFinish("}},
		"sharing": {sharing, map[string]string{"cmd_link_internal_ld_lib.go": "vxLoad(", "runtime_vxfork.go": "func vxFork("}},
	} {
		sum, err := sourceSum(stockGoroot(t), c.sources)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(c.known, sum) {
			t.Fatalf("%s: the linker of %s is not in the list of checked sources: %s", name, runtime.Version(), sum)
		}
		dir := t.TempDir()
		if _, err := c.write(dir, stockGoroot(t)); err != nil {
			t.Fatal(err)
		}
		for file, mark := range c.marks {
			if b, err := os.ReadFile(filepath.Join(dir, file)); err != nil || !strings.Contains(string(b), mark) {
				t.Errorf("%s: %s is not changed: %v", name, file, err)
			}
		}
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

func fakeGo(t *testing.T, script string) Toolchain {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("no patched linking here")
	}
	goroot := t.TempDir()
	tc := toolchain(t, goroot)
	for _, dir := range linkerSources {
		if err := os.MkdirAll(filepath.Join(goroot, "src", dir), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	stock := stockGoroot(t)
	sources, err := filepath.Glob(filepath.Join(stock, "src", "cmd", "link", "internal", "*"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no sources of the linker: %v", err)
	}
	if err := os.CopyFS(filepath.Join(goroot, "src", "cmd", "link"), os.DirFS(filepath.Join(stock, "src", "cmd", "link"))); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.MkdirAll(filepath.Join(goroot, "bin"), 0o750), os.WriteFile(filepath.Join(goroot, "bin", "go"), []byte("#!/bin/sh\n"+script), 0o700)); err != nil {
		t.Fatal(err)
	}
	sum, err := SourceSum(goroot)
	if err != nil {
		t.Fatal(err)
	}
	known := saving.known
	saving.known = append([]string{sum}, known...)
	t.Cleanup(func() { saving.known = known })
	return tc
}

const writesLinker = "set -e\ntouch \"$TMPDIR/x\"\nwhile [ \"$1\" != -o ]; do shift; done\necho linker > \"$2\"\n"

func TestTheLinkerIsBuiltThoughTheTemporaryFolderOfTheRunIsGone(t *testing.T) {
	tc := fakeGo(t, writesLinker)
	gone := filepath.Join(t.TempDir(), "gone")
	path, err := Path(t.TempDir(), tc)
	if err != nil {
		t.Fatal(err)
	}
	if err := Build(t.Context(), path, tc, []string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + gone, "GOTMPDIR=" + gone}); err != nil {
		t.Fatal(err)
	}
	if ready, _ := Ready(path); !ready {
		t.Fatal("no linker")
	}
	if _, err := os.Stat(gone); err == nil {
		t.Error("the folder of the run was made again")
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), building+"*")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

func TestAFailedBuildIsTriedAgainAFewTimes(t *testing.T) {
	mend := filepath.Join(t.TempDir(), "mend")
	tc := fakeGo(t, "[ -e "+mend+" ] || { echo no luck; exit 1; }\n"+writesLinker)
	path, err := Path(t.TempDir(), tc)
	if err != nil {
		t.Fatal(err)
	}
	env := []string{"PATH=" + os.Getenv("PATH")}
	for n := 1; n <= buildTries; n++ {
		if err := Build(t.Context(), path, tc, env); err == nil {
			t.Fatalf("try %d: built", n)
		}
		if ready, wanted := Ready(path); ready || wanted != (n < buildTries) {
			t.Fatalf("after try %d: ready %v, wanted %v", n, ready, wanted)
		}
		if why, again := Retry(path); again != (n < buildTries) || !strings.Contains(why, "no luck") && again {
			t.Errorf("after try %d: again %v, because %q", n, again, why)
		}
	}
	Forget(path)
	if err := os.WriteFile(mend, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Build(t.Context(), path, tc, env); err != nil {
		t.Fatal(err)
	}
	if ready, _ := Ready(path); !ready {
		t.Error("no linker after the failure was forgotten")
	}
}
