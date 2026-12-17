package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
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

func TestTheLogOfSharedLinksGoesToAFileAndNotToStderr(t *testing.T) {
	name := filepath.Join(t.TempDir(), "links")
	var stderr strings.Builder
	o := options{build: "scheduled", env: environment{vars: []string{"VXTEST_SHARE_LINK=/linker", "VXTEST_SHARE_LINK_LOG=" + name}, scoped: true}}
	s := o.sharedLinks(t.Context(), &stderr)
	s.Log("a", "shared link")
	s.Log("b", "stock linker")
	b, err := os.ReadFile(name)
	if err != nil || string(b) != "link a: shared link\nlink b: stock linker\n" || stderr.Len() > 0 {
		t.Errorf("got %q, %v, and %q on stderr", b, err, stderr.String())
	}
}

func TestTheLogOfSharedLinksNamesThePackagesLeftToGoBeforeTheBuild(t *testing.T) {
	var told []string
	o := options{share: &build.SharedLinks{Log: func(pkg, what string) { told = append(told, pkg+": "+what) }}}
	native, byGo := leftToGo([]*load.Package{{ImportPath: "a"}}, o, build.Instrument{})
	if len(native) != 0 || len(byGo) != 1 || len(told) != 1 || told[0] != "a: stock linker, by go test -c: it is in no module" {
		t.Errorf("%d native, %d by go, the log says %q", len(native), len(byGo), told)
	}
}
