package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"vxc.versatile.sh/cmd/vxc/agentskill"
)

var (
	flagLine    = regexp.MustCompile(`^\s+-([A-Za-z0-9][A-Za-z0-9_.-]*)`)
	inlineCode  = regexp.MustCompile("`([^`\n]+)`")
	subshell    = regexp.MustCompile(`\$\([^)]*\)`)
	flagName    = regexp.MustCompile(`^[A-Za-z]`)
	commandHead = regexp.MustCompile(`(?:^|[\s/"'(=])(vxc (?:lint migrate|fmt migrate|lint|fmt|test|migrate|agent install|agent print|agent pick)|vxlint migrate|vxfmt migrate|vxlint|vxfmt|vxtest)(?:\s|$)`)
)

var helpArgs = map[string][]string{
	"vxc lint": {"lint", "-h"}, "vxlint": {"lint", "-h"},
	"vxc lint migrate": {"lint", "migrate", "-h"}, "vxlint migrate": {"lint", "migrate", "-h"},
	"vxc fmt": {"fmt", "-h"}, "vxfmt": {"fmt", "-h"},
	"vxc fmt migrate": {"fmt", "migrate", "-h"}, "vxfmt migrate": {"fmt", "migrate", "-h"},
	"vxc test": {"test", "-h"}, "vxtest": {"test", "-h"},
	"vxc migrate":       {"migrate", "-h"},
	"vxc agent install": {"agent", "install", "-h"},
	"vxc agent print":   {"agent", "print", "-h"},
	"vxc agent pick":    {"agent", "pick", "-h"},
}

var standaloneFlags = map[string][]string{"vxlint": {"version"}, "vxfmt": {"version"}, "vxtest": {"version"}}

func helpFlags(t *testing.T, command string) []string {
	t.Helper()
	var out, errOut bytes.Buffer
	run(helpArgs[command], strings.NewReader(""), &out, &errOut)
	var flags []string
	sc := bufio.NewScanner(strings.NewReader(out.String() + errOut.String()))
	for sc.Scan() {
		if m := flagLine.FindStringSubmatch(sc.Text()); m != nil {
			flags = append(flags, m[1])
		}
	}
	if len(flags) == 0 {
		t.Fatalf("%v printed no flags:\n%s%s", helpArgs[command], out.String(), errOut.String())
	}
	return append(flags, append([]string{"h", "help"}, standaloneFlags[command]...)...)
}

type skillCommand struct {
	file, command string
	flags         []string
}

func skillCommands(t *testing.T) []skillCommand {
	t.Helper()
	var found []skillCommand
	skill := agentskill.FS()
	err := fs.WalkDir(skill, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") && !strings.HasSuffix(p, ".yml") {
			return err
		}
		data, err := fs.ReadFile(skill, p)
		if err != nil {
			return err
		}
		for _, snippet := range snippets(string(data), strings.HasSuffix(p, ".yml")) {
			for segment := range strings.FieldsFuncSeq(subshell.ReplaceAllString(snippet, "x"), func(r rune) bool { return r == '|' || r == ';' || r == '&' }) {
				loc := commandHead.FindStringSubmatchIndex(segment)
				if loc == nil {
					continue
				}
				command := segment[loc[2]:loc[3]]
				c := skillCommand{file: p, command: command}
				for _, tok := range strings.Fields(segment[loc[3]:]) {
					if tok == "--" {
						break
					}
					if strings.HasPrefix(tok, "-") && len(tok) > 1 && tok[1] != ' ' {
						name, _, _ := strings.Cut(strings.TrimLeft(tok, "-"), "=")
						name = strings.TrimRight(name, ".,:)`\"'")
						if name != "" && flagName.MatchString(name) {
							c.flags = append(c.flags, name)
						}
					}
				}
				found = append(found, c)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func snippets(text string, yaml bool) []string {
	if yaml {
		return strings.Split(text, "\n")
	}
	var out []string
	inFence := false
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			out = append(out, line)
			continue
		}
		for _, m := range inlineCode.FindAllStringSubmatch(line, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

func pendingFlags(t *testing.T) map[string]string {
	t.Helper()
	pending := map[string]string{}
	data, err := fs.ReadFile(agentskill.FS(), "references/pending-flags.txt")
	if err != nil {
		return pending
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		if len(f) < 3 {
			t.Fatalf("pending-flags.txt: %q needs <command> <flag> <pull request>", line)
		}
		pending[strings.Join(f[:len(f)-2], " ")+" -"+f[len(f)-2]] = f[len(f)-1]
	}
	return pending
}

func TestSkillNamesOnlyFlagsTheToolsHave(t *testing.T) {
	commands := skillCommands(t)
	if len(commands) < 20 {
		t.Fatalf("found only %d tool commands in the skill; the extraction is broken", len(commands))
	}
	known := map[string][]string{}
	pending := pendingFlags(t)
	for _, c := range commands {
		if known[c.command] == nil {
			known[c.command] = helpFlags(t, c.command)
		}
		for _, f := range c.flags {
			key := c.command + " -" + f
			_, waiting := pending[key]
			if !slices.Contains(known[c.command], f) && !waiting {
				t.Errorf("%s names %s, which %v does not list", c.file, key, helpArgs[c.command])
			}
		}
	}
	for key, pr := range pending {
		command, flag, _ := strings.Cut(key, " -")
		if known[command] == nil {
			known[command] = helpFlags(t, command)
		}
		if slices.Contains(known[command], flag) {
			t.Errorf("pending-flags.txt: %s exists now (%s); drop the line", key, pr)
		}
	}
}

func TestSkillFrontmatterFollowsTheSpec(t *testing.T) {
	data, err := fs.ReadFile(agentskill.FS(), "SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "---\nname: "+agentskill.Name+"\n") {
		t.Fatalf("SKILL.md must open with name: %s", agentskill.Name)
	}
	front, _, ok := strings.Cut(text[4:], "\n---\n")
	if !ok {
		t.Fatal("SKILL.md has no closing frontmatter line")
	}
	for line := range strings.SplitSeq(front, "\n") {
		if desc, ok := strings.CutPrefix(line, "description: "); ok && len(desc) > 1024+2 {
			t.Fatalf("description has %d characters; the spec allows 1024", len(desc)-2)
		}
	}
	if n := strings.Count(text, "\n"); n > 500 {
		t.Fatalf("SKILL.md has %d lines; keep it under 500", n)
	}
}

func TestAgentInstallIsIdempotentAndKeepsEdits(t *testing.T) {
	repo := t.TempDir()
	install := func(args ...string) (int, string) {
		var out, errOut bytes.Buffer
		code := run(append([]string{"agent", "install", "-dir", repo}, args...), strings.NewReader(""), &out, &errOut)
		return code, out.String()
	}
	if code, out := install(); code != 0 || !strings.Contains(out, "0 unchanged") {
		t.Fatalf("first install: exit %d\n%s", code, out)
	}
	for _, dir := range []string{".agents/skills/vx-setup", ".claude/skills/vx-setup"} {
		skill, err := os.ReadFile(filepath.Join(repo, dir, "SKILL.md"))
		if err != nil || !strings.Contains(string(skill), "vxc-version: ") {
			t.Fatalf("%s/SKILL.md has no version stamp: %v", dir, err)
		}
		st, err := os.Stat(filepath.Join(repo, dir, "bin", "vx-detect"))
		if err != nil || st.Mode().Perm()&0o100 == 0 {
			t.Fatalf("%s/bin/vx-detect is not executable: %v", dir, err)
		}
	}
	if code, out := install(); code != 0 || !strings.Contains(out, " 0 written") {
		t.Fatalf("second install wrote again: exit %d\n%s", code, out)
	}
	edited := filepath.Join(repo, ".agents/skills/vx-setup/tools/vxfmt.md")
	if err := os.WriteFile(edited, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := install(); code != 1 || !strings.Contains(out, "kept because they were edited") {
		t.Fatalf("install over an edit: exit %d\n%s", code, out)
	}
	if got, _ := os.ReadFile(edited); string(got) != "mine\n" {
		t.Fatalf("the edit was overwritten: %q", got)
	}
	if code, out := install("-force"); code != 0 {
		t.Fatalf("install -force: exit %d\n%s", code, out)
	}
	if got, _ := os.ReadFile(edited); string(got) == "mine\n" {
		t.Fatal("-force kept the edit")
	}
}

func TestAgentInstallRemovesFilesTheSkillDropped(t *testing.T) {
	target := filepath.Join(t.TempDir(), "vx-setup")
	files := map[string][]byte{"SKILL.md": []byte("a"), "old.md": []byte("b")}
	if _, err := installInto(target, files, "v1", false, false); err != nil {
		t.Fatal(err)
	}
	delete(files, "old.md")
	res, err := installInto(target, files, "v2", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.removed, []string{"old.md"}) {
		t.Fatalf("removed %v, want old.md", res.removed)
	}
	if _, err := os.Stat(filepath.Join(target, "old.md")); !os.IsNotExist(err) {
		t.Fatalf("old.md still exists: %v", err)
	}
}

func TestAgentInstallDryRunWritesNothing(t *testing.T) {
	repo := t.TempDir()
	var out, errOut bytes.Buffer
	if code := run([]string{"agent", "install", "-dir", repo, "-agents", "claude", "-dry-run"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if entries, _ := os.ReadDir(repo); len(entries) != 0 {
		t.Fatalf("dry run wrote %v", entries)
	}
}

func TestAgentPrint(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"agent", "print"}, strings.NewReader(""), &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "---\nname: vx-setup") {
		t.Fatalf("print: exit %d, %q", code, out.String()[:min(60, out.Len())])
	}
	out.Reset()
	if code := run([]string{"agent", "print", "nope.md"}, strings.NewReader(""), &out, &errOut); code != 2 {
		t.Fatalf("print of a missing file: exit %d", code)
	}
}

func pickIn(t *testing.T, repo, input string, terminal bool, args ...string) (int, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := agentPick(t.Context(), append([]string{"-repo", repo}, args...), strings.NewReader(input), &out, &errOut, terminal)
	return code, out.String() + errOut.String()
}

func goRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestAgentPickFlags(t *testing.T) {
	repo := goRepo(t)
	if code, out := pickIn(t, repo, "", false, "-tools", "bench,vxlint", "-mode", "evaluate"); code != 5 || !strings.Contains(out, "confirmed false") {
		t.Fatalf("unconfirmed choice: exit %d\n%s", code, out)
	}
	if code, _ := pickIn(t, repo, "", false, "-read"); code != 5 {
		t.Fatalf("read of an unconfirmed choice: exit %d", code)
	}
	if code, out := pickIn(t, repo, "", false, "-all", "-driver", "agent", "-yes"); code != 0 {
		t.Fatalf("everything: exit %d\n%s", code, out)
	}
	code, out := pickIn(t, repo, "", false, "-read")
	var c setupChoice
	if code != 0 || json.Unmarshal([]byte(out), &c) != nil {
		t.Fatalf("read: exit %d\n%s", code, out)
	}
	if c.Scope != "everything" || c.Driver != "agent" || c.Mode != "fast" || !slices.Equal(c.Tools, []string{"vxlint", "vxfmt", "vxtest"}) {
		t.Fatalf("saved %+v", c)
	}
	for _, bad := range [][]string{{"-tools", "golangci"}, {"-all", "-tools", "vxlint"}, {"-tools", "vxlint", "-mode", "slow"}, {"-tools", "vxlint", "-driver", "bot"}} {
		if code, out := pickIn(t, repo, "", false, bad...); code != 2 {
			t.Errorf("%v: exit %d\n%s", bad, code, out)
		}
	}
	if code, _ := pickIn(t, repo, "", false); code != 2 {
		t.Errorf("no terminal and no flags: exit %d, want 2", code)
	}
}

func TestAgentPickOffersOnlyWhatFits(t *testing.T) {
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "package.json"), []byte(`{"devDependencies":{"jest":"30"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, tool := range offeredTools(repo) {
		ids = append(ids, tool.ID)
	}
	if !slices.Equal(ids, []string{"vtc", "shinsoku", "pipeline", "bench"}) {
		t.Fatalf("a Jest-only repository is offered %v", ids)
	}
	if code, out := pickIn(t, repo, "", false, "-tools", "vxlint"); code != 2 || !strings.Contains(out, "does not fit") {
		t.Fatalf("vxlint on a Jest repository: exit %d\n%s", code, out)
	}
	if code, _ := pickIn(t, t.TempDir(), "", false, "-all"); code != 2 {
		t.Fatalf("an empty folder: exit %d, want 2", code)
	}
}

func TestAgentPickEverythingInstallsNothingExtra(t *testing.T) {
	for _, id := range everythingIDs(offeredTools(goRepo(t))) {
		if id == "shinsoku" || id == "bench" || id == "vxaudit" || id == "vxprof" || id == "vtc" || id == "pipeline" || id == "test-audit" {
			t.Errorf("everything includes %s, which installs nothing or raises runner minutes", id)
		}
	}
	jest := t.TempDir()
	if err := os.WriteFile(filepath.Join(jest, "package.json"), []byte(`{"devDependencies":{"jest":"30"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := everythingIDs(offeredTools(jest)); !slices.Equal(got, []string{"vtc"}) {
		t.Errorf("everything on a Jest-only repository = %v, want [vtc]", got)
	}
}

func TestAgentPickReportsBadInputAndEndOfInput(t *testing.T) {
	repo := goRepo(t)
	code, out := pickIn(t, repo, "x\n", true)
	if code != 1 || !strings.Contains(out, "stopped; nothing saved") {
		t.Errorf("an unknown scope answer: exit %d\n%s", code, out)
	}
	code, out = pickIn(t, repo, "e\nzzz\n", true)
	if code != 1 || !strings.Contains(out, `"zzz" is not an option`) {
		t.Errorf("a bad mode then end of input: exit %d\n%s", code, out)
	}
	if code, _ := pickIn(t, goRepo(t), "", true); code != 1 {
		t.Errorf("end of input at the first question: exit %d, want 1", code)
	}
	if code, out := pickIn(t, goRepo(t), "", false, "-tools", "vxlint", "-yes"); code != 0 || !strings.Contains(out, "next:") {
		t.Errorf("a saved choice must print the next step: exit %d\n%s", code, out)
	}
}

func TestAgentPickInteractive(t *testing.T) {
	repo := goRepo(t)
	code, out := pickIn(t, repo, "g\n1 3 9\n3\n\n2\n2\ny\n", true)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "[x]  1 vxlint") || !strings.Contains(out, "[ ]  3 vxtest") {
		t.Fatalf("the checkbox list does not show the ticks:\n%s", out)
	}
	data, err := os.ReadFile(filepath.Join(repo, setupPath))
	if err != nil {
		t.Fatal(err)
	}
	var c setupChoice
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.Tools, []string{"vxlint", "test-audit"}) || c.Mode != "explained" || c.Driver != "agent" || !c.Confirmed || c.Scope != "granular" {
		t.Fatalf("saved %+v", c)
	}
	if code, _ := pickIn(t, goRepo(t), "e\n1\n1\nn\n", true); code != 1 {
		t.Fatalf("a no at the confirm: exit %d, want 1", code)
	}
}
