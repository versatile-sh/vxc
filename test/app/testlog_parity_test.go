package app_test

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func goTestCached(t *testing.T, dir, gocache string, pkgs []string) map[string]bool {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test"}, pkgs...)...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOCACHE="+gocache)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("go test: %v\n%s", err, out.String())
	}
	cached := map[string]bool{}
	for _, p := range pkgs {
		cached[p] = strings.Contains(out.String(), "ok  \t"+p+"\t(cached)")
	}
	return cached
}

func TestDefaultSpawnerKeyingMatchesGoTestCachedDecisions(t *testing.T) {
	env(t)
	t.Setenv("VXTEST_SPAWN", "")
	dir := t.TempDir()
	write(t, dir, spawner)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	gocache := t.TempDir()
	args := []string{"-all", "-cache", t.TempDir()}
	pkgs := []string{"example.com/s/s", "example.com/s/q"}
	both := func(name string) map[string]bool {
		code, out, errOut := run(t, dir, args...)
		if code != 0 {
			t.Fatalf("%s: vxtest code %d out %q err %q", name, code, out, errOut)
		}
		got := map[string]bool{}
		for _, p := range pkgs {
			got[p] = strings.Contains(out, "ok  \t"+p+"\t(cached)")
		}
		want := goTestCached(t, dir, gocache, pkgs)
		for _, p := range pkgs {
			if got[p] != want[p] {
				t.Fatalf("%s: %s cached by vxtest %v, by go test %v", name, p, got[p], want[p])
			}
		}
		return got
	}
	both("first run")
	if got := both("unchanged"); !got[pkgs[0]] || !got[pkgs[1]] {
		t.Fatalf("an unchanged tree must stay cached: %v", got)
	}
	steps := []struct {
		name  string
		files map[string]string
	}{
		{"a script the subprocess runs changes", map[string]string{"s/testdata/ok.sh": "echo changed\n"}},
		{"a file outside every package appears", map[string]string{"scripts/new.sh": "echo\n"}},
		{"a package no test binary links changes", map[string]string{"mdep/mdep.go": "package mdep\n\nfunc Run() { _ = 1 }\n"}},
		{"the spawner's own source changes", map[string]string{"s/s.go": "package s\n\nvar X = 1\n"}},
		{"another package changes", map[string]string{"q/q.go": "package q\n\nvar X = 1\n"}},
	}
	for _, s := range steps {
		write(t, dir, s.files)
		both(s.name)
		both(s.name + " again")
	}
}

func freshLine(out, pkg string) bool {
	return strings.Contains(out, "ok  \t"+pkg+"\t") && !strings.Contains(out, "ok  \t"+pkg+"\t(cached)")
}

func TestDefaultSelectedSpawnerMatchesGoTestCachedDecisions(t *testing.T) {
	env(t)
	t.Setenv("VXTEST_SPAWN", "")
	dir := t.TempDir()
	write(t, dir, spawner)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	gocache, cache := t.TempDir(), t.TempDir()
	const s = "example.com/s/s"
	if code, out, errOut := run(t, dir, "-all", "-cache", cache); code != 0 {
		t.Fatalf("warm run: code %d out %q err %q", code, out, errOut)
	}
	goTestCached(t, dir, gocache, []string{s})
	steps := []struct {
		name  string
		files map[string]string
	}{
		{"a script the subprocess runs changes", map[string]string{"s/testdata/ok.sh": "echo changed\n"}},
		{"a file outside every package appears", map[string]string{"scripts/new.sh": "echo\n"}},
		{"a package no test binary links changes", map[string]string{"mdep/mdep.go": "package mdep\n\nfunc Run() { _ = 1 }\n"}},
		{"the spawner's own source changes", map[string]string{"s/s.go": "package s\n\nvar X = 1\n"}},
	}
	for _, st := range steps {
		write(t, dir, st.files)
		code, out, errOut := run(t, dir, "-since", "HEAD", "-cache", cache)
		if code != 0 {
			t.Fatalf("%s: code %d out %q err %q", st.name, code, out, errOut)
		}
		want := !goTestCached(t, dir, gocache, []string{s})[s]
		if got := freshLine(out, s); got != want {
			t.Fatalf("%s: vxtest ran %s fresh %v, go test ran it fresh %v\nvxtest out: %q", st.name, s, got, want, out)
		}
	}
}

func TestStrictAndDefaultSpawnerKeyingDifferOnAFileOnlyAChildReads(t *testing.T) {
	for _, mode := range []string{"", "strict"} {
		t.Run("VXTEST_SPAWN="+mode, func(t *testing.T) {
			env(t)
			t.Setenv("VXTEST_SPAWN", mode)
			t.Setenv("VXTEST_SPAWNTRACE", "off")
			dir := t.TempDir()
			write(t, dir, spawner)
			git(t, dir, "init", "-q", "-b", "main")
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "base")
			args := []string{"-all", "-cache", t.TempDir()}
			if code, out, errOut := run(t, dir, args...); code != 0 {
				t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
			}
			write(t, dir, map[string]string{"s/testdata/ok.sh": "echo changed\n"})
			code, out, errOut := run(t, dir, args...)
			if code != 0 {
				t.Fatalf("second run: code %d out %q err %q", code, out, errOut)
			}
			cached := strings.Contains(out, "ok  \texample.com/s/s\t(cached)")
			if cached != (mode == "") {
				t.Fatalf("VXTEST_SPAWN=%q: spawner cached after a child-read file changed = %v\nout %q", mode, cached, out)
			}
		})
	}
}
