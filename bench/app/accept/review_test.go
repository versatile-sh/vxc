package accept

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func failedSide(name string) Side {
	s := newSide(name, Repo{Repo: "o/n", Commit: "c"})
	s.Steps = []Step{{Name: "lint", Exit: 3}}
	s.Lint.Exit = 3
	s.Lint.Errors = []string{"context loading failed"}
	return s
}

func TestEqualFailuresAreNotIdentical(t *testing.T) {
	c, err := Compare(failedSide(SideGolangci), failedSide(SideReadthrough), nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Verdict != verdictDifferent || c.Classes[classExit] != 2 {
		t.Fatalf("verdict %s classes %v, want both failures reported", c.Verdict, c.Classes)
	}
	ok := newSide(SideMigrate, Repo{Repo: "o/n"})
	ok.Steps = []Step{{Name: "fmt", Exit: 2}}
	if f := Failures(ok); len(f) != 1 {
		t.Fatalf("a fmt step that exits 2 is a failure: %q", f)
	}
}

func TestMissingGolangciOutputIsAnError(t *testing.T) {
	l := Lint{Exit: 1}
	readGolangciOutput(&l, filepath.Join(t.TempDir(), "absent.json"), t.TempDir())
	if len(l.Errors) != 1 || !strings.Contains(l.Errors[0], "without its JSON output") {
		t.Fatalf("errors %q", l.Errors)
	}
}

func TestUncapGolangciHandlesNullEmptyAndTOML(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{".golangci.yml": "version: \"2\"\nissues:\n", "empty.yml": ""} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := uncapGolangci(p); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b, _ := os.ReadFile(p)
		if !strings.Contains(string(b), "max-same-issues: 0") || !strings.Contains(string(b), "max-issues-per-linter: 0") {
			t.Fatalf("%s: caps not written:\n%s", name, b)
		}
	}
	if _, err := uncapGolangci(filepath.Join(dir, ".golangci.toml")); err == nil {
		t.Fatal("a TOML config was left capped without an error")
	}
}

func TestReadthroughIgnoresMigrateNotes(t *testing.T) {
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	change := newSide(SideReadthrough, Repo{Repo: "o/n"})
	change.Notes = []Note{{Tool: "vxlint", Linter: "revive", Status: "partial"}}
	base.Lint.Findings = []Finding{finding("a.go", 1, 1, "wrapcheck", "x"), finding("a.go", 2, 1, "revive", "y")}
	c, err := Compare(base, change, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Classes[classMissing] != 2 || c.Classes[classMissingLinter] != 0 || c.Classes[classIgnoredKey] != 0 {
		t.Fatalf("classes %v, want two missing-finding", c.Classes)
	}
}

func TestCheckConfigRefusesAConfigDiscoveryWouldNotRead(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{".golangci.yml", ".golangci.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkConfig(dir, ".golangci.yml"); err != nil {
		t.Fatal(err)
	}
	if err := checkConfig(dir, ".golangci.yaml"); err == nil {
		t.Fatal(".golangci.yaml accepted though .golangci.yml comes first")
	}
	if err := checkConfig(dir, ".config/lint/.golangci.yml"); err == nil {
		t.Fatal("a config below the root accepted")
	}
}

func TestReadthroughFormatterFindingsCountOncePerFile(t *testing.T) {
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	base.Fmt.Ran = true
	change := newSide(SideReadthrough, Repo{Repo: "o/n"})
	base.Lint.FormatterFindings = []Finding{finding("a.go", 1, 1, "gofumpt", "File is not properly formatted"), finding("a.go", 9, 1, "gofumpt", "other")}
	change.Lint.FormatterFindings = []Finding{finding("a.go", 3, 1, "gofumpt", "File is not `gofumpt`-ed")}
	c, err := Compare(base, change, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Classes[classFormatter] != 0 || c.Matched != 0 {
		t.Fatalf("classes %v matched %d", c.Classes, c.Matched)
	}
}

func TestKnownExitCodeMatchesTheDetail(t *testing.T) {
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	change := newSide(SideMigrate, Repo{Repo: "o/n"})
	base.Lint.Exit, change.Lint.Exit = 0, 1
	known := []Known{{Repo: "*", Linter: "*", Kind: classExit, Match: `lint exit 0 \(golangci-lint\) vs 1`, Reason: "r", Link: "lint/DIVERGENCES.md#x"}}
	c, err := Compare(base, change, known)
	if err != nil {
		t.Fatal(err)
	}
	if c.Classes[classKnown] != 1 {
		t.Fatalf("classes %v", c.Classes)
	}
}

func TestBeginResetsTheRepositoryEnvAndIsolatesTheLintCache(t *testing.T) {
	h := &harness{cache: "/c", getenv: func(string) string { return "" }}
	h.begin(SideGolangci, Repo{Env: map[string]string{"GOFLAGS": "-mod=mod"}})
	h.begin("vxc", Repo{})
	env := h.toolEnv()
	if slices.Contains(env, "GOFLAGS=-mod=mod") || !slices.Contains(env, "GOLANGCI_LINT_CACHE=/c/golangci-cache/vxc-migrate") || !slices.Contains(env, "GOOS=") {
		t.Fatalf("env %q", env)
	}
}

func TestLintCacheFollowsTheGolangciBinary(t *testing.T) {
	h := &harness{cache: "/c", getenv: func(string) string { return "" }}
	h.golangciKey = "0123456789ab"
	h.begin(SideGolangci, Repo{})
	if env := h.toolEnv(); !slices.Contains(env, "GOLANGCI_LINT_CACHE=/c/golangci-cache/0123456789ab/golangci") {
		t.Fatalf("env %q", env)
	}
}

func TestReuseSkipsFailedAndChangedRuns(t *testing.T) {
	r := Repo{Commit: "c", Env: map[string]string{"GOFLAGS": "-mod=mod"}}
	good := newSide(SideGolangci, r)
	good.GoVersion, good.Overrides = "go1.27.3", envOverrides(r)
	if !reusable(good, r, "go1.27.3", false) {
		t.Fatal("a clean matching run was not reused")
	}
	if reusable(good, r, "go1.27.4", false) || reusable(good, Repo{Commit: "c"}, "go1.27.3", false) {
		t.Fatal("a run with another Go or env was reused")
	}
	bad := good
	bad.Lint.Errors = []string{"timeout"}
	if reusable(bad, r, "go1.27.3", false) {
		t.Fatal("a failed run was reused")
	}
	if !reusable(bad, r, "go1.27.3", true) {
		t.Fatal("-reuse-failed did not reuse a failed run of the same commit and tools")
	}
	if reusable(bad, Repo{Commit: "other", Env: r.Env}, "go1.27.3", true) {
		t.Fatal("-reuse-failed reused a failed run of another commit")
	}
}

func TestReuseKeepsAMigrateSideThatSetGOFLAGSFromTheConfig(t *testing.T) {
	r := Repo{Commit: "c", Config: ".golangci.yml"}
	s := newSide(SideMigrate, r)
	s.GoVersion = "go1.27.3"
	s.Overrides = []string{"vxc.yml max-same-issues 0 (kept)", "env GOFLAGS=-mod=readonly (run.modules-download-mode of .golangci.yml; a vxc.yml cannot carry it)"}
	if !reusable(s, r, "go1.27.3", false) {
		t.Fatal("a vxc-migrate side whose GOFLAGS came from run.modules-download-mode was not reused")
	}
	withEnv := Repo{Commit: "c", Config: ".golangci.yml", Env: map[string]string{"GOFLAGS": "-mod=mod"}}
	if reusable(s, withEnv, "go1.27.3", false) {
		t.Fatal("a side run without the env of accept/repos.jsonl was reused")
	}
	s.Overrides = append(s.Overrides, envOverrides(withEnv)...)
	if !reusable(s, withEnv, "go1.27.3", false) {
		t.Fatal("a side with both the config and the accept/repos.jsonl env was not reused")
	}
}

func TestIsGeneratedFollowsTheLaxRule(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]bool{
		"// Code generated by tool. DO NOT EDIT.\n\npackage p\n":                                                      true,
		"//go:build !ignore\n\n// Code generated by tool. DO NOT EDIT.\n\npackage p\n":                                true,
		"\xef\xbb\xbf// Code generated by tool. DO NOT EDIT.\n\npackage p\n":                                          true,
		"// Code generated DO NOT EDIT.\n\npackage p\n":                                                               true,
		"// code generated by tool. do not edit.\n\npackage p\n":                                                      true,
		"/* Do not edit: generated by script. */\n\npackage p\n":                                                      true,
		"// Autogenerated file by easyjson.\n\npackage p\n":                                                           true,
		"/*\n * Generated by: Swagger Codegen (https://github.com/swagger-api/swagger-codegen.git)\n */\npackage p\n": true,
		"package p // Code generated by tool. DO NOT EDIT.\n":                                                         true,
		"package p\n\n// Code generated by tool. DO NOT EDIT.\n\nimport \"fmt\"\n":                                    true,
		"package p\n\nimport \"fmt\"\n\n// Code generated by tool. DO NOT EDIT.\n":                                    false,
		"package p\n\nvar x = 1 // Code generated by tool. DO NOT EDIT.\n":                                            false,
		"// Package p maps codes; edit it with care.\npackage p\n":                                                    false,
		"// Package p does things.\npackage p\n":                                                                      false,
		"not go":                                                                                                      false,
		"":                                                                                                            false,
	}
	i := 0
	for src, want := range cases {
		i++
		p := filepath.Join(dir, strings.Repeat("f", i)+".go")
		if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := isGenerated(p); got != want {
			t.Errorf("%q: generated %v, want %v", src, got, want)
		}
	}
}

func TestUncapReadsTheYAMLNotItsLayout(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "vxc.yml")
	if err := os.WriteFile(cfg, []byte("lint:\n    max-same-issues: 3 # default\n    max-issues-per-linter: 50\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	notes, err := uncap(cfg)
	if err != nil || len(notes) != 2 {
		t.Fatalf("notes %q err %v", notes, err)
	}
	b, _ := os.ReadFile(cfg)
	if strings.Contains(string(b), "3") || strings.Contains(string(b), "50") {
		t.Fatalf("caps left:\n%s", b)
	}
}

func TestChangesReadsUnusualFileNames(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git is not on PATH: the harness needs it")
	}
	dir := t.TempDir()
	name := "café.go"
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, name), []byte("package p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "x")
	if err := os.WriteFile(filepath.Join(dir, name), []byte("package p\n\nvar x int\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := &harness{cache: t.TempDir(), getenv: func(string) string { return "" }, now: time.Now}
	f, err := h.changes(context.Background(), dir, 0)
	if err != nil || len(f.Changed) != 1 || f.Changed[0].File != name {
		t.Fatalf("changes %+v err %v", f, err)
	}
}

func TestNewHarnessResolvesASymlinkedCache(t *testing.T) {
	root, real := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "accept"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "accept", "repos.jsonl"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	h, err := newHarness(root, Env{Getenv: func(k string) string {
		if k == "ACCEPT_CACHE" {
			return link
		}
		return ""
	}, Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(real)
	if h.cache != want {
		t.Fatalf("cache %s, want %s", h.cache, want)
	}
}

func TestNothingToMigrateIsANoteNotAFailure(t *testing.T) {
	st := Step{Name: "vxfmt migrate", Exit: 1}
	notes, err := migrateNotes("vxfmt", st, nil)
	if err != nil || len(notes) != 1 {
		t.Fatalf("notes %v err %v", notes, err)
	}
	s := newSide(SideMigrate, Repo{})
	s.Steps = []Step{st}
	if f := Failures(s); len(f) != 0 {
		t.Fatalf("failures %q", f)
	}
	if _, err := migrateNotes("vxfmt", Step{Name: "vxfmt migrate", Exit: 2}, nil); err == nil {
		t.Fatal("exit 2 accepted")
	}
}

func TestPrebuiltToolsSkipTheBuild(t *testing.T) {
	bin := t.TempDir()
	for _, n := range vxcBinaries {
		if err := os.WriteFile(filepath.Join(bin, n), []byte("#!/bin/sh\necho "+n+" 1.0\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"ACCEPT_VXC_BIN": bin}
	h := &harness{root: t.TempDir(), cache: t.TempDir(), now: time.Now, getenv: func(k string) string { return env[k] }}
	if _, err := h.build(context.Background()); err == nil || !strings.Contains(err.Error(), "ACCEPT_VXC_COMMIT") {
		t.Fatalf("without a commit: err %v", err)
	}
	env["ACCEPT_VXC_COMMIT"] = "abc123"
	tools, err := h.build(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tools.commit != "abc123" || tools.vxlint.Version != "vxlint 1.0 (commit abc123)" || tools.vxfmt.Path != filepath.Join(bin, "vxfmt") {
		t.Fatalf("tools %+v", tools)
	}
	s := Side{Side: SideMigrate, Tools: []Tool{tools.vxc, tools.vxlint, tools.vxfmt}}
	if !h.sameTools(context.Background(), s) {
		t.Fatal("a side run with the prebuilt tools is not reusable with them")
	}
	if err := os.Remove(filepath.Join(bin, "vxfmt")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.build(context.Background()); err == nil || !strings.Contains(err.Error(), "must hold") {
		t.Fatalf("with a missing tool: err %v", err)
	}
}

func TestToolRecordsTheGoThatBuiltIt(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{root: t.TempDir(), cache: t.TempDir(), now: time.Now, getenv: func(string) string { return "" }}
	tl, err := h.tool(context.Background(), "self", self, "-test.run=^$")
	if err != nil {
		t.Fatal(err)
	}
	if tl.Go != runtime.Version() {
		t.Fatalf("go %q, want %s", tl.Go, runtime.Version())
	}
}

func TestGivenGolangciWarnsOnAToolchainSkew(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "golangci-lint")
	script := "#!/bin/sh\necho 'golangci-lint has version " + golangciVersion + " built with go1.0 from x on y'\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	h := &harness{root: t.TempDir(), cache: t.TempDir(), now: time.Now, log: &log, getenv: func(k string) string {
		if k == "ACCEPT_GOLANGCI" {
			return bin
		}
		return ""
	}}
	tl, err := h.golangciTool(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tl.Go != "" || h.golangciDir != filepath.Dir(bin) {
		t.Fatalf("tool %+v, dir %s", tl, h.golangciDir)
	}
	if !strings.Contains(log.String(), "was built with an unknown Go, the run uses go") {
		t.Fatalf("log %q", log.String())
	}
}

func TestGolangciBuildTakesOnlyTheToolchainFromTheRepositoryEnv(t *testing.T) {
	h := &harness{cache: t.TempDir(), getenv: func(string) string { return "" }}
	h.begin(SideGolangci, Repo{Env: map[string]string{"GOFLAGS": "-mod=mod", "GOTOOLCHAIN": "go1.27.4", "CGO_ENABLED": "0"}})
	env := h.golangciBuildEnv("/bin-dir")
	if slices.Contains(env, "GOFLAGS=-mod=mod") || slices.Contains(env, "CGO_ENABLED=0") || env[len(env)-1] != "GOTOOLCHAIN=go1.27.4" || !slices.Contains(env, "GOBIN=/bin-dir") {
		t.Fatalf("env %q", env)
	}
}

func TestModulesModeReadsRunModulesDownloadMode(t *testing.T) {
	dir := t.TempDir()
	for body, want := range map[string]string{
		"version: \"2\"\nrun:\n  modules-download-mode: vendor\n": "vendor",
		"{\"run\": {\"modules-download-mode\": \"readonly\"}}":    "readonly",
		"version: \"2\"\nrun:\n  timeout: 5m\n":                   "",
		"":                                                        "",
	} {
		p := filepath.Join(dir, ".golangci.yml")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := modulesMode(p); got != want {
			t.Fatalf("%q: got %q want %q", body, got, want)
		}
	}
	if got := modulesMode(filepath.Join(dir, "missing.yml")); got != "" {
		t.Fatalf("missing config: %q", got)
	}
}
