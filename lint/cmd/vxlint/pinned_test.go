package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const pinnedLoadGolden = "testdata/loaderrors-pinned.json"

type pinnedLoadCase struct {
	loadErrorCase
	Divergence     string `json:"divergence"`
	SkipValidation bool   `json:"skip_validation,omitempty"`
	Peer           string `json:"peer"`
	PeerExit       int    `json:"peer_exit"`
	PeerStdout     string `json:"peer_stdout"`
	PeerStderr     string `json:"peer_stderr"`
}

var pinnedLoadCases = []pinnedLoadCase{
	{loadErrorCase: loadErrorCase{Name: "version-twins-in-two-other-cases", File: ".golangci.yml", Config: "Version: \"1\"\nVERSION: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: 5\n"}, Divergence: "golangci-version-twins", Peer: "random"},
	{loadErrorCase: loadErrorCase{Name: "empty-literal-mapping-wins-a-collision", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: 5\n    dupl.threshold: {}\n"}, Divergence: "golangci-empty-literal-collision", Peer: "deterministic"},
	{loadErrorCase: loadErrorCase{Name: "mixed-key-yaml-mapping", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    17: ignored\n    dupl.threshold: 5\n"}, Divergence: "golangci-mixed-key-mapping", Peer: "deterministic"},
	{loadErrorCase: loadErrorCase{Name: "two-spellings-in-other-cases", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    Dupl: {threshold: 5}\n    DUPL: {threshold: nope}\n"}, Divergence: "golangci-case-twins-without-lowercase", Peer: "random"},
	{loadErrorCase: loadErrorCase{Name: "scalar-under-a-dotted-key", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl: 5\n    dupl.threshold: 9\n"}, Divergence: "golangci-scalar-and-dotted-key", Peer: "random"},
	{loadErrorCase: loadErrorCase{Name: "toml-dotted-key-then-its-table", File: ".golangci.toml", Config: "version = \"2\"\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n[linters.settings]\ndupl.threshold = 80\n[linters.settings.dupl]\n"}, Divergence: "golangci-toml-dotted-key-table", Peer: "deterministic"},
	{loadErrorCase: loadErrorCase{Name: "v1-key-in-two-case-spellings", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  dupl:\n    threshold: 5\nLINTERS-SETTINGS:\n  dupl:\n    threshold: 7\n"}, Divergence: "golangci-v1-schema", Peer: "deterministic"},
	{loadErrorCase: loadErrorCase{Name: "v1-version-null", File: ".golangci.yml", Config: "version: null\nlinters:\n  default: none\n  enable: [errcheck]\n"}, Divergence: "golangci-v1-schema", Peer: "deterministic"},
	{loadErrorCase: loadErrorCase{Name: "toml-time-precision-per-literal", File: ".golangci.toml", Config: "version = \"2\"\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n[linters.settings.dupl]\nthreshold = 2020-01-01T03:00:00.050\n[linters.settings.lll]\nline-length = 2020-01-02T03:00:00.05\n"}, Divergence: "golangci-toml-time-precision", Peer: "deterministic"},
	{loadErrorCase: loadErrorCase{Name: "v1-dotted-root-key-skip-validation", File: ".golangci.yml", Config: "run.tests: nope\nlinters:\n  disable-all: true\n  enable: [errcheck]\n"}, Divergence: "golangci-v1-dotted-root-key", Peer: "deterministic", SkipValidation: true},
}

var peerStatus = map[string]string{"random": "Status: random in golangci-lint;", "deterministic": "Status: deterministic on both sides"}

func TestPinnedGolangciLoadDivergencesHoldVxlintsOutcome(t *testing.T) {
	if *recordLoadErrors {
		recordPinnedLoadCases(t)
	}
	data, err := os.ReadFile(pinnedLoadGolden)
	if err != nil {
		t.Fatalf("%v: record it with go test . -run TestPinnedGolangciLoadDivergencesHoldVxlintsOutcome -record, golangci-lint 2.15.0 on PATH", err)
	}
	var golden []pinnedLoadCase
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(filepath.Join("..", "..", "DIVERGENCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range pinnedLoadCases {
		i := slices.IndexFunc(golden, func(g pinnedLoadCase) bool { return g.Name == c.Name })
		if i < 0 || golden[i].Config != c.Config || golden[i].File != c.File || golden[i].Divergence != c.Divergence || golden[i].Peer != c.Peer || golden[i].SkipValidation != c.SkipValidation {
			t.Fatalf("%s: the recording is stale; rerun with -record", c.Name)
		}
		want := golden[i]
		t.Run(c.Name, func(t *testing.T) {
			section := regexp.MustCompile(`(?m)^## ` + regexp.QuoteMeta(c.Divergence) + `\n\n(.*)$`).FindSubmatch(doc)
			if section == nil {
				t.Fatalf("lint/DIVERGENCES.md has no section %s", c.Divergence)
			}
			if !bytes.HasPrefix(section[1], []byte(peerStatus[c.Peer])) {
				t.Errorf("lint/DIVERGENCES.md %s must say %q: golangci-lint 2.15.0 is %s on this case", c.Divergence, peerStatus[c.Peer], c.Peer)
			}
			code, stdout, stderr := runVxlintOn(t, c.loadErrorCase)
			if code != want.Exit || stdout != want.Stdout || stderr != want.Stderr {
				t.Errorf("the pinned divergence %s changed: vxlint exited %d with\n%s\n%s\nit was pinned at %d with\n%s\n%s\nmatch golangci-lint 2.15.0 (%d with\n%s\n%s) and drop the pin, or pin the new outcome", c.Divergence, code, stdout, stderr, want.Exit, want.Stdout, want.Stderr, want.PeerExit, want.PeerStdout, want.PeerStderr)
			}
		})
	}
}

func recordPinnedLoadCases(t *testing.T) {
	t.Helper()
	run := peerRunner(t)
	var out []pinnedLoadCase
	for _, c := range pinnedLoadCases {
		dir := loadErrorTree(t, c.loadErrorCase)
		switch {
		case c.SkipValidation:
			c.PeerExit, c.PeerStdout, c.PeerStderr = run(dir, "migrate", "--skip-validation")
		case strings.HasPrefix(c.Name, "v1-"):
			c.PeerExit, c.PeerStdout, c.PeerStderr = run(dir, "migrate")
		}
		if c.PeerExit == 0 {
			c.PeerExit, c.PeerStdout, c.PeerStderr = run(dir, "run", "./...")
		}
		t.Run("vxlint-"+c.Name, func(t *testing.T) { c.Exit, c.Stdout, c.Stderr = runVxlintOn(t, c.loadErrorCase) })
		out = append(out, c)
	}
	data, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pinnedLoadGolden, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}
