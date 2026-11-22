package breaking_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const printfSource = "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Printf(\"%d\\n\", \"x\") }\n"

func buildLean(t *testing.T) (lean, alone string) {
	t.Helper()
	dir := t.TempDir()
	build := exec.CommandContext(t.Context(), "go", "build", "-o", dir+string(filepath.Separator), "../../cmd/lean/vxlint", "../../cmd/vxlint-typed")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	alone = filepath.Join(t.TempDir(), "vxlint")
	b, err := os.ReadFile(filepath.Join(dir, "vxlint"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alone, b, 0o700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "vxlint"), alone
}

func TestTypedEnginePlacementsGiveTheSameFindings(t *testing.T) {
	lean, alone := buildLean(t)
	env := []string{"XDG_CACHE_HOME=" + t.TempDir()}
	dir := materialize(t, map[string]string{"go.mod": goMod, "m.go": printfSource})
	args := []string{"-rules", "none", "-typed", "printf", "-no-cache", "."}
	want := run(t, dir, env, args...)
	if want.exit != 1 || !strings.Contains(want.stdout, "m.go:5:24") {
		t.Fatalf("in process: exit %d, stdout %q, stderr %s", want.exit, want.stdout, want.stderr)
	}
	same := func(name string, r result) {
		t.Helper()
		noCrash(t, r)
		if r.exit != want.exit || r.stdout != want.stdout {
			t.Errorf("%s: exit %d, stdout %q, want exit %d, stdout %q; stderr %s", name, r.exit, r.stdout, want.exit, want.stdout, r.stderr)
		}
	}
	same("full binary, subprocess", run(t, dir, env, append([]string{"-typed-engine", "subprocess"}, args...)...))
	same("full binary, subprocess from the environment", run(t, dir, append(env, "VXLINT_TYPED_ENGINE=subprocess"), args...))
	same("lean binary, auto", runBinary(t, lean, dir, env, args...))
	same("lean binary, executable from the config", runBinary(t, alone, materializeWith(t, dir, ".vxlint.yml", "typed-executable: "+filepath.Join(filepath.Dir(lean), "vxlint-typed")+"\n"), env, args...))
	t.Cleanup(func() { runBinary(t, lean, dir, env, "daemon", "-stop") })
	for i := range 2 {
		r := runBinary(t, lean, dir, env, append([]string{"-typed-engine", "daemon"}, args...)...)
		same("lean binary, daemon", r)
		if strings.Contains(r.stderr, "no vxlint daemon") {
			t.Errorf("daemon run %d fell back: %s", i, r.stderr)
		}
	}

	r := runBinary(t, alone, dir, []string{"PATH=" + t.TempDir()}, args...)
	if r.exit != 2 || !strings.Contains(r.stderr, "no typed engine") {
		t.Errorf("lean binary without vxlint-typed: exit %d, stderr %s", r.exit, r.stderr)
	}
	r = runBinary(t, lean, dir, env, append([]string{"-typed-engine", "inprocess"}, args...)...)
	if r.exit != 2 || !strings.Contains(r.stderr, "does not link the typed engine") {
		t.Errorf("lean binary in process: exit %d, stderr %s", r.exit, r.stderr)
	}
	r = run(t, dir, env, append([]string{"-typed-engine", "off"}, args...)...)
	if r.exit != 0 || r.stdout != "" || !strings.Contains(r.stderr, "typed: off") {
		t.Errorf("off: exit %d, stdout %q, stderr %s", r.exit, r.stdout, r.stderr)
	}
	r = run(t, dir, env, append([]string{"-typed-engine", "nope"}, args...)...)
	if r.exit != 2 || !strings.Contains(r.stderr, `unknown typed engine "nope"`) {
		t.Errorf("unknown engine: exit %d, stderr %s", r.exit, r.stderr)
	}
}

func materializeWith(t *testing.T, dir, name, body string) string {
	t.Helper()
	files := map[string]string{name: body}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(b)
	}
	return materialize(t, files)
}
