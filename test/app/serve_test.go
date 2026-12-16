package app_test

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
)

func TestServeTakesOnlyTheWordsOfItsOwnHelpers(t *testing.T) {
	for _, args := range [][]string{{"vtc"}, {"vtc", "run"}, {"vtc", "run", "vxtest-linkwork"}, {"vtc", "linkwork", "x"}, {"vtc", "linktool", "x"}, {"vtc", "cacheprog"}, {"vtc", "cacheprog", "x"}} {
		if handled, code := app.Serve(args, &bytes.Buffer{}, &bytes.Buffer{}); handled || code != 0 {
			t.Errorf("%q: handled %v, code %d", args, handled, code)
		}
	}
	var out, errOut bytes.Buffer
	if handled, code := app.Serve([]string{"vtc", "vxtest-linkwork", t.TempDir()}, &out, &errOut); !handled || code != 0 || out.Len()+errOut.Len() > 0 {
		t.Errorf("a worker with an empty queue: handled %v, code %d, %q %q", handled, code, out.String(), errOut.String())
	}
	if handled, code := app.Serve([]string{"vtc", "vxtest-linktool", "one"}, &out, &errOut); !handled || code != 2 {
		t.Errorf("a linker without its four words: handled %v, code %d", handled, code)
	}
}

func TestVxtestServesTheHelpersItStarts(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "vxtest")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "../cmd/vxtest"
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if b, err := exec.Command(bin, "vxtest-linkwork", t.TempDir()).CombinedOutput(); err != nil || strings.TrimSpace(string(b)) != "" {
		t.Errorf("%v\n%s", err, b)
	}
}
