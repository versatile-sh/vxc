package illtyped_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func TestARunTheEngineCutRunsAgainWhenThePeerListingIsClean(t *testing.T) {
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "calls")
	bin := t.TempDir()
	shim := "#!/bin/sh\ncase \"$*\" in *ForTest*) echo peer >> " + log + "; exit 0;; esac\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":     "module example.com/m\n\ngo 1.22\n",
		"a/a.go":     "package a\n\nimport \"fmt\"\n\nfunc F() { fmt.Printf(\"%d\", \"s\") }\n",
		"low/low.go": "package low\n\nvar V int = \"s\"\n",
	})
	code, out, errOut := vxlinttest.RunIllTyped(t, dir)
	peer, _ := os.ReadFile(log)
	t.Logf("exit %d peer calls %d\nstdout:\n%s\nstderr:\n%s", code, strings.Count(string(peer), "peer"), out, errOut)
	if code != 1 || !strings.Contains(out, "a/a.go:5:6") || !strings.Contains(out, "low/low.go:3:5") {
		t.Errorf("the rerun lost a finding:\n%s", out)
	}
	if got := strings.Count(string(peer), "peer"); got < 2 {
		t.Errorf("peer listing ran %d times, want the rerun to run it again", got)
	}
}
