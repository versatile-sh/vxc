package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/linktool"
)

func TestWhatARunSaysAboutTheLinkerGoesToTheLogOfLinks(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("no patched links here")
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	tools := t.TempDir()
	if err := os.WriteFile(filepath.Join(tools, "link"), []byte("stock"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkers := &linktool.Source{Dir: t.TempDir()}
	if path := linkers.Linker(linktool.Toolchain{GOROOT: t.TempDir(), Version: "go1.27.3", Tools: tools}); path != "" {
		t.Fatalf("a linker is there already: %s", path)
	}
	var told []string
	o := options{patch: build.NewPatchLinks(build.PatchConfig{Linkers: linkers, Now: time.Now, Log: func(pkg, what string) { told = append(told, pkg+": "+what) }})}
	var stderr strings.Builder
	o.finishLinks(t.Context(), &stderr)
	if stderr.Len() > 0 {
		t.Errorf("stderr says %q", stderr.String())
	}
	if len(told) != 1 || !strings.HasPrefix(told[0], "-: the linker that makes edits faster was not built for go1.27.3: that needs 4 processors") {
		t.Errorf("the log says %q", told)
	}
}
