package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/config"
	"vxc.versatile.sh/cmd/vxc/agentskill"
)

const agentUsage = `usage: vxc agent install [-dir repo | -user] [-agents agents,claude] [-instructions=false] [-create f,...] [-dry-run] [-force]
       vxc agent print [-list] [file]
       vxc agent pick [-repo dir] [-all | -tools a,b] [-mode m] [-driver user|agent] [-yes]
       vxc agent pick -menu-json | -summary -tools a,b | -read

install writes the vx-setup skill of this vxc into .agents/skills (Codex, Copilot, Gemini CLI, Cursor) and
.claude/skills (Claude Code), and a short pointer to it into the instruction files the repository already
has (AGENTS.md, CLAUDE.md, GEMINI.md, .github/copilot-instructions.md, .cursor/rules/vxc.mdc). print writes a file of the skill to stdout. pick records which tools to set up.
`

const installManifest = ".vxc-install.json"

var agentDirs = map[string]string{"agents": ".agents/skills", "claude": ".claude/skills"}

func agent(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, agentUsage)
		return 2
	}
	switch args[0] {
	case "install":
		return agentInstall(args[1:], stdout, stderr)
	case "print":
		return agentPrint(args[1:], stdout, stderr)
	case "pick":
		return agentPick(ctx, args[1:], stdin, stdout, stderr, readsTerminal(stdin))
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, agentUsage)
		return 0
	default:
		fmt.Fprintf(stderr, "vxc agent: unknown command %q\n\n%s", args[0], agentUsage)
		return 2
	}
}

func agentPrint(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("vxc agent print", flag.ContinueOnError)
	flags.SetOutput(stderr)
	list := flags.Bool("list", false, "list the files of the skill")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	skill := agentskill.FS()
	if *list {
		names, err := skillFiles(skill)
		if err != nil {
			fmt.Fprintln(stderr, "vxc agent print:", err)
			return 2
		}
		for _, n := range names {
			fmt.Fprintln(stdout, n)
		}
		return 0
	}
	name := "SKILL.md"
	if flags.NArg() > 0 {
		name = path.Clean(filepath.ToSlash(flags.Arg(0)))
	}
	data, err := readSkillFile(skill, name)
	if err != nil {
		fmt.Fprintf(stderr, "vxc agent print: %s is not a file of the skill; vxc agent print -list names them\n", name)
		return 2
	}
	_, _ = stdout.Write(data)
	return 0
}

func readSkillFile(skill fs.FS, name string) ([]byte, error) {
	data, err := fs.ReadFile(skill, name)
	if err != nil {
		return nil, err
	}
	if name == "SKILL.md" {
		return stampVersion(data, version()), nil
	}
	return data, nil
}

func skillFiles(skill fs.FS) ([]string, error) {
	var names []string
	err := fs.WalkDir(skill, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			names = append(names, p)
		}
		return nil
	})
	sort.Strings(names)
	return names, err
}

func stampVersion(skillMD []byte, v string) []byte {
	text := string(skillMD)
	if !strings.HasPrefix(text, "---\n") {
		return skillMD
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return skillMD
	}
	end += 4
	return []byte(text[:end] + "\nmetadata:\n  vxc-version: " + strconv.Quote(v) + text[end:])
}

type manifest struct {
	Vxc   string            `json:"vxc"`
	Files map[string]string `json:"files"`
}

type installResult struct {
	wrote, same, kept, removed []string
}

func agentInstall(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("vxc agent install", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", ".", "repository to install the skill into")
	user := flags.Bool("user", false, "install into the home folder (~/.agents/skills, ~/.claude/skills) instead of a repository")
	agents := flags.String("agents", "agents,claude", "where to write, comma separated: agents (.agents/skills: Codex, Copilot, Gemini CLI, Cursor), claude (.claude/skills: Claude Code)")
	dryRun := flags.Bool("dry-run", false, "print what would change and write nothing")
	force := flags.Bool("force", false, "replace files of the skill that were edited after the last install")
	pointer := flags.Bool("instructions", true, "write a short pointer to the skill into the instruction files that already exist (not with -user)")
	create := flags.String("create", "", "comma-separated instruction files to create when missing ("+strings.Join(instructionFiles, ", ")+")")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprint(stderr, agentUsage)
		return 2
	}
	root := *dir
	if *user {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(stderr, "vxc agent install:", err)
			return 2
		}
		root = home
	} else if st, err := os.Stat(root); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "vxc agent install: %s is not a directory\n", root)
		return 2
	}
	var targets, skillDirs []string
	for a := range strings.SplitSeq(*agents, ",") {
		a = strings.TrimSpace(a)
		rel, ok := agentDirs[a]
		if !ok {
			fmt.Fprintf(stderr, "vxc agent install: unknown agent folder %q (agents, claude)\n", a)
			return 2
		}
		target := filepath.Join(root, filepath.FromSlash(rel), agentskill.Name)
		if !slices.Contains(targets, target) {
			targets = append(targets, target)
			skillDirs = append(skillDirs, rel)
		}
	}
	files, err := renderSkill(agentskill.FS(), version())
	if err != nil {
		fmt.Fprintln(stderr, "vxc agent install:", err)
		return 2
	}
	var createList []string
	for c := range strings.SplitSeq(*create, ",") {
		if c = strings.TrimSpace(c); c == "" {
			continue
		}
		if !slices.Contains(instructionFiles, c) {
			fmt.Fprintf(stderr, "vxc agent install: -create takes %s, not %q\n", strings.Join(instructionFiles, ", "), c)
			return 2
		}
		createList = append(createList, c)
	}
	if *user && len(createList) > 0 {
		fmt.Fprintln(stderr, "vxc agent install: -create needs a repository, not -user")
		return 2
	}
	kept := false
	for _, target := range targets {
		res, err := installInto(target, files, version(), *force, *dryRun)
		if err != nil {
			fmt.Fprintln(stderr, "vxc agent install:", err)
			return 2
		}
		verb := "installed"
		if *dryRun {
			verb = "would install"
		}
		fmt.Fprintf(stdout, "%s vx-setup %s in %s: %d written, %d unchanged, %d removed", verb, version(), target, len(res.wrote), len(res.same), len(res.removed))
		if len(res.kept) > 0 {
			kept = true
			fmt.Fprintf(stdout, ", %d kept because they were edited (-force replaces them): %s", len(res.kept), strings.Join(res.kept, ", "))
		}
		fmt.Fprintln(stdout)
	}
	if *pointer && !*user {
		results, err := writePointers(root, createList, skillDirs, *dryRun)
		for _, p := range results {
			fmt.Fprintf(stdout, "instructions %s: %s\n", p.file, p.action)
		}
		if len(results) == 0 {
			fmt.Fprintln(stdout, "instructions: no instruction file here; -create AGENTS.md adds one")
		}
		if err != nil {
			fmt.Fprintln(stderr, "vxc agent install:", err)
			kept = true
		}
	}
	if note := typedEngineNote(); note != "" {
		fmt.Fprintln(stderr, note)
	}
	if !*dryRun {
		fmt.Fprintln(stdout, `next: ask your coding agent to "set up vxc"; it loads the vx-setup skill`)
	}
	if kept {
		return 1
	}
	return 0
}

func renderSkill(skill fs.FS, v string) (map[string][]byte, error) {
	names, err := skillFiles(skill)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(names))
	for _, n := range names {
		data, err := fs.ReadFile(skill, n)
		if err != nil {
			return nil, err
		}
		if n == "SKILL.md" {
			data = stampVersion(data, v)
		}
		out[n] = data
	}
	return out, nil
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func installInto(target string, files map[string][]byte, v string, force, dryRun bool) (installResult, error) {
	var res installResult
	old := manifest{Files: map[string]string{}}
	if data, err := os.ReadFile(filepath.Join(filepath.Clean(target), installManifest)); err == nil {
		if err := json.Unmarshal(data, &old); err != nil || old.Files == nil {
			old = manifest{Files: map[string]string{}}
		}
	}
	next := manifest{Vxc: v, Files: map[string]string{}}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		data := files[n]
		dst := filepath.Join(target, filepath.FromSlash(n))
		next.Files[n] = sum(data)
		current, err := os.ReadFile(filepath.Clean(dst))
		switch {
		case err == nil && bytes.Equal(current, data):
			res.same = append(res.same, n)
			continue
		case err == nil && !force && old.Files[n] != sum(current):
			res.kept = append(res.kept, n)
			next.Files[n] = sum(current)
			continue
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			return res, err
		}
		res.wrote = append(res.wrote, n)
		if dryRun {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			return res, err
		}
		if err := os.WriteFile(dst, data, fileMode(n, data)); err != nil {
			return res, err
		}
		if err := os.Chmod(dst, fileMode(n, data)); err != nil {
			return res, err
		}
	}
	var stale []string
	for n := range old.Files {
		if _, ok := files[n]; !ok {
			stale = append(stale, n)
		}
	}
	sort.Strings(stale)
	for _, n := range stale {
		dst := filepath.Join(target, filepath.FromSlash(n))
		current, err := os.ReadFile(filepath.Clean(dst))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return res, err
		}
		if !force && sum(current) != old.Files[n] {
			res.kept = append(res.kept, n)
			continue
		}
		res.removed = append(res.removed, n)
		if !dryRun {
			if err := os.Remove(dst); err != nil {
				return res, err
			}
		}
	}
	if dryRun {
		return res, nil
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return res, err
	}
	return res, config.WriteFile(filepath.Join(target, installManifest), append(data, '\n'))
}

func fileMode(name string, data []byte) fs.FileMode {
	if strings.HasPrefix(name, "bin/") && bytes.HasPrefix(data, []byte("#!")) {
		return 0o755
	}
	return 0o644
}

func typedEngineNote() string {
	exe, err := os.Executable()
	if err == nil {
		if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "vxc-typed")); err == nil {
			return ""
		}
	}
	if _, err := exec.LookPath("vxc-typed"); err == nil {
		return ""
	}
	return "note: vxc-typed is not next to vxc nor on PATH; vxc lint needs it for the typed linters (install.sh ships it, or go install vxc.versatile.sh/cmd/vxc/vxc-typed@latest)"
}

func readsTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && isTerminal(f)
}
