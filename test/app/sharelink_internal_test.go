package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/versatile-sh/vxc/test/linktool"
)

func TestTheSharingLinkerIsUsedAsSoonAsItIsThere(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("no sharing linker here")
	}
	tools := t.TempDir()
	if err := os.WriteFile(filepath.Join(tools, "link"), []byte("stock"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir, tc := t.TempDir(), linktool.Toolchain{GOROOT: t.TempDir(), Version: "go1.27.3", Tools: tools}
	path, ready, wanted := sharingLinker(dir, tc)
	if ready || !wanted {
		t.Fatalf("before the build: ready %v, wanted %v", ready, wanted)
	}
	if saving, err := linktool.Path(dir, tc); err != nil || saving == path {
		t.Fatalf("both kinds have the place %q: %v", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("linker"), 0o600); err != nil {
		t.Fatal(err)
	}
	if again, ready, wanted := sharingLinker(dir, tc); again != path || !ready || wanted {
		t.Fatalf("after it: %q, ready %v, wanted %v", again, ready, wanted)
	}
}
