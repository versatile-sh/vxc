package conformance

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const changeDir = ".change/"

func applyChange(dir string, s *Scenario) error {
	for _, f := range s.Files {
		rel, ok := strings.CutPrefix(f.Name, changeDir)
		if !ok {
			continue
		}
		if gone, deleted := strings.CutSuffix(rel, ".deleted"); deleted {
			if err := os.Remove(filepath.Join(dir, filepath.FromSlash(gone))); err != nil {
				return err
			}
			continue
		}
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(path, f.Data, 0o600); err != nil {
			return err
		}
	}
	return os.RemoveAll(filepath.Join(dir, changeDir))
}

func testResults(o *Observation, exit int, stdout []byte) {
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var e struct{ Action, Package, ImportPath, Test string }
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			o.Lines = append(o.Lines, "not json "+sc.Text())
			continue
		}
		if e.Test != "" {
			if e.Action == "fail" && e.Package != "" {
				o.Lines = append(o.Lines, "fail "+e.Package+" "+e.Test)
			}
			continue
		}
		switch {
		case e.Action == "fail" && e.Package != "":
			o.Lines = append(o.Lines, "fail "+e.Package)
		case e.Action == "build-fail" && e.ImportPath != "":
			o.Lines = append(o.Lines, "build-fail "+e.ImportPath)
		}
	}
	switch exit {
	case 0:
		o.Class = Clean
	case 1:
		o.Class = Findings
	default:
		o.Class = Errored
	}
}

var profileFlags = []string{"-coverprofile=", "-cpuprofile=", "-memprofile="}

func profileLines(dir string, args []string) ([]string, error) {
	var out []string
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	for _, a := range args {
		for _, f := range profileFlags {
			name, ok := strings.CutPrefix(a, f)
			if !ok {
				continue
			}
			data, err := root.ReadFile(name)
			switch {
			case err != nil:
				return nil, fmt.Errorf("%s%s was not written: %w", f, name, err)
			case len(data) == 0:
				return nil, fmt.Errorf("%s%s is empty", f, name)
			case f == "-coverprofile=":
				out = append(out, fmt.Sprintf("%s%s sha256 %x", f, name, sha256.Sum256(data)))
			default:
				out = append(out, f+name+" written")
			}
		}
	}
	return out, nil
}

var testFlags = []string{"-json", "-count=1", "-timeout=20s"}

var textFlags = []string{"-count=1", "-timeout=20s"}

func textOrder(stdout []byte) string {
	var out []string
	for line := range strings.SplitSeq(string(stdout), "\n") {
		for _, p := range []string{"ok  \t", "FAIL\t", "?   \t"} {
			if rest, ok := strings.CutPrefix(line, p); ok && len(strings.Fields(rest)) > 0 {
				out = append(out, strings.Fields(rest)[0])
				break
			}
		}
	}
	return "order " + strings.Join(out, " ")
}

// Vxtest is the vxtest side: the scenario committed to a fresh repository, its .change/ files applied, then vxtest
// -since HEAD ./... with go test -json and the scenario's args (a hotplug one without --); observed are the exit class, the failing packages and tests and, for a profile flag, the file it wrote (a missing or empty one is an error).
func Vxtest(base []string, bin string) Side {
	return Side{
		Name:    "vxtest",
		Version: func(context.Context) (string, error) { return "vxtest (this checkout)", nil },
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			env := append(Env(base, s), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=c", "GIT_AUTHOR_EMAIL=c@example.com",
				"GIT_COMMITTER_NAME=c", "GIT_COMMITTER_EMAIL=c@example.com")
			s.Restore(dir)
			if err := os.RemoveAll(filepath.Join(dir, changeDir)); err != nil {
				return Observation{}, err
			}
			for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "base"}} {
				if r, err := command(ctx, dir, env, "git", args...); err != nil || r.exit != 0 {
					return Observation{}, fmt.Errorf("git %v: %w %s", args, err, r.stderr)
				}
			}
			if err := s.Materialise(dir); err != nil {
				return Observation{}, err
			}
			if err := applyChange(dir, s); err != nil {
				return Observation{}, err
			}
			granularity := "package"
			if slices.Contains(s.Tags, "granular") {
				granularity = "test"
			}
			args := append([]string{"-since", "HEAD", "-granularity", granularity, "./...", "--"}, append(testFlags, s.Args...)...)
			if slices.Contains(s.Tags, "hotplug") {
				args = append(append([]string{"-since", "HEAD", "-granularity", granularity}, append(testFlags, s.Args...)...), "./...")
			}
			r, err := command(ctx, dir, env, bin, args...)
			if err != nil {
				return Observation{}, err
			}
			o := Observation{Reason: strings.TrimSpace(string(r.stderr))}
			testResults(&o, r.exit, r.stdout)
			lines, err := profileLines(dir, s.Args)
			if err != nil {
				return Observation{}, err
			}
			o.Lines = append(o.Lines, lines...)
			if slices.Contains(s.Tags, "order") {
				text := append([]string{"-since", "HEAD", "-granularity", granularity}, append(textFlags, s.Args...)...)
				r, err := command(ctx, dir, env, bin, append(text, "./...")...)
				if err != nil {
					return Observation{}, err
				}
				o.Lines = append(o.Lines, textOrder(r.stdout))
				all, err := command(ctx, dir, env, bin, append([]string{"-all"}, append(append(textFlags, s.Args...), "./...")...)...)
				if err != nil {
					return Observation{}, err
				}
				o.Lines = append(o.Lines, allLine(all))
			}
			return o, nil
		},
	}
}

func allLine(r ran) string {
	return fmt.Sprintf("all exit %d %s", r.exit, strings.TrimPrefix(textOrder(r.stdout), "order "))
}

// GoTest is the go test side: the scenario with its .change/ files applied, every package run; observed as on the vxtest side.
func GoTest(base []string) Side {
	return Side{
		Name:    "go-test",
		Version: Pinned("go"),
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			if err := applyChange(dir, s); err != nil {
				return Observation{}, err
			}
			r, err := command(ctx, dir, Env(base, s), "go", append(append([]string{"test"}, testFlags...), append(s.Args, "./...")...)...)
			if err != nil {
				return Observation{}, err
			}
			o := Observation{Reason: strings.TrimSpace(string(r.stderr))}
			testResults(&o, r.exit, r.stdout)
			lines, err := profileLines(dir, s.Args)
			if err != nil {
				return Observation{}, err
			}
			o.Lines = append(o.Lines, lines...)
			if slices.Contains(s.Tags, "order") {
				r, err := command(ctx, dir, Env(base, s), "go", append(append([]string{"test"}, textFlags...), append(s.Args, "./...")...)...)
				if err != nil {
					return Observation{}, err
				}
				o.Lines = append(o.Lines, textOrder(r.stdout), allLine(r))
			}
			return o, nil
		},
	}
}
