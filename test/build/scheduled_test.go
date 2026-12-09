package build_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

func scheduledBuild(t *testing.T, f fixture, dir string, objs *build.Objects, in build.Instrument) (string, error) {
	t.Helper()
	environ := env(t)
	pkg := fixturePackage(f, dir)
	b, err := build.ResolveScheduled(t.Context(), pkg.Dir, environ, in, []build.Package{pkg}, objs)
	if err != nil {
		return "", err
	}
	defer b.Close()
	bin := filepath.Join(t.TempDir(), "scheduled.test")
	err = build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: t.TempDir(), Env: environ, Instrument: in, Batch: b, Objects: objs})
	return bin, err
}

func TestAScheduledTestBinaryBehavesLikeTheOneGoTestBuilds(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			dir := setup(t, f)
			ref := goTestBinary(t, filepath.Join(dir, "p"))
			bin, err := scheduledBuild(t, f, dir, build.NewObjects(t.TempDir(), time.Now), build.Instrument{NoDWARF: true, Ldflags: build.PackageFlags{"-s -w"}})
			if f.name == "a-dependency-of-the-external-test-imports-the-package" {
				if !errors.Is(err, build.ErrUnsupported) {
					t.Fatalf("got %v, want ErrUnsupported", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			sameBehaviour(t, ref, bin, filepath.Join(dir, "p"))
		})
	}
}

func TestAScheduledBuildNeverReusesAStaleDependency(t *testing.T) {
	f := fixture{name: "stale", goVersion: "1.27", files: map[string]string{
		"q/q.go":      "package q\n\nconst V = 1\n",
		"p/p.go":      "package p\n\nimport \"example.com/m/q\"\n\nconst W = q.V\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) { t.Log(\"w\", W) }\n",
	}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}
	dir := setup(t, f)
	objs := build.NewObjects(t.TempDir(), time.Now)
	for _, v := range []string{"1", "2", "1"} {
		if err := os.WriteFile(filepath.Join(dir, "q", "q.go"), []byte("package q\n\nconst V = "+v+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		bin, err := scheduledBuild(t, f, dir, objs, build.Instrument{})
		if err != nil {
			t.Fatal(err)
		}
		if _, out := runBinary(t, bin, filepath.Join(dir, "p"), "-test.v=true"); !strings.Contains(out, "w "+v) {
			t.Fatalf("q.V = %s, the binary printed:\n%s", v, out)
		}
	}
}

func TestAScheduledBuildKeepsItsCompilesInTheCacheAndNothingElse(t *testing.T) {
	f := fixtures[1]
	dir := setup(t, f)
	cache := t.TempDir()
	if _, err := scheduledBuild(t, f, dir, build.NewObjects(cache, time.Now), build.Instrument{}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(cache)
	if err != nil {
		t.Fatal(err)
	}
	slots := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".work-") {
			t.Errorf("the work directory %s outlived the batch", e.Name())
		}
		if e.IsDir() {
			slots++
		}
	}
	if slots < 20 {
		t.Errorf("the cache holds %d packages, want the standard library closure of testing", slots)
	}
}

func TestAScheduledBuildNamesWhyItFallsBack(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		in    build.Instrument
		want  string
	}{
		{"race", nil, build.Instrument{Race: true}, "-race"},
		{"coverage", nil, build.Instrument{Cover: &build.Cover{Mode: "set"}}, "coverage"},
		{"trimpath", nil, build.Instrument{Trimpath: true}, "-trimpath"},
		{"gcflags", nil, build.Instrument{Gcflags: build.PackageFlags{"all=-N"}}, "-gcflags"},
		{"embed in a dependency", map[string]string{"q/q.go": "package q\n\nimport _ \"embed\"\n\n//go:embed a.txt\nvar A string\n", "q/a.txt": "a\n", "p/p.go": "package p\n\nimport _ \"example.com/m/q\"\n"}, build.Instrument{}, "embedded files"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"p/p.go": "package p\n", "p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"}
			for k, v := range tc.files {
				files[k] = v
			}
			f := fixture{goVersion: "1.27", files: files, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}
			_, err := scheduledBuild(t, f, setup(t, f), nil, tc.in)
			if !errors.Is(err, build.ErrUnsupported) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want ErrUnsupported naming %q", err, tc.want)
			}
		})
	}
}
