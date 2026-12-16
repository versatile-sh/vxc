package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/config"
)

type pickTool struct {
	ID    string `json:"id"`
	Gain  string `json:"description"`
	Cost  string `json:"cost"`
	State string `json:"state"`
	Go    bool   `json:"-"`
	JS    bool   `json:"-"`
	Safe  bool   `json:"in_everything"`
}

var pickTools = []pickTool{
	{"vxlint", "Linter and vet engine. Reads .golangci.yml and //nolint as they are. 6.80x less wall than golangci-lint 2.15.0 cold, median of 67 repositories on 4-vCPU runners (vxc CI run 48100731112).", "runner minutes: lower", "in this binary (vxc lint)", true, false, true},
	{"vxfmt", "Formatter. Byte-identical to gofmt, gofumpt, goimports, gci and golines, with a cache of formatted files.", "runner minutes: about the same or lower", "in this binary (vxc fmt)", true, false, true},
	{"vxtest", "Test runner: runs the packages a change can affect, with a result cache. No published speedup over go test yet.", "runner minutes: a cold run may cost more, a repeat run less; the benchmark decides", "in this binary (vxc test)", true, false, true},
	{"vtc", "Test orchestrator: time-balanced shards for Go, Jest and Playwright, with an exactly-once check.", "runner minutes: higher (each shard repeats build and install), wall lower; the cost gate asks first", "separate binary, release v1.0.0", true, true, false},
	{"shinsoku", "Task runner with a result cache: runs the project's tasks in parallel and skips a Go task whose packages did not change.", "runner minutes: lower on a repeat run; measured on your repository only", "separate binary, built from a pinned commit (no release)", true, true, false},
	{"vxaudit", "Test audit: test smells (VXA001 to VXA006) and, with -mutate, functions no test checks.", "runner minutes: higher while it runs; run it on demand, not on every pull request", "built from source (not in the release archives)", true, false, false},
	{"vxprof", "Test profiler: cost of each test, one by one.", "runner minutes: higher while it runs; on demand", "built from source (not in the release archives)", true, false, false},
	{"pipeline", "Pipeline fitter: GitHub Actions workflows with selected and sharded tests, ci:full and ci:fast modes, cache tiers.", "runner minutes: depends on the plan; the cost gate asks first", "skill module (pipeline/fitter.md)", true, true, false},
	{"test-audit", "Long and serial tests: finds tests that break sharding, proposes case splits and parallel candidates (test code changes go to their own pull request).", "runner minutes: none to read; the splits lower the wall", "skill module (tests/audit.md)", true, false, false},
	{"bench", "Before and after: your full suite measured cold and hot, n of at least 3, medians, per tool, on GitHub Actions.", "runner minutes: the measurement runs bill minutes; asked before dispatch", "skill module (bench/bench.md)", true, true, false},
}

type pickOption struct {
	ID   string `json:"id"`
	Text string `json:"description"`
}

var pickModes = []pickOption{
	{"fast", "Install, wire, short report."},
	{"explained", "The same, with every step and finding explained."},
	{"evaluate", "The same, plus the full suite measured before and after, with a cost gate."},
}

var pickDrivers = []pickOption{
	{"user", "You drive: each step is explained and waits for your yes."},
	{"agent", "The agent does everything and stops only at the consent gates."},
}

type setupChoice struct {
	Schema    int      `json:"schema"`
	Vxc       string   `json:"vxc"`
	Scope     string   `json:"scope"`
	Tools     []string `json:"tools"`
	Mode      string   `json:"mode"`
	Driver    string   `json:"driver"`
	Confirmed bool     `json:"confirmed"`
	Saved     string   `json:"saved"`
}

const setupPath = ".versatile/setup.json"

func agentPick(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, terminal bool) int {
	flags := flag.NewFlagSet("vxc agent pick", flag.ContinueOnError)
	flags.SetOutput(stderr)
	repo := flags.String("repo", ".", "repository to set up")
	all := flags.Bool("all", false, "the default set that fits this repository: vxlint, vxfmt and vxtest (the other tools are named with -tools)")
	tools := flags.String("tools", "", "granular: comma-separated tools ("+strings.Join(pickIDs(), ", ")+")")
	mode := flags.String("mode", "", "fast, explained or evaluate (default fast)")
	driver := flags.String("driver", "", "who drives the onboarding: user (step by step) or agent (stops only at the gates); default user")
	yes := flags.Bool("yes", false, "record the choice as confirmed; without it a non-interactive choice is saved unconfirmed and exits 5")
	menu := flags.Bool("menu-json", false, "print the options for a host's own question tool and write nothing")
	summary := flags.Bool("summary", false, "print the summary of a choice and write nothing")
	read := flags.Bool("read", false, "print the saved choice: exit 0 confirmed, 5 not confirmed, 3 corrupt, 1 none")
	flags.Usage = func() {
		fmt.Fprint(stderr, "usage: vxc agent pick [flags]\n\nRecords which tools to set up in "+setupPath+" (kept out of git).\nExit 0 saved and confirmed, 1 nothing saved or declined, 2 usage, 3 corrupt choice, 5 saved and not confirmed.\n")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if st, err := os.Stat(*repo); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "vxc agent pick: %s is not a directory\n", *repo)
		return 2
	}
	offered := offeredTools(*repo)
	switch {
	case *read:
		return readChoice(*repo, stdout, stderr)
	case *menu:
		return printMenu(offered, stdout)
	}
	if len(offered) == 0 {
		fmt.Fprintln(stderr, "vxc agent pick: no Go module and no Jest or Playwright suite here; nothing to set up")
		return 2
	}
	interactive := !*all && *tools == ""
	if interactive && *summary {
		fmt.Fprintln(stderr, "vxc agent pick: -summary needs -all or -tools")
		return 2
	}
	if interactive && !terminal {
		fmt.Fprintln(stderr, "vxc agent pick: no terminal; pass -all or -tools (see -menu-json)")
		return 2
	}
	if *all && *tools != "" {
		fmt.Fprintln(stderr, "vxc agent pick: -all and -tools exclude each other")
		return 2
	}
	choice := setupChoice{Schema: 2, Vxc: version(), Mode: *mode, Driver: *driver}
	if interactive {
		in := bufio.NewScanner(stdin)
		var ok bool
		if choice, ok = askChoice(in, stdout, offered, choice); !ok {
			fmt.Fprintln(stdout, "stopped; nothing saved")
			return 1
		}
		fmt.Fprintln(stdout)
		fmt.Fprintln(stdout, summaryText(choice))
		fmt.Fprint(stdout, "Go ahead? [y/N] ")
		if !in.Scan() || !isYes(in.Text()) {
			fmt.Fprintln(stdout, "stopped; nothing saved")
			return 1
		}
		choice.Confirmed = true
	} else {
		var err error
		if choice, err = flagChoice(offered, choice, *all, *tools); err != nil {
			fmt.Fprintln(stderr, "vxc agent pick:", err)
			return 2
		}
		if *summary {
			fmt.Fprintln(stdout, summaryText(choice))
			return 0
		}
		choice.Confirmed = *yes
	}
	if err := saveChoice(ctx, *repo, choice); err != nil {
		fmt.Fprintln(stderr, "vxc agent pick:", err)
		return 2
	}
	fmt.Fprintf(stdout, "saved %s: %s, mode %s, driver %s, confirmed %t\n", filepath.Join(*repo, setupPath), strings.Join(choice.Tools, ", "), choice.Mode, choice.Driver, choice.Confirmed)
	if !choice.Confirmed {
		fmt.Fprintln(stdout, "show the summary (-summary) to the user, then rerun with -yes on a yes")
		return 5
	}
	fmt.Fprintln(stdout, "next: ask your coding agent to \"set up vxc\"; it loads the vx-setup skill and reads this choice")
	return 0
}

func pickIDs() []string {
	ids := make([]string, len(pickTools))
	for i, t := range pickTools {
		ids[i] = t.ID
	}
	return ids
}

func offeredTools(repo string) []pickTool {
	goRepo := exists(filepath.Join(repo, "go.mod")) || exists(filepath.Join(repo, "go.work"))
	jsRepo := hasJSSuite(repo)
	var out []pickTool
	for _, t := range pickTools {
		if goRepo && t.Go || jsRepo && t.JS {
			out = append(out, t)
		}
	}
	return out
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func hasJSSuite(repo string) bool {
	data, err := os.ReadFile(filepath.Join(filepath.Clean(repo), "package.json"))
	if err != nil {
		return false
	}
	var pkg map[string]any
	if json.Unmarshal(data, &pkg) != nil {
		return false
	}
	for _, key := range []string{"dependencies", "devDependencies"} {
		deps, _ := pkg[key].(map[string]any)
		for name := range deps {
			if name == "jest" || name == "@playwright/test" || name == "playwright" {
				return true
			}
		}
	}
	return false
}

func printMenu(offered []pickTool, stdout io.Writer) int {
	menu := struct {
		Scope  []pickOption `json:"scope"`
		Tools  []pickTool   `json:"tools"`
		Modes  []pickOption `json:"modes"`
		Driver []pickOption `json:"driver"`
	}{
		Scope:  []pickOption{{"everything", "Set up the default set that fits this repository (vxlint, vxfmt, vxtest; vtc for a Jest-only one). The tools that raise runner minutes, install nothing or run on demand are picked by name."}, {"granular", "Pick the tools from a checkbox list."}},
		Tools:  offered,
		Modes:  pickModes,
		Driver: pickDrivers,
	}
	if menu.Tools == nil {
		menu.Tools = []pickTool{}
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(menu); err != nil {
		return 2
	}
	return 0
}

func flagChoice(offered []pickTool, c setupChoice, all bool, tools string) (setupChoice, error) {
	if all {
		c.Scope = "everything"
		c.Tools = everythingIDs(offered)
	} else {
		c.Scope = "granular"
		for name := range strings.SplitSeq(tools, ",") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if !slices.ContainsFunc(offered, func(t pickTool) bool { return t.ID == name }) {
				if slices.Contains(pickIDs(), name) {
					return c, fmt.Errorf("%s does not fit this repository", name)
				}
				return c, fmt.Errorf("unknown tool %q (%s)", name, strings.Join(pickIDs(), ", "))
			}
			if !slices.Contains(c.Tools, name) {
				c.Tools = append(c.Tools, name)
			}
		}
		if len(c.Tools) == 0 {
			return c, errors.New("-tools names no tool")
		}
		c.Tools = inMenuOrder(c.Tools)
	}
	return withDefaults(c)
}

func everythingIDs(offered []pickTool) []string {
	var ids []string
	for _, t := range offered {
		if t.Safe {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		for _, t := range offered {
			if t.ID == "vtc" {
				ids = append(ids, t.ID)
			}
		}
	}
	return ids
}

func inMenuOrder(tools []string) []string {
	var out []string
	for _, id := range pickIDs() {
		if slices.Contains(tools, id) {
			out = append(out, id)
		}
	}
	return out
}

func withDefaults(c setupChoice) (setupChoice, error) {
	if c.Mode == "" {
		c.Mode = "fast"
	}
	if c.Driver == "" {
		c.Driver = "user"
	}
	if !slices.ContainsFunc(pickModes, func(m pickOption) bool { return m.ID == c.Mode }) {
		return c, fmt.Errorf("unknown mode %q (fast, explained, evaluate)", c.Mode)
	}
	if c.Driver != "user" && c.Driver != "agent" {
		return c, fmt.Errorf("unknown driver %q (user, agent)", c.Driver)
	}
	return c, nil
}

func askChoice(in *bufio.Scanner, out io.Writer, offered []pickTool, c setupChoice) (setupChoice, bool) {
	fmt.Fprint(out, "Set up the default set (vxlint, vxfmt, vxtest), or pick tools? [e]verything / [g]ranular / [q]uit: ")
	if !in.Scan() {
		return c, false
	}
	switch strings.ToLower(strings.TrimSpace(in.Text())) {
	case "e", "everything":
		c.Scope = "everything"
		c.Tools = everythingIDs(offered)
	case "g", "granular":
		c.Scope = "granular"
		on := make([]bool, len(offered))
		for {
			fmt.Fprintln(out)
			for i, t := range offered {
				mark := "[ ]"
				if on[i] {
					mark = "[x]"
				}
				fmt.Fprintf(out, "%s %2d %-10s %s\n", mark, i+1, t.ID, t.Gain)
			}
			fmt.Fprint(out, "Numbers to tick or untick (space separated), enter to accept, q to quit: ")
			if !in.Scan() {
				return c, false
			}
			line := strings.TrimSpace(in.Text())
			if line == "q" {
				return c, false
			}
			if line == "" {
				break
			}
			for f := range strings.FieldsSeq(strings.ReplaceAll(line, ",", " ")) {
				n, err := strconv.Atoi(f)
				if err != nil || n < 1 || n > len(offered) {
					fmt.Fprintf(out, "%q is not a number from the list\n", f)
					continue
				}
				on[n-1] = !on[n-1]
			}
		}
		for i, t := range offered {
			if on[i] {
				c.Tools = append(c.Tools, t.ID)
			}
		}
		if len(c.Tools) == 0 {
			return c, false
		}
	default:
		return c, false
	}
	if c.Mode == "" {
		id, ok := askOne(in, out, "Mode", pickModes)
		if !ok {
			return c, false
		}
		c.Mode = id
	}
	if c.Driver == "" {
		id, ok := askOne(in, out, "Who drives the onboarding", pickDrivers)
		if !ok {
			return c, false
		}
		c.Driver = id
	}
	c, err := withDefaults(c)
	return c, err == nil
}

func askOne(in *bufio.Scanner, out io.Writer, title string, options []pickOption) (string, bool) {
	for {
		fmt.Fprintf(out, "\n%s:\n", title)
		for i, o := range options {
			fmt.Fprintf(out, "  %d %-9s %s\n", i+1, o.ID, o.Text)
		}
		fmt.Fprint(out, "Number (q to quit): ")
		if !in.Scan() {
			return "", false
		}
		line := strings.TrimSpace(in.Text())
		if line == "q" {
			return "", false
		}
		if n, err := strconv.Atoi(line); err == nil && n >= 1 && n <= len(options) {
			return options[n-1].ID, true
		}
		for _, o := range options {
			if line == o.ID {
				return o.ID, true
			}
		}
		fmt.Fprintf(out, "%q is not an option; type a number from the list or q\n", line)
	}
}

func isYes(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "y" || s == "yes"
}

func summaryText(c setupChoice) string {
	var b strings.Builder
	fmt.Fprintf(&b, "What will change (%s, mode %s, driven by the %s)\n", c.Scope, c.Mode, c.Driver)
	for _, t := range pickTools {
		if slices.Contains(c.Tools, t.ID) {
			fmt.Fprintf(&b, "  %-10s %s; %s\n", t.ID, t.Cost, t.State)
		}
	}
	b.WriteString("  gates: a yes before any change that raises runner minutes, size, matrix legs, cache storage or run frequency,\n")
	b.WriteString("         before removing or rewriting a lint, format or CI config, before editing test code\n")
	b.WriteString("  files: each tool's config and CI step in its own pull request; test code in a separate pull request")
	return b.String()
}

func saveChoice(ctx context.Context, repo string, c setupChoice) error {
	c.Saved = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	dst := filepath.Join(repo, filepath.FromSlash(setupPath))
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	if err := config.WriteFile(dst, append(data, '\n')); err != nil {
		return err
	}
	excludeFromGit(ctx, repo)
	return nil
}

func excludeFromGit(ctx context.Context, repo string) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--git-path", "info/exclude")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return
	}
	p := strings.TrimSpace(string(out))
	if p == "" {
		return
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(repo, p)
	}
	if !exists(filepath.Dir(p)) {
		return
	}
	text, _ := os.ReadFile(filepath.Clean(p))
	if slices.Contains(strings.Fields(string(text)), ".versatile/") {
		return
	}
	prefix := ""
	if len(text) > 0 && text[len(text)-1] != '\n' {
		prefix = "\n"
	}
	f, err := os.OpenFile(filepath.Clean(p), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = f.WriteString(prefix + ".versatile/\n")
}

func readChoice(repo string, stdout, stderr io.Writer) int {
	data, err := os.ReadFile(filepath.Join(filepath.Clean(repo), filepath.FromSlash(setupPath)))
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "vxc agent pick: no choice saved; run vxc agent pick")
		return 1
	}
	if err != nil {
		fmt.Fprintln(stderr, "vxc agent pick:", err)
		return 3
	}
	var c setupChoice
	if err := json.Unmarshal(data, &c); err != nil || c.Schema != 2 || len(c.Tools) == 0 {
		fmt.Fprintf(stderr, "vxc agent pick: %s is not a valid choice; run vxc agent pick again\n", setupPath)
		return 3
	}
	for _, t := range c.Tools {
		if !slices.Contains(pickIDs(), t) {
			fmt.Fprintf(stderr, "vxc agent pick: %s names an unknown tool %q\n", setupPath, t)
			return 3
		}
	}
	if _, err := withDefaults(setupChoice{Mode: c.Mode, Driver: c.Driver}); err != nil || c.Mode == "" || c.Driver == "" {
		fmt.Fprintf(stderr, "vxc agent pick: %s has an unknown mode or driver\n", setupPath)
		return 3
	}
	_, _ = stdout.Write(data)
	if !c.Confirmed {
		return 5
	}
	return 0
}
