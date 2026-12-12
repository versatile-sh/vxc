package app_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os/exec"
	"strings"
	"testing"
)

const mixedTests = "package s\n\nimport \"testing\"\n\nfunc TestPass(t *testing.T) {}\n\nfunc TestSkip(t *testing.T) { t.Skip(\"later\") }\n\nfunc TestFail(t *testing.T) { t.Errorf(\"boom\") }\n"

func goTestOracle(t *testing.T, dir string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test"}, args...)...)
	cmd.Dir = dir
	cmd.Stdout = &out
	err := cmd.Run()
	if err == nil {
		return 0, out.String()
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return exit.ExitCode(), out.String()
}

func normalizeEvents(t *testing.T, stream string) map[string]string {
	t.Helper()
	out := map[string][]string{}
	sc := bufio.NewScanner(strings.NewReader(stream))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var ev map[string]any
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			t.Fatalf("bad event %q: %v", sc.Text(), err)
		}
		delete(ev, "Time")
		delete(ev, "Elapsed")
		if s, ok := ev["Output"].(string); ok {
			ev["Output"] = goTestTimes.ReplaceAllString(s, "T")
		}
		b, err := json.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		pkg, _ := ev["Package"].(string)
		out[pkg] = append(out[pkg], string(b))
	}
	joined := map[string]string{}
	for pkg, evs := range out {
		joined[pkg] = strings.Join(evs, "\n")
	}
	return joined
}

func TestAllMatchesGoTestStdoutAndExitCode(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"s/s.go": "package s\n", "s/s_test.go": mixedTests})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "mixed outcomes")
	for _, tc := range []struct {
		name  string
		flags []string
	}{
		{"text", []string{"-count=1"}},
		{"verbose", []string{"-count=1", "-v"}},
		{"json", []string{"-count=1", "-json"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantCode, want := goTestOracle(t, dir, append(append([]string{}, tc.flags...), "./...")...)
			gotCode, got, errOut := run(t, dir, append([]string{"-all", "./...", "--"}, tc.flags...)...)
			if wantCode != 1 || gotCode != wantCode {
				t.Fatalf("exit: go test %d vxtest %d stderr %q", wantCode, gotCode, errOut)
			}
			if tc.name == "json" {
				w, g := normalizeEvents(t, want), normalizeEvents(t, got)
				if !maps.Equal(w, g) {
					t.Fatalf("go test events\n%v\nvxtest events\n%v", w, g)
				}
				return
			}
			if w, g := goTestTimes.ReplaceAllString(want, "T"), goTestTimes.ReplaceAllString(got, "T"); w != g {
				t.Fatalf("go test printed\n%s\nvxtest printed\n%s\nstderr %q", w, g, errOut)
			}
		})
	}
}
