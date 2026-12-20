package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var recordMigrateTuples = flag.Bool("record", false, "run golangci-lint 2.16.0 from PATH on every config vxc migrate must refuse as it does (migrate for version 1, run for version 2), and rewrite testdata/migratetuples.json")

const migrateTuplesGolden = "testdata/migratetuples.json"

type migrateTuple struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Config string `json:"config"`
	Peer   string `json:"peer,omitempty"`
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

var migrateTuples = []migrateTuple{
	{Name: "values", File: ".golangci.yml", Config: "run:\n  tests: nope\nlinters:\n  disable-all: true\n  enable: [gofmt]\nlinters-settings:\n  gofmt:\n    simplify: nope\n"},
	{Name: "empty-mapping", File: ".golangci.yml", Config: "run:\n  tests: {}\n  timeout: []\nlinters-settings:\n  dupl:\n    threshold: x\nissues:\n  max-issues-per-linter: z\n"},
	{Name: "empty-mapping-toml", File: ".golangci.toml", Config: "[run]\ntests = {}\ntimeout = []\n[linters-settings.dupl]\nthreshold = \"x\"\n[issues]\nmax-issues-per-linter = \"z\"\n"},
	{Name: "empty-mapping-json", File: ".golangci.json", Config: "{\"run\": {\"tests\": {}, \"timeout\": []}, \"linters-settings\": {\"dupl\": {\"threshold\": \"x\"}}, \"issues\": {\"max-issues-per-linter\": \"z\"}}\n"},
	{Name: "settings-not-a-mapping", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings: 5\n"},
	{Name: "root-only", File: ".golangci.yml", Config: "run:\n  tests: nope\nlinters:\n  disable-all: true\n  enable: [errcheck]\n"},
	{Name: "v2-formatters-enable-space-after-comma", File: ".golangci.yml", Peer: "run", Config: "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: \"gofmt, goimports\"\n"},
	{Name: "v2-formatters-enable-number", File: ".golangci.toml", Peer: "run", Config: "version = \"2\"\n[linters]\ndefault = \"none\"\n[formatters]\nenable = 9\n"},
	{Name: "v2-modules-download-mode", File: ".golangci.json", Peer: "run", Config: "{\"version\": \"2\", \"run\": {\"modules-download-mode\": \"nope\"}, \"linters\": {\"default\": \"none\", \"enable\": [\"errcheck\"]}}\n"},
	{Name: "v2-unknown-disabled-linter", File: ".golangci.yml", Peer: "run", Config: "version: \"2\"\nlinters:\n  disable: \"errcheck, govet\"\n"},
	{Name: "v2-version-false", File: ".golangci.yml", Peer: "run", Config: "version: false\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "v2-depguard-unclosed-brace", File: ".golangci.yml", Peer: "run", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [depguard]\n  settings:\n    depguard:\n      rules:\n        r: {files: ['**/{p.go'], allow: [fmt]}\n"},
	{Name: "v2-depguard-trailing-backslash", File: ".golangci.yml", Peer: "run", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [depguard]\n  settings:\n    depguard:\n      rules:\n        r: {files: ['**/p.go\\'], allow: [fmt]}\n"},
}

func migrateTupleDir(t *testing.T, c migrateTuple) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": "package m\n", c.File: c.Config} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestMigrateRefusesAConfigAsGolangciLint(t *testing.T) {
	if *recordMigrateTuples {
		recordMigrateTuplesPeer(t)
	}
	data, err := os.ReadFile(migrateTuplesGolden)
	if err != nil {
		t.Fatalf("%v: record it with go test . -run TestMigrateRefusesAConfigAsGolangciLint -record, golangci-lint 2.16.0 on PATH", err)
	}
	var golden []migrateTuple
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	for _, c := range migrateTuples {
		i := slices.IndexFunc(golden, func(g migrateTuple) bool { return g.Name == c.Name })
		if i < 0 || golden[i].Config != c.Config || golden[i].File != c.File || golden[i].Peer != c.Peer {
			t.Fatalf("%s: the recording is stale; rerun with -record", c.Name)
		}
		want := golden[i]
		t.Run(c.Name, func(t *testing.T) {
			if want.Exit == 0 {
				t.Fatalf("golangci-lint accepts %s; this table holds only configs it refuses", c.Name)
			}
			var out, errOut bytes.Buffer
			code := run([]string{"migrate", migrateTupleDir(t, c)}, strings.NewReader(""), &out, &errOut)
			if code != want.Exit || out.String() != want.Stdout || errOut.String() != want.Stderr {
				t.Errorf("golangci-lint 2.16.0 exits %d with\n%s\n%s\nvxc migrate exits %d with\n%s\n%s", want.Exit, want.Stdout, want.Stderr, code, out.String(), errOut.String())
			}
		})
	}
}

func recordMigrateTuplesPeer(t *testing.T) {
	t.Helper()
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Fatal(err)
	}
	version, err := exec.Command(bin, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("version 2.16.0 ")) {
		t.Fatalf("-record needs golangci-lint 2.16.0 on PATH, got %q %v", version, err)
	}
	out := make([]migrateTuple, 0, len(migrateTuples))
	for _, c := range migrateTuples {
		args := []string{"migrate"}
		if c.Peer == "run" {
			args = []string{"run", "./..."}
		}
		cmd := exec.Command(bin, args...)
		cmd.Dir = migrateTupleDir(t, c)
		cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir(), "NO_COLOR=1")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if ee := (*exec.ExitError)(nil); errors.As(err, &ee) {
			c.Exit = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		c.Stdout, c.Stderr = stdout.String(), stderr.String()
		out = append(out, c)
	}
	data, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(migrateTuplesGolden), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(migrateTuplesGolden, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}
