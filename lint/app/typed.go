package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/coverage"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func typedAnalyzers(spec string, cfg *rules.Config) ([]typedapi.Entry, error) {
	names := splitList(spec)
	if spec == "" && cfg != nil {
		names = cfg.Typed
	}
	if len(names) == 0 || slices.Equal(names, []string{"none"}) {
		return nil, nil
	}
	return typedapi.Select(names)
}

func typedRunning(as []typedapi.Entry) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Name)
		if a.Linter != "" && !slices.Contains(out, a.Linter) {
			out = append(out, a.Linter)
		}
	}
	return out
}

func asGolangci(found []port.Finding, as []typedapi.Entry) {
	linter := map[string]string{}
	for _, a := range as {
		if a.Linter != "" && a.Linter != "versatile" && a.Linter != a.Name {
			linter[a.Name] = a.Linter
		}
	}
	for i, f := range found {
		if l, ok := linter[f.Rule]; ok {
			if f.IsRelated() {
				found[i].Rule = l
				continue
			}
			found[i].Rule, found[i].Message = l, f.Rule+": "+f.Message
		}
	}
}

func filterTyped(cfg *rules.Config, root string, found []port.Finding, running []string, ignoreNolint bool, led *ledger, errOut io.Writer) []port.Finding {
	byFile := map[string][]port.Finding{}
	var order []string
	for _, f := range found {
		if _, ok := byFile[f.Pos.Filename]; !ok {
			order = append(order, f.Pos.Filename)
		}
		byFile[f.Pos.Filename] = append(byFile[f.Pos.Filename], f)
	}
	cwd, _ := os.Getwd()
	lists := make([][]port.Finding, len(order))
	errs := make([]error, len(order))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(order)) {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= len(order) {
					return
				}
				lists[i], errs[i] = filterFile(cfg, root, cwd, order[i], byFile[order[i]], running, ignoreNolint, led)
			}
		})
	}
	wg.Wait()
	var out []port.Finding
	for i, list := range lists {
		if errs[i] != nil {
			fmt.Fprintln(errOut, errs[i])
		}
		out = append(out, list...)
	}
	return out
}

func filterFile(cfg *rules.Config, root, cwd, file string, list []port.Finding, running []string, ignoreNolint bool, led *ledger) ([]port.Finding, error) {
	if cfg != nil && cfg.Excluded(cfg.Rel(file)) {
		return nil, nil
	}
	rel := ""
	if cfg != nil {
		rel = cfg.Rel(file)
	}
	var perr error
	list = severities(cfg, rel, file, nil, levelled(cfg, rel, dropExcluded(cfg, rel, file, nil, list)))
	if src, err := os.ReadFile(file); !ignoreNolint && err == nil && filepath.Base(file) != "go.mod" && (judging(cfg) && bytes.Contains(src, []byte("nolint")) || nolint.Relevant(src, func(rule string) bool { return slices.Contains(running, rule) })) {
		idx := led.index(file)
		if idx == nil {
			fset := token.NewFileSet()
			af, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution)
			if err == nil {
				idx = nolint.ParseSource(fset, af, src)
				led.put(file, display(root, cwd, file), src, idx)
			} else {
				perr = err
			}
		}
		if idx != nil {
			list = idx.Suppress(list)
		}
	}
	for i := range list {
		list[i].Pos.Filename = display(root, cwd, list[i].Pos.Filename)
		if list[i].Main.Filename != "" {
			list[i].Main.Filename = display(root, cwd, list[i].Main.Filename)
		}
	}
	return list, perr
}

func display(root, cwd, file string) string {
	if filepath.IsAbs(root) || cwd == "" {
		return file
	}
	if rel, err := filepath.Rel(cwd, file); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return file
}

func typedSettings(cfg *rules.Config) map[string]map[string]any {
	if cfg == nil {
		return nil
	}
	return cfg.TypedOpts
}

type listError struct {
	Pos, Err    string
	ImportStack []string
}

type listedPackage struct {
	Dir, ImportPath, ForTest                              string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles, Imports []string
	Error                                                 *listError
	DepsErrors                                            []listError
}

type typecheckInput struct {
	root      string
	modRoot   string
	tags      []string
	parseErrs []*service.FileError
	loadErrs  []string
	found     []port.Finding
	checks    []port.Finding
	typed     func() bool
	untyped   bool
	base      string
}

func settleTypecheck(in typecheckInput, errOut io.Writer) (found []port.Finding, parseErrs []*service.FileError, loadErrs []string, logged []string) {
	found, failed, logged := runWideTypecheck(in)
	for _, l := range logged {
		fmt.Fprintln(errOut, "typechecking error: "+l)
	}
	if failed {
		return found, nil, nil, logged
	}
	for _, e := range in.parseErrs {
		fmt.Fprintln(errOut, e)
	}
	for _, e := range in.loadErrs {
		fmt.Fprintln(errOut, e)
	}
	return found, in.parseErrs, in.loadErrs, nil
}

func runWideTypecheck(in typecheckInput) (found []port.Finding, failed bool, logged []string) {
	dirs := map[string]bool{}
	for _, e := range in.parseErrs {
		if _, ok := errors.AsType[scanner.ErrorList](e.Err); ok {
			dirs[absDir(e.Path)] = true
		}
	}
	checks := slices.Concat(in.checks, slices.DeleteFunc(slices.Clone(in.found), func(f port.Finding) bool { return f.Rule != typecheckRule }))
	for _, f := range checks {
		dirs[absDir(f.Pos.Filename)] = true
	}
	checked := len(checks)
	typed := in.typed()
	if len(dirs) == 0 && len(in.loadErrs) == 0 && !typed {
		return in.found, false, nil
	}
	patterns := slices.Sorted(func(yield func(string) bool) {
		for d := range dirs {
			if !yield(d) {
				return
			}
		}
	})
	if len(in.loadErrs) > 0 || len(dirs) == 0 {
		patterns = []string{filepath.Join(absDir(filepath.Join(in.root, "x")), "...")}
	}
	issues, logged, err := peerTypecheck(in.root, in.modRoot, in.base, patterns, in.tags, typed, in.untyped || len(dirs) > 0 || len(in.loadErrs) > 0, checks)
	if err != nil || len(issues) == 0 && len(logged) == 0 {
		if typed || checked == 0 {
			return in.found, false, nil
		}
		return slices.DeleteFunc(slices.Clone(in.found), func(f port.Finding) bool { return f.Rule == typecheckRule }), false, nil
	}
	port.SortFindings(issues)
	return issues, true, logged
}

func insideModule(modRoot string) bool {
	cwd, err := os.Getwd()
	if err != nil {
		return false
	}
	abs, err := filepath.Abs(modRoot)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(abs, cwd)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func absDir(name string) string {
	abs, err := filepath.Abs(name)
	if err != nil {
		return filepath.Dir(name)
	}
	return filepath.Dir(abs)
}

const typecheckRule = "typecheck"

const listFields = "-json=Dir,ImportPath,ForTest,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,Imports,EmbedFiles,Error,DepsErrors"

func goList(root, modRoot string, patterns, tags []string, export bool) (out []byte, dir string, err error) {
	args := []string{"list", "-e", "-test", listFields}
	if export {
		args = append(args, "-export")
	}
	return goOutput(root, modRoot, args, patterns, tags)
}

func goOutput(root, modRoot string, args, patterns, tags []string) ([]byte, string, error) {
	if len(tags) > 0 {
		args = append(args, "-tags="+strings.Join(tags, ","))
	}
	cmd := exec.CommandContext(context.Background(), "go", append(args, patterns...)...)
	if !insideModule(modRoot) {
		cmd.Dir = root
	}
	dir, err := filepath.Abs(cmd.Dir)
	if err != nil {
		return nil, "", err
	}
	out, err := cmd.Output()
	return out, dir, err
}

func needsExport(out []byte, root, modRoot string, patterns, tags []string) bool {
	if slices.ContainsFunc(decodeList(out), func(p listedPackage) bool { return p.Error != nil || len(p.DepsErrors) > 0 }) {
		return true
	}
	cgo, _, err := goOutput(root, modRoot, []string{"list", "-e", "-deps", "-f", "{{if and .CgoFiles (not .Standard)}}{{.ImportPath}}{{end}}"}, patterns, tags)
	return err != nil || len(bytes.TrimSpace(cgo)) > 0
}

func peerTypecheck(root, modRoot, base string, patterns, tags []string, typed, compile bool, found []port.Finding) ([]port.Finding, []string, error) {
	always := typed && compile
	out, dir, err := goList(root, modRoot, patterns, tags, always)
	if err != nil {
		return nil, nil, err
	}
	if typed && !always && needsExport(out, root, modRoot, patterns, tags) {
		if out, dir, err = goList(root, modRoot, patterns, tags, true); err != nil {
			return nil, nil, err
		}
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, err
	}
	name := func(file string) string {
		if !filepath.IsAbs(file) {
			file = filepath.Join(dir, file)
		}
		if rel, err := filepath.Rel(absRoot, file); err == nil {
			return filepath.Join(root, rel)
		}
		return file
	}
	units := typecheckUnits(out)
	var fails *loadFailures
	if typed {
		fails = newLoadFailures(decodeList(out))
	}
	cands := map[string]*typecheckCandidate{}
	candidate := func(u typecheckUnit, found []port.Finding, lines []string) {
		if len(found)+len(lines) == 0 {
			return
		}
		c := cands[u.pkg.ImportPath]
		if c == nil {
			c = &typecheckCandidate{unit: u}
			cands[u.pkg.ImportPath] = c
		}
		prior := len(c.issues)
		for _, f := range found {
			if !slices.ContainsFunc(c.issues[:prior], func(i port.Finding) bool { return i.Pos == f.Pos && i.Message == f.Message }) {
				c.issues = append(c.issues, f)
			}
		}
		c.logged = append(c.logged, lines...)
	}
	for _, u := range units {
		own := u.issues(name, typed, found)
		if fails != nil && fails.direct(u) {
			own = slices.DeleteFunc(own, func(f port.Finding) bool { return strings.Contains(f.Message, "invalid type") })
		}
		candidate(u, own, nil)
		if fails != nil && fails.direct(u) {
			more, lines := fails.report(u, name)
			candidate(u, more, lines)
		}
	}
	issues, logged := pickCandidate(units, cands)
	return rebase(issues, base), logged, nil
}

type typecheckUnit struct {
	pkg   listedPackage
	files []string
}

func decodeList(out []byte) []listedPackage {
	var all []listedPackage
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listedPackage
		if err := dec.Decode(&p); err != nil {
			return all
		}
		all = append(all, p)
	}
}

func typecheckUnits(out []byte) []typecheckUnit {
	units := map[string]typecheckUnit{}
	var order []string
	set := func(key string, u typecheckUnit) {
		if _, ok := units[key]; !ok {
			order = append(order, key)
		}
		units[key] = u
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listedPackage
		if err := dec.Decode(&p); err != nil {
			if !errors.Is(err, io.EOF) {
				return nil
			}
			break
		}
		path, _, _ := strings.Cut(p.ImportPath, " ")
		switch {
		case p.ForTest == "" && strings.HasSuffix(path, ".test"):
		case p.ForTest == "":
			if _, ok := units[p.Dir]; !ok {
				set(p.Dir, typecheckUnit{pkg: p, files: slices.Concat(p.GoFiles, p.CgoFiles)})
			}
		case path == p.ForTest:
			set(p.Dir, typecheckUnit{pkg: p, files: slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles)})
		default:
			set(p.Dir+" xtest", typecheckUnit{pkg: p, files: slices.Concat(p.GoFiles, p.XTestGoFiles)})
		}
	}
	slices.Sort(order)
	list := make([]typecheckUnit, 0, len(order))
	for _, k := range order {
		list = append(list, units[k])
	}
	return list
}

func (u typecheckUnit) issues(name func(string) string, typed bool, found []port.Finding) []port.Finding {
	var out []port.Finding
	add := func(file string, line, col int, msg string) {
		out = append(out, port.Finding{Pos: token.Position{Filename: name(file), Line: line, Column: col}, Rule: typecheckRule, Message: msg})
	}
	if e := u.pkg.Error; e != nil {
		msg := strings.TrimRight(e.Err, "\n")
		if file, line, col, ok := splitPos(e.Pos); ok {
			add(file, line, col, msg)
		} else if len(u.files) > 0 && (!typed || strings.HasPrefix(msg, "# ")) {
			add(filepath.Join(u.pkg.Dir, u.files[0]), 1, 0, e.Pos+": "+msg)
		}
	}
	fset := token.NewFileSet()
	for _, f := range u.files {
		path := filepath.Join(u.pkg.Dir, f)
		_, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if list, ok := errors.AsType[scanner.ErrorList](err); ok {
			for _, e := range list {
				add(path, e.Pos.Line, e.Pos.Column, e.Msg)
			}
		}
	}
	if !typed || len(out) > 0 {
		return out
	}
	for _, e := range u.pkg.DepsErrors {
		if file, line, col, ok := splitPos(e.Pos); ok && importAt(filepath.Join(u.pkg.Dir, filepath.Base(file)), line, col) != "" {
			add(file, line, col, "could not import "+importAt(filepath.Join(u.pkg.Dir, filepath.Base(file)), line, col)+" ("+e.Pos+": "+strings.TrimRight(e.Err, "\n")+")")
		}
	}
	files := map[string]bool{}
	for _, f := range u.files {
		files[name(filepath.Join(u.pkg.Dir, f))] = true
	}
	for _, f := range found {
		if f.Rule == typecheckRule && files[filepath.Clean(f.Pos.Filename)] {
			out = append(out, f)
		}
	}
	return out
}

func splitPos(pos string) (file string, line, col int, ok bool) {
	rest, c, found := cutLastColon(pos)
	if !found {
		return "", 0, 0, false
	}
	file, l, found := cutLastColon(rest)
	if !found {
		return "", 0, 0, false
	}
	line, err1 := strconv.Atoi(l)
	col, err2 := strconv.Atoi(c)
	return file, line, col, err1 == nil && err2 == nil && file != ""
}

func cutLastColon(s string) (before, after string, found bool) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+1:], true
}

func importAt(file string, line, col int) string {
	src, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, file, src, parser.ImportsOnly)
	if f == nil {
		return ""
	}
	for _, s := range f.Imports {
		if p := fset.Position(s.Path.Pos()); p.Line == line && p.Column == col {
			path, _ := strconv.Unquote(s.Path.Value)
			return path
		}
	}
	return ""
}

func peerTypedRun(d *delegation, analyzers []typedapi.Entry) bool {
	if d != nil && peerTypedLinters(d.peerLinters) {
		return true
	}
	if len(analyzers) == 0 {
		return false
	}
	inv, err := coverage.Load()
	if err != nil {
		return true
	}
	load := map[string]string{}
	for _, l := range inv.Linters {
		load[l.Name] = l.Load
	}
	for _, a := range analyzers {
		if l, ok := load[a.Name]; ok && l == "Syntax" {
			continue
		}
		if l, ok := load[a.Linter]; ok && l == "Syntax" {
			continue
		}
		return true
	}
	return false
}

func rebase(found []port.Finding, base string) []port.Finding {
	if base == "" {
		return found
	}
	for i := range found {
		abs, err := filepath.Abs(found[i].Pos.Filename)
		if err != nil {
			continue
		}
		if rel, err := filepath.Rel(base, abs); err == nil {
			found[i].Pos.Filename = rel
		}
	}
	return found
}

func typecheckBase(d *delegation) string {
	if d == nil || d.output.PathMode == "abs" {
		return ""
	}
	return d.base
}

func peerTypedLinters(linters []string) bool {
	inv, err := coverage.Load()
	if err != nil {
		return false
	}
	for _, l := range inv.Linters {
		if l.Load != "Syntax" && slices.Contains(linters, l.Name) {
			return true
		}
	}
	return false
}

type typecheckCandidate struct {
	unit   typecheckUnit
	issues []port.Finding
	logged []string
}

func unitPath(u typecheckUnit) string {
	path, _, _ := strings.Cut(u.pkg.ImportPath, " ")
	return path
}

func pickCandidate(units []typecheckUnit, cands map[string]*typecheckCandidate) ([]port.Finding, []string) {
	byPath := map[string]typecheckUnit{}
	for _, u := range units {
		byPath[unitPath(u)] = u
	}
	failing := map[string]bool{}
	for _, c := range cands {
		failing[unitPath(c.unit)] = true
	}
	reaches := func(start typecheckUnit) bool {
		seen := map[string]bool{unitPath(start): true}
		stack := []string{unitPath(start)}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, imp := range byPath[cur].pkg.Imports {
				imp, _, _ = strings.Cut(imp, " ")
				if seen[imp] {
					continue
				}
				seen[imp] = true
				if failing[imp] {
					return true
				}
				stack = append(stack, imp)
			}
		}
		return false
	}
	var pick *typecheckCandidate
	var pickW int64
	for _, c := range cands {
		if reaches(c.unit) {
			continue
		}
		w := unitWeight(c.unit)
		if pick == nil || w < pickW || (w == pickW && (c.unit.pkg.Dir < pick.unit.pkg.Dir || c.unit.pkg.Dir == pick.unit.pkg.Dir && c.unit.pkg.ImportPath < pick.unit.pkg.ImportPath)) {
			pick, pickW = c, w
		}
	}
	if pick == nil {
		return nil, nil
	}
	return pick.issues, pick.logged
}
