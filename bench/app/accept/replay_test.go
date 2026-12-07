package accept

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type allRun struct {
	stdout, stderr, summary, report string
	code                            int
}

func runAll(t *testing.T, root string, env map[string]string, self string, flags ...string) allRun {
	t.Helper()
	var out, errb bytes.Buffer
	args := append([]string{"all", "-root", root, "-date", "2026-01-02"}, flags...)
	code := Main(context.Background(), args, Env{
		Getenv: func(k string) string { return env[k] }, Now: time.Now, Out: &out, Err: &errb, Executable: self,
	})
	r := allRun{stdout: out.String(), stderr: errb.String(), code: code}
	if code == 2 {
		return r
	}
	dir := filepath.Join(root, "accept", "results", "2026-01-02")
	for name, dst := range map[string]*string{"summary.json": &r.summary, "report.md": &r.report} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		*dst = string(b)
	}
	return r
}

type replayFixture struct {
	root, cache, ran, trapped string
	env                       map[string]string
}

func newReplayFixture(t *testing.T, f *cliFixture) *replayFixture {
	t.Helper()
	r := &replayFixture{root: t.TempDir(), cache: f.cache, ran: f.cache + ".ran", trapped: filepath.Join(t.TempDir(), "started")}
	if err := os.Rename(f.cache, r.ran); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(r.ran) })
	if err := os.MkdirAll(r.cache, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"repos.jsonl", "causes.jsonl", "known-differences.jsonl"} {
		b, err := os.ReadFile(filepath.Join(f.root, "accept", name))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(r.root, "accept", name), string(b))
	}
	traps := t.TempDir()
	trap := "echo \"$0 $*\" >> '" + r.trapped + "'\nexit 99\n"
	for _, name := range []string{"go", "git", "gcc", "g++", "cp", "golangci-lint", "vxc", "vxlint", "vxfmt"} {
		writeExec(t, filepath.Join(traps, name), trap)
	}
	r.env = map[string]string{
		"ACCEPT_CACHE": r.cache, "ACCEPT_VXC_BIN": traps, "ACCEPT_VXC_COMMIT": "abc123",
		"ACCEPT_GOLANGCI": filepath.Join(traps, "golangci-lint"), "PATH": traps,
	}
	return r
}

func (r *replayFixture) copyOutputs(t *testing.T, sides ...string) {
	t.Helper()
	for _, side := range sides {
		b, err := os.ReadFile(filepath.Join(r.ran, "out", slug("o/n"), side+".json"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(r.cache, "out", slug("o/n"), side+".json"), string(b))
	}
}

func (r *replayFixture) noProcess(t *testing.T) {
	t.Helper()
	if b, err := os.ReadFile(r.trapped); err == nil {
		t.Errorf("-replay started a process: %s", b)
	}
	if _, err := os.Stat(filepath.Join(r.cache, "repos")); err == nil {
		t.Error("-replay made a clone")
	}
}

func TestReplayAssemblesTheRunFromCachedOutputsAlone(t *testing.T) {
	for _, failed := range []bool{false, true} {
		name := "clean"
		if failed {
			name = "failed golangci side"
		}
		t.Run(name, func(t *testing.T) {
			f := newCLIFixture(t)
			if failed {
				writeFile(t, f.failMark, "")
			}
			fenv := map[string]string{
				"ACCEPT_CACHE": f.cache, "ACCEPT_VXC_BIN": f.bin, "ACCEPT_VXC_COMMIT": "abc123",
				"ACCEPT_GOLANGCI": f.golangci, "PATH": f.path(),
			}
			want := runAll(t, f.root, fenv, f.self)
			if want.code == 2 {
				t.Fatalf("vxaccept all exited 2: %s", want.stderr)
			}
			r := newReplayFixture(t, f)
			r.copyOutputs(t, allSides...)
			got := runAll(t, r.root, r.env, f.self, "-replay")
			if got.code != want.code || got.stdout != want.stdout {
				t.Fatalf("-replay exit %d stdout %q, want exit %d stdout %q; stderr %s", got.code, got.stdout, want.code, want.stdout, got.stderr)
			}
			if got.summary != want.summary {
				t.Errorf("-replay summary differs from the run that wrote the outputs: %s", lineDiff(got.summary, want.summary))
			}
			if got.report != want.report {
				t.Errorf("-replay report differs from the run that wrote the outputs: %s", lineDiff(got.report, want.report))
			}
			if strings.Contains(got.stderr, ": running ") {
				t.Errorf("-replay ran a side: %s", got.stderr)
			}
			r.noProcess(t)
		})
	}
}

func TestReplayFailsWithoutRunning(t *testing.T) {
	cases := []struct {
		name  string
		flags []string
		setup func(t *testing.T, f *cliFixture, r *replayFixture)
		want  string
	}{
		{"missing output", []string{"-replay"}, func(t *testing.T, f *cliFixture, r *replayFixture) {
			t.Helper()
			r.copyOutputs(t, SideGolangci, SideReadthrough)
		}, "-replay: no " + SideMigrate + " output at "},
		{"output of another commit", []string{"-replay"}, func(t *testing.T, f *cliFixture, r *replayFixture) {
			t.Helper()
			r.copyOutputs(t, allSides...)
			path := filepath.Join(r.cache, "out", slug("o/n"), SideReadthrough+".json")
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, path, strings.Replace(string(b), f.commit, "0000000", 1))
		}, "want " + SideReadthrough + " of o/n at " + "COMMIT"},
		{"with -reuse", []string{"-replay", "-reuse"}, func(t *testing.T, f *cliFixture, r *replayFixture) {
			t.Helper()
			r.copyOutputs(t, allSides...)
		}, "-replay excludes -reuse and -reuse-failed"},
		{"with -reuse-failed", []string{"-replay", "-reuse-failed"}, func(t *testing.T, f *cliFixture, r *replayFixture) {
			t.Helper()
			r.copyOutputs(t, allSides...)
		}, "-replay excludes -reuse and -reuse-failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newCLIFixture(t)
			f.one()
			r := newReplayFixture(t, f)
			c.setup(t, f, r)
			got := runAll(t, r.root, r.env, f.self, c.flags...)
			want := strings.ReplaceAll(c.want, "COMMIT", f.commit)
			if got.code != 2 || !strings.Contains(got.stderr, want) {
				t.Errorf("exit %d stderr %q, want exit 2 and %q", got.code, got.stderr, want)
			}
			if _, err := os.Stat(filepath.Join(r.root, "accept", "results")); err == nil {
				t.Error("a failed -replay wrote results")
			}
			r.noProcess(t)
		})
	}
}
