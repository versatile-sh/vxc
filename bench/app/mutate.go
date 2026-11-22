package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/bench-engine/core/stats"
	"github.com/versatile-sh/vxc/bench/mutate"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
)

const toolTimeout = 15 * time.Minute

type hit struct {
	file string
	line int
	msg  string
}

type tool struct {
	name string
	run  func(ctx context.Context, dir, rule string) ([]hit, error)
}

type outcome struct {
	detected bool
	novel    int
}

func mutateCmd(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("vxbench mutate", flag.ContinueOnError)
	fs.SetOutput(errOut)
	corpus := fs.String("corpus", "", "Go module to mutate; it is copied, never changed")
	rule := fs.String("rule", "", "rule id: "+strings.Join(mutate.Rules(), ", "))
	n := fs.Int("n", 50, "mutants to inject")
	seed := fs.Uint64("seed", 1, "seed of the site sampling")
	specs := fs.String("tools", "vxlint,vlint", "comma-separated tools: vxlint, vlint, golangci=<config file>")
	work := fs.String("work", "", "directory for the mutant copy, default ~/.cache/gvl-bench/mutate")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *corpus == "" || *n < 1 || !slices.Contains(mutate.Rules(), *rule) {
		return errors.New("mutate needs -corpus, -n >= 1 and -rule " + strings.Join(mutate.Rules(), "|"))
	}
	tools, err := parseTools(*specs)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(*corpus)
	if err != nil {
		return err
	}
	picked, err := pick(root, *rule, *n, *seed)
	if err != nil {
		return err
	}
	if len(picked) < *n {
		fmt.Fprintf(errOut, "only %d eligible sites for rule %s, %d requested\n", len(picked), *rule, *n)
	}
	base, err := workDir(*work)
	if err != nil {
		return err
	}
	copyDir, err := os.MkdirTemp(base, "run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(copyDir)
	if err := copyTree(root, copyDir); err != nil {
		return err
	}
	results, err := evaluate(copyDir, *rule, tools, picked, out)
	if err != nil {
		return err
	}
	report(out, *corpus, *rule, *seed, tools, picked, results)
	return nil
}

func workDir(flagValue string) (string, error) {
	dir := flagValue
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".cache", "gvl-bench", "mutate")
	}
	return dir, os.MkdirAll(dir, 0o750)
}

func parseTools(spec string) ([]tool, error) {
	var out []tool
	for _, item := range strings.Split(spec, ",") {
		name, arg, _ := strings.Cut(strings.TrimSpace(item), "=")
		switch name {
		case "vxlint":
			out = append(out, tool{"vxlint", runVxlint})
		case "vlint":
			out = append(out, tool{"vlint", func(ctx context.Context, dir, rule string) ([]hit, error) {
				return runExternal(ctx, dir, "vlint", "-"+strings.ReplaceAll(rule, "-", ""), "./...")
			}})
		case "golangci":
			if arg == "" {
				return nil, errors.New("golangci needs a config: golangci=<file>")
			}
			cfg, err := filepath.Abs(arg)
			if err != nil {
				return nil, err
			}
			out = append(out, tool{"golangci", func(ctx context.Context, dir, _ string) ([]hit, error) {
				return runExternal(ctx, dir, "golangci-lint", "run", "--config", cfg, "--max-issues-per-linter", "0", "--max-same-issues", "0", "./...")
			}})
		default:
			return nil, fmt.Errorf("unknown tool %q", item)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no tools")
	}
	return out, nil
}

func runVxlint(_ context.Context, dir, rule string) ([]hit, error) {
	var picked []port.SyntaxRule
	for _, r := range rules.Default() {
		if r.Name() == rule {
			picked = append(picked, r)
		}
	}
	files, err := golang.Files(dir)
	if err != nil {
		return nil, err
	}
	mod, err := golang.ModulePath(dir)
	if err != nil {
		return nil, err
	}
	res := service.Lint(files, service.Options{Rules: picked, Load: golang.Load, Module: golang.Module{Root: dir, Path: mod}})
	if len(res.Errors) > 0 {
		return nil, fmt.Errorf("vxlint: %w", res.Errors[0])
	}
	var hits []hit
	for _, f := range res.Findings {
		hits = append(hits, hit{relTo(dir, f.Pos.Filename), f.Pos.Line, f.Message})
	}
	return hits, nil
}

var diagnostic = regexp.MustCompile(`^(\S.*?\.go):(\d+)(?::\d+)?:\s*(.*)$`)

func runExternal(ctx context.Context, dir string, argv ...string) ([]hit, error) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return nil, fmt.Errorf("%s: %w", argv[0], err)
	}
	var hits []hit
	for _, line := range strings.Split(string(raw), "\n") {
		if m := diagnostic.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[2])
			hits = append(hits, hit{relTo(dir, m[1]), n, m[3]})
		}
	}
	return hits, nil
}

func relTo(dir, name string) string {
	if filepath.IsAbs(name) {
		if r, err := filepath.Rel(dir, name); err == nil {
			name = r
		}
	}
	return filepath.ToSlash(strings.TrimPrefix(name, "./"))
}

func pick(root, rule string, n int, seed uint64) ([]mutate.Mutation, error) {
	files, err := golang.Files(root)
	if err != nil {
		return nil, err
	}
	mod, err := golang.ModulePath(root)
	if err != nil {
		return nil, err
	}
	ctx := mutate.Ctx{Module: mod}
	seen := map[string]bool{}
	for _, f := range files {
		if d := filepath.ToSlash(filepath.Dir(relTo(root, f))); !seen[d] {
			seen[d] = true
			ctx.Dirs = append(ctx.Dirs, d)
		}
	}
	byKind := map[string][]mutate.Mutation{}
	var kinds []string
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		for _, m := range mutate.Find(rule, ctx, relTo(root, f), src) {
			if _, ok := byKind[m.Kind]; !ok {
				kinds = append(kinds, m.Kind)
			}
			byKind[m.Kind] = append(byKind[m.Kind], m)
		}
	}
	if len(kinds) == 0 {
		return nil, fmt.Errorf("no eligible site for rule %s in %s", rule, root)
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for _, k := range kinds {
		rng.Shuffle(len(byKind[k]), func(i, j int) { byKind[k][i], byKind[k][j] = byKind[k][j], byKind[k][i] })
	}
	var picked []mutate.Mutation
	for len(picked) < n {
		progress := false
		for _, k := range kinds {
			if len(picked) < n && len(byKind[k]) > 0 {
				picked = append(picked, byKind[k][0])
				byKind[k] = byKind[k][1:]
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	return picked, nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o750)
		case d.Type()&os.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.Type().IsRegular():
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			return os.WriteFile(target, raw, info.Mode().Perm())
		}
		return nil
	})
}

func evaluate(dir, rule string, tools []tool, picked []mutate.Mutation, out io.Writer) ([][]outcome, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration((len(picked)+1)*len(tools))*toolTimeout)
	defer cancel()
	baseline := make([][]hit, len(tools))
	for i, t := range tools {
		h, err := t.run(ctx, dir, rule)
		if err != nil {
			return nil, fmt.Errorf("baseline %s: %w", t.name, err)
		}
		baseline[i] = h
		fmt.Fprintf(out, "baseline %s: %d findings\n", t.name, len(h))
	}
	results := make([][]outcome, len(picked))
	for mi, m := range picked {
		target := filepath.Join(dir, filepath.FromSlash(m.File))
		orig, err := os.ReadFile(target)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, m.Apply(orig), 0o600); err != nil {
			return nil, err
		}
		row, runErr := judge(ctx, dir, rule, tools, baseline, m)
		if err := os.WriteFile(target, orig, 0o600); err != nil {
			return nil, err
		}
		if runErr != nil {
			return nil, fmt.Errorf("mutant %d (%s:%d): %w", mi+1, m.File, m.Line, runErr)
		}
		results[mi] = row
		fmt.Fprintf(out, "mutant %d\t%s\t%s:%d\t%s\n", mi+1, m.Kind, m.File, m.Line, describe(tools, row))
	}
	return results, nil
}

func judge(ctx context.Context, dir, rule string, tools []tool, baseline [][]hit, m mutate.Mutation) ([]outcome, error) {
	row := make([]outcome, len(tools))
	for i, t := range tools {
		hits, err := t.run(ctx, dir, rule)
		if err != nil {
			return nil, err
		}
		known := map[hit]bool{}
		for _, b := range baseline[i] {
			if b.file == m.File {
				l, ok := m.Map(b.line)
				if !ok {
					continue
				}
				b.line = l
			}
			known[b] = true
		}
		for _, h := range hits {
			switch {
			case h.file == m.File && h.line == m.Line:
				row[i].detected = true
			case !known[h]:
				row[i].novel++
			}
		}
	}
	return row, nil
}

func describe(tools []tool, row []outcome) string {
	parts := make([]string, len(tools))
	for i, t := range tools {
		verdict := "miss"
		if row[i].detected {
			verdict = "hit"
		}
		parts[i] = fmt.Sprintf("%s=%s(+%d)", t.name, verdict, row[i].novel)
	}
	return strings.Join(parts, " ")
}

func report(out io.Writer, corpus, rule string, seed uint64, tools []tool, picked []mutate.Mutation, results [][]outcome) {
	n := len(picked)
	fmt.Fprintf(out, "\ncorpus %s, rule %s, seed %d, mutants %d; (+k) counts findings not at the injected site and not in the unmutated baseline\n\n", corpus, rule, seed, n)
	for i, t := range tools {
		hits, extra, affected := 0, 0, 0
		for _, row := range results {
			if row[i].detected {
				hits++
			}
			extra += row[i].novel
			if row[i].novel > 0 {
				affected++
			}
		}
		lo, hi := stats.Wilson(hits, n, stats.Z95)
		fmt.Fprintf(out, "%-9s recall %d/%d = %.1f%%, Wilson 95%% [%.1f%%, %.1f%%]; new findings %d in %d mutants\n", t.name, hits, n, 100*float64(hits)/float64(n), 100*lo, 100*hi, extra, affected)
	}
	for i := range tools {
		for j := i + 1; j < len(tools); j++ {
			var both, b, c, neither int
			for _, row := range results {
				switch {
				case row[i].detected && row[j].detected:
					both++
				case row[i].detected:
					b++
				case row[j].detected:
					c++
				default:
					neither++
				}
			}
			r := stats.McNemar(b, c)
			method := fmt.Sprintf("chi-square %.3f, continuity corrected", r.ChiSquare)
			if r.Exact {
				method = "exact binomial"
			}
			fmt.Fprintf(out, "\nMcNemar %s vs %s\n  %-14s %12s %12s\n  %-14s %12d %12d\n  %-14s %12d %12d\n  b=%d (only %s) c=%d (only %s), p = %s (%s)\n",
				tools[i].name, tools[j].name, "", tools[j].name+" hit", tools[j].name+" miss",
				tools[i].name+" hit", both, b, tools[i].name+" miss", c, neither, b, tools[i].name, c, tools[j].name, pText(r.P), method)
		}
	}
}
