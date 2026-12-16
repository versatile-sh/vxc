package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"vxc.versatile.sh/cmd/vxc/agentskill"
)

var (
	modulePath = regexp.MustCompile("`((?:tools|pipeline|bench|tests|references|bin)/[A-Za-z0-9_./-]+)`")
	scriptPath = regexp.MustCompile(`<skill-dir>/(bin/[A-Za-z0-9_./-]+)`)
	mdLink     = regexp.MustCompile(`\]\(([^)#]+)(?:#[^)]*)?\)`)
	scheme     = regexp.MustCompile(`^[a-z]+:`)
	pinLine    = regexp.MustCompile(`(?m)^(VXC_SHA|VTC_SHA)=[0-9a-f]{40}$`)
)

func skillMarkdown(t *testing.T) map[string]string {
	t.Helper()
	docs := map[string]string{}
	err := fs.WalkDir(agentskill.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		data, err := fs.ReadFile(agentskill.FS(), p)
		docs[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) < 10 {
		t.Fatalf("found %d markdown files in the skill, want the whole skill", len(docs))
	}
	return docs
}

func inSkill(p string) bool {
	_, err := fs.Stat(agentskill.FS(), path.Clean(p))
	return err == nil
}

func TestSkillModulesStayInShape(t *testing.T) {
	for p, text := range skillMarkdown(t) {
		if p != "SKILL.md" && strings.HasPrefix(text, "---") {
			t.Errorf("%s: a module has no frontmatter, only SKILL.md does", p)
		}
		if n := strings.Count(text, "\n"); n > 125 && !strings.HasPrefix(p, "references/") {
			t.Errorf("%s: %d lines, move detail to references/", p, n)
		}
	}
}

func TestSkillPathsAndLinksResolve(t *testing.T) {
	for p, text := range skillMarkdown(t) {
		for _, m := range modulePath.FindAllStringSubmatch(text, -1) {
			if strings.HasSuffix(m[1], "/") || strings.Contains(m[1], "*") {
				continue
			}
			if !inSkill(m[1]) {
				t.Errorf("%s: `%s` does not exist in the skill", p, m[1])
			}
		}
		for _, m := range scriptPath.FindAllStringSubmatch(text, -1) {
			if !inSkill(m[1]) {
				t.Errorf("%s: <skill-dir>/%s does not exist", p, m[1])
			}
		}
		for _, m := range mdLink.FindAllStringSubmatch(text, -1) {
			if scheme.MatchString(m[1]) {
				continue
			}
			if !inSkill(path.Join(path.Dir(p), m[1])) {
				t.Errorf("%s: dangling link %s", p, m[1])
			}
		}
	}
}

func TestSkillPinsAreFullCommits(t *testing.T) {
	data, err := fs.ReadFile(agentskill.FS(), "references/pins.env")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(pinLine.FindAllString(string(data), -1)); got != 2 {
		t.Fatalf("references/pins.env holds %d of VXC_SHA and VTC_SHA as 40-character commits, want 2", got)
	}
}

func TestSkillShipsNoCompiledFiles(t *testing.T) {
	_ = fs.WalkDir(agentskill.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && (strings.HasSuffix(p, ".pyc") || d.Name() == "__pycache__") {
			t.Errorf("%s: compiled files do not belong in the skill", p)
		}
		return err
	})
}

var testDirs = []string{".agents/skills", ".claude/skills"}

func TestPointerIsIdempotentAndKeepsTheRest(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "AGENTS.md", "# Project\n\nRules.\n")
	write(t, dir, ".github/copilot-instructions.md", "a\r\nb\r\n")
	first, err := writePointers(dir, nil, testDirs, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].action != "updated" || first[1].action != "updated" {
		t.Fatalf("first run = %v, want AGENTS.md and copilot updated and nothing created", first)
	}
	body := read(t, dir, "AGENTS.md")
	if !strings.HasPrefix(body, "# Project\n\nRules.\n\n"+pointerBegin) || strings.Count(body, pointerBegin) != 1 {
		t.Fatalf("AGENTS.md =\n%s", body)
	}
	crlf := read(t, dir, ".github/copilot-instructions.md")
	if strings.Count(crlf, "\n") != strings.Count(crlf, "\r\n") {
		t.Fatalf("a CRLF file must stay CRLF: %q", crlf)
	}
	again, err := writePointers(dir, nil, testDirs, false)
	if err != nil || again[0].action != "unchanged" || again[1].action != "unchanged" || read(t, dir, "AGENTS.md") != body {
		t.Fatalf("second run = %v, %v; want unchanged", again, err)
	}
	stale := strings.Replace(body, pointerText(testDirs), "old text", 1) + "after\n"
	write(t, dir, "AGENTS.md", stale)
	if _, err := writePointers(dir, nil, testDirs, false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "AGENTS.md"); got != body+"after\n" {
		t.Fatalf("a rerun must replace only the block:\n%s", got)
	}
	for _, f := range []string{"CLAUDE.md", "GEMINI.md", ".cursor/rules/vxc.mdc"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s was created without -create", f)
		}
	}
}

func TestPointerCreatesOnlyWhatIsAsked(t *testing.T) {
	dir := t.TempDir()
	res, err := writePointers(dir, []string{".cursor/rules/vxc.mdc"}, testDirs, true)
	if err != nil || len(res) != 1 || res[0].action != "created" {
		t.Fatalf("dry run = %v, %v", res, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".cursor")); err == nil {
		t.Fatal("-dry-run wrote a file")
	}
	if _, err := writePointers(dir, []string{".cursor/rules/vxc.mdc"}, testDirs, false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, ".cursor/rules/vxc.mdc"); !strings.HasPrefix(got, cursorHeader+pointerBegin) {
		t.Fatalf("cursor rule =\n%s", got)
	}
}

func TestPointerRefusesABrokenMarker(t *testing.T) {
	dir := t.TempDir()
	broken := "x\n" + pointerBegin + "\nuser text\n"
	write(t, dir, "CLAUDE.md", broken)
	write(t, dir, "AGENTS.md", "# a\n")
	res, err := writePointers(dir, nil, testDirs, false)
	if err == nil || read(t, dir, "CLAUDE.md") != broken {
		t.Fatalf("a broken marker must be kept and reported: %v, %v", res, err)
	}
	if !strings.Contains(read(t, dir, "AGENTS.md"), pointerBegin) {
		t.Fatal("a broken file must not stop the others")
	}
}

func TestPointerNamesOnlyTheInstalledSkillFolders(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "AGENTS.md", "# a\n")
	var out, errb bytes.Buffer
	if code := agent(context.Background(), []string{"install", "-dir", dir, "-agents", "claude"}, strings.NewReader(""), &out, &errb); code != 0 {
		t.Fatalf("install = %d: %s", code, errb.String())
	}
	body := read(t, dir, "AGENTS.md")
	if !strings.Contains(body, ".claude/skills/vx-setup") || strings.Contains(body, ".agents/skills") {
		t.Errorf("the pointer must cite only the installed folder:\n%s", body)
	}
}

func TestAgentInstallWritesThePointer(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "AGENTS.md", "# a\n")
	var out, errb bytes.Buffer
	if code := agent(context.Background(), []string{"install", "-dir", dir}, strings.NewReader(""), &out, &errb); code != 0 {
		t.Fatalf("install = %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "instructions AGENTS.md: updated") || !strings.Contains(read(t, dir, "AGENTS.md"), pointerBegin) {
		t.Fatalf("install did not write the pointer:\n%s", out.String())
	}
	out.Reset()
	if code := agent(context.Background(), []string{"install", "-dir", dir, "-create", "nope.md"}, strings.NewReader(""), &out, &errb); code != 2 {
		t.Fatalf("an unknown -create file = %d, want 2", code)
	}
	empty := t.TempDir()
	if code := agent(context.Background(), []string{"install", "-dir", empty, "-instructions=false"}, strings.NewReader(""), &out, &errb); code != 0 || strings.Contains(out.String(), "instructions") {
		t.Fatalf("-instructions=false = %d:\n%s", code, out.String())
	}
}

func TestAgentPickExcludesStateFromALinkedWorktree(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	main := goRepo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "go.mod"},
		{"-c", "user.name=x", "-c", "user.email=x@x", "commit", "-q", "-m", "x"},
		{"worktree", "add", "-q", "--detach", wt},
	} {
		if out, err := exec.Command(git, append([]string{"-C", main}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if code, out := pickIn(t, wt, "", false, "-tools", "vxlint", "-yes"); code != 0 {
		t.Fatalf("pick in a linked worktree = %d:\n%s", code, out)
	}
	ex, err := exec.Command(git, "-C", wt, "rev-parse", "--git-path", "info/exclude").Output()
	if err != nil {
		t.Fatal(err)
	}
	p := strings.TrimSpace(string(ex))
	if !filepath.IsAbs(p) {
		p = filepath.Join(wt, p)
	}
	data, err := os.ReadFile(filepath.Clean(p))
	if err != nil || !strings.Contains(string(data), ".versatile/") {
		t.Fatalf("info/exclude of the worktree lacks .versatile/: %v\n%s", err, data)
	}
}

func skillScripts(t *testing.T) (string, string) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not on PATH")
	}
	dir := t.TempDir()
	var out, errb bytes.Buffer
	if code := agent(context.Background(), []string{"install", "-dir", dir, "-agents", "agents", "-instructions=false"}, strings.NewReader(""), &out, &errb); code != 0 {
		t.Fatalf("install = %d: %s", code, errb.String())
	}
	return py, filepath.Join(dir, ".agents", "skills", agentskill.Name, "bin")
}

func script(t *testing.T, py, bin, name string, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, py, append([]string{"-I", filepath.Join(bin, name)}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return code, out.String(), errb.String()
}

func TestSkillAgentDocsScript(t *testing.T) {
	py, bin := skillScripts(t)
	dir := t.TempDir()
	write(t, dir, "AGENTS.md", "# Project\n")
	var bodies []string
	for _, tools := range []string{"vxlint,vxtest", "vxlint,vxtest", "vxfmt"} {
		if code, _, e := script(t, py, bin, "vx-agent-docs", "--repo", dir, "--tools", tools); code != 0 {
			t.Fatalf("vx-agent-docs --tools %s = %d: %s", tools, code, e)
		}
		bodies = append(bodies, read(t, dir, "AGENTS.md"))
	}
	if bodies[0] != bodies[1] {
		t.Error("vx-agent-docs is not idempotent")
	}
	if strings.Contains(bodies[2], "vxlint") || strings.Count(bodies[2], "vx-setup:begin") != 1 {
		t.Error("vx-agent-docs left stale lines or a second block")
	}
	write(t, dir, "CLAUDE.md", "x\n<!-- vx-setup:begin\nuser text\n")
	if code, _, _ := script(t, py, bin, "vx-agent-docs", "--repo", dir, "--tools", "vxlint"); code != 3 || read(t, dir, "CLAUDE.md") != "x\n<!-- vx-setup:begin\nuser text\n" {
		t.Errorf("vx-agent-docs must refuse a broken marker and write nothing, got exit %d", code)
	}
	if err := os.Remove(filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "AGENTS.md", "# a\r\nb\r\n")
	script(t, py, bin, "vx-agent-docs", "--repo", dir, "--tools", "vxlint")
	if b := read(t, dir, "AGENTS.md"); strings.Count(b, "\n") != strings.Count(b, "\r\n") {
		t.Error("vx-agent-docs must keep CRLF files CRLF")
	}
	write(t, dir, "AGENTS.md", "# a\n")
	script(t, py, bin, "vx-agent-docs", "--repo", dir, "--tools", "vxtest", "--test-cmd", "vxtest -all ./... -- -race")
	if strings.Contains(read(t, dir, "AGENTS.md"), "change can affect") {
		t.Error("vx-agent-docs must not promise selection when the test command runs every package")
	}
	code, _, _ := script(t, py, bin, "vx-agent-docs", "--repo", dir, "--tools", "vxlint,vxfmt", "--keep-old", "golangci-lint --fix", "--check-cmd", "vxfmt -l ./...")
	if b := read(t, dir, "AGENTS.md"); code != 0 || !strings.Contains(b, "Exception: golangci-lint --fix") || !strings.Contains(b, "`vxfmt -l ./...`") {
		t.Error("vx-agent-docs must write --keep-old and --check-cmd")
	}
	if code, _, _ := script(t, py, bin, "vx-agent-docs", "--repo", dir, "--tools", "vxlint", "--keep-old", "a\nb"); code != 2 {
		t.Errorf("vx-agent-docs must refuse a newline in a command, got exit %d", code)
	}
}

func TestSkillDetectAndCoverageScripts(t *testing.T) {
	py, bin := skillScripts(t)
	dir := t.TempDir()
	write(t, dir, "package.json", `{"scripts": {"test": "kcd-scripts test"}}`)
	write(t, dir, "jest.config.js", "module.exports = {}\n")
	write(t, dir, "src/__tests__/a.js", "\n")
	_, out, e := script(t, py, bin, "vx-detect", "--json", dir)
	var detected struct {
		Kind string `json:"kind"`
		JS   []struct {
			Runners   []string       `json:"runners"`
			TestFiles map[string]int `json:"test_files"`
		} `json:"js"`
	}
	if err := json.Unmarshal([]byte(out), &detected); err != nil {
		t.Fatalf("vx-detect: %v: %s", err, e)
	}
	if len(detected.JS) == 0 || strings.Join(detected.JS[0].Runners, ",") != "jest" || detected.JS[0].TestFiles["jest"] != 1 {
		t.Errorf("vx-detect must find Jest through its config file and count __tests__ files: %s", out)
	}
	if code, _, e := script(t, py, bin, "lint-coverage", "--linters", "govet,staticcheck,nosuchlinter", dir); code != 3 || !strings.Contains(e, "nosuchlinter") {
		t.Errorf("lint-coverage must flag a linter missing from the coverage list, got exit %d", code)
	}
	if code, out, _ := script(t, py, bin, "lint-coverage", "--linters", "govet,staticcheck,gofmt", dir); code != 0 || strings.Contains(strings.Split(out, "counts")[0], "gofmt") {
		t.Errorf("lint-coverage must pass known linters and hide formatters, got exit %d", code)
	}
	if _, out, _ := script(t, py, bin, "lint-coverage", "--linters", "govet,staticcheck", dir); !strings.Contains(out, "-rules none -typed govet,staticcheck,unused") {
		t.Error("lint-coverage must suggest the vxlint command with unused added for staticcheck")
	}
	gomod := t.TempDir()
	write(t, gomod, "go.mod", "module x\n")
	if _, out, _ := script(t, py, bin, "vx-detect", "--json", gomod); !strings.Contains(out, `"kind": "go"`) {
		t.Errorf("vx-detect must print kind go for a Go module: %s", out)
	}
}

func TestSkillBenchReportWithoutAFileIsAMessage(t *testing.T) {
	py, bin := skillScripts(t)
	code, _, e := script(t, py, bin, "vx-bench", "report", "--before", "a", "--after", "b", "--out", filepath.Join(t.TempDir(), "none.jsonl"))
	if code != 2 || strings.Contains(e, "Traceback") || !strings.Contains(e, "does not exist") {
		t.Errorf("report on a missing file = exit %d, %q; want exit 2 and a message", code, e)
	}
}

func TestSkillFetchScriptRefusesBadInput(t *testing.T) {
	_, bin := skillScripts(t)
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not on PATH")
	}
	for _, args := range [][]string{{"vxfmt", t.TempDir(), "zz"}, {"nosuch", t.TempDir()}} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		err := exec.CommandContext(ctx, sh, append([]string{filepath.Join(bin, "fetch-vxc-binary")}, args...)...).Run()
		cancel()
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 2 {
			t.Errorf("fetch-vxc-binary %v = %v, want exit 2", args, err)
		}
		if entries, _ := os.ReadDir(args[1]); len(entries) != 0 {
			t.Errorf("fetch-vxc-binary %v wrote %d entries", args, len(entries))
		}
	}
}

func TestSkillTestAuditSaysNoLongTestsWhenMeasuredFast(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	dir := t.TempDir()
	body := "package m\n\nimport \"testing\"\n\nfunc TestBig(t *testing.T) {\n" + strings.Repeat("\t_ = 1\n", 80) + "}\n"
	write(t, dir, "m_test.go", body)
	write(t, dir, "events.json", `{"Action":"pass","Package":"example.com/m","Test":"TestBig","Elapsed":0.01}`+"\n"+`{"Action":"pass","Package":"example.com/m","Elapsed":0.5}`+"\n")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := func(args ...string) string {
		out, err := exec.CommandContext(ctx, goBin, append([]string{"run", "./agentskill/vx-setup/bin/test-audit"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("test-audit %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	measured := run("-json", filepath.Join(dir, "events.json"), dir)
	if strings.Contains(measured, "TestBig") || !strings.Contains(measured, "No long tests") {
		t.Errorf("a 0.01 s test must not be a cut candidate and the audit must say so:\n%s", measured)
	}
	if unmeasured := run(dir); !strings.Contains(unmeasured, "TestBig") || strings.Contains(unmeasured, "No long tests") {
		t.Errorf("without a measurement the 80-line test stays a candidate:\n%s", unmeasured)
	}
}

func write(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
