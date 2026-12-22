package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/resultcache"
)

type goVet struct {
	cwd  string
	runs map[string]*build.VxlintVet
	pkgs map[*load.Package]build.Package
}

func startGoVet(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, missed []*load.Package) *goVet {
	if o.build != "go" {
		return nil
	}
	return startVxlintVet(ctx, dir, o, rf, ldflags, slices.DeleteFunc(slices.Clone(missed), withoutTestFiles))
}

func (o options) bareVetEngine() string {
	if o.build == "scheduled" || o.vxlintExe == "" {
		return "go"
	}
	return o.vetEngine
}

func startBareVet(ctx context.Context, dir string, o options, rf goFlags, bare []*load.Package) *goVet {
	if o.bareVetEngine() != "vxlint" || len(bare) == 0 {
		return nil
	}
	return startVxlintVet(ctx, dir, o, rf, nil, bare)
}

func withoutTestFiles(p *load.Package) bool { return len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 }

func startVxlintVet(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, missed []*load.Package) *goVet {
	if o.vetEngine != "vxlint" || o.vxlintExe == "" {
		return nil
	}
	cmdline := rf.cmdPkgs
	if cmdline == nil {
		cmdline = importPaths(missed)
	}
	in, ok := nativeInstrument(rf.envFlags, o.goFlags, dir, cmdline, ldflags != nil)
	if !ok || in.Vet == nil || resolveVet(ctx, dir, in.Vet) != nil {
		return nil
	}
	g := &goVet{cwd: dir, runs: map[string]*build.VxlintVet{}, pkgs: map[*load.Package]build.Package{}}
	byModule := map[string][]build.Package{}
	for _, p := range missed {
		bp, ok := nativePackage(p)
		if !ok || !build.VxlintVets(bp) {
			continue
		}
		g.pkgs[p] = bp
		byModule[p.Module.Dir] = append(byModule[p.Module.Dir], bp)
	}
	env := environ(ctx)
	for module, members := range byModule {
		patterns := make([]string, len(members))
		for i, m := range members {
			patterns[i] = m.ImportPath
		}
		g.runs[module] = build.StartVxlintVet(ctx, o.vxlintExe, members[0].Dir, env, patterns, in.Vet.Flags, build.VxlintFacts{Dir: o.vetFactCache(), Remote: o.remote, Tags: in.FileTags()})
	}
	return g
}

func (g *goVet) covers(batch []*load.Package) bool {
	if g == nil {
		return false
	}
	for _, p := range batch {
		if _, ok := g.pkgs[p]; !ok {
			return false
		}
	}
	return true
}

func (g *goVet) failures(p *load.Package) ([]build.VetFailure, error) {
	return g.runs[p.Module.Dir].Failures(g.pkgs[p], g.cwd)
}

func (g *goVet) clean(p *load.Package) bool {
	f, err := g.failures(p)
	return err == nil && len(f) == 0
}

func (g *goVet) broken(batch []*load.Package) bool {
	for _, p := range batch {
		if _, err := g.failures(p); err != nil {
			return true
		}
	}
	return false
}

type goEvent struct {
	Time        string   `json:",omitempty"`
	ImportPath  string   `json:",omitempty"`
	Action      string   `json:",omitempty"`
	Package     string   `json:",omitempty"`
	Output      string   `json:",omitempty"`
	OutputType  string   `json:",omitempty"`
	Elapsed     *float64 `json:",omitempty"`
	FailedBuild string   `json:",omitempty"`
}

func (g *goVet) outcome(p *load.Package, fails []build.VetFailure, asJSON bool, stderr io.Writer) outcome {
	summary := "FAIL\t" + p.ImportPath + " [build failed]"
	if !asJSON {
		var sb strings.Builder
		for _, f := range fails {
			fmt.Fprintf(&sb, "# %s\n# [%s]\n%s\n", f.Target, f.Target, strings.Join(f.Diagnostics, "\n"))
		}
		_, _ = io.WriteString(stderr, sb.String())
		return outcome{summary: summary, failed: true}
	}
	var sb strings.Builder
	enc := json.NewEncoder(&sb)
	failed := ""
	for _, f := range fails {
		failed = f.Target + " [" + p.ImportPath + ".test]"
		for _, l := range append([]string{"# " + f.Target, "# [" + f.Target + "]"}, f.Diagnostics...) {
			_ = enc.Encode(goEvent{ImportPath: failed, Action: "build-output", Output: l + "\n"})
		}
		_ = enc.Encode(goEvent{ImportPath: failed, Action: "build-fail"})
	}
	zero := 0.0
	now := func() string { return time.Now().Format(time.RFC3339Nano) }
	_ = enc.Encode(goEvent{Time: now(), Action: "start", Package: p.ImportPath})
	_ = enc.Encode(goEvent{Time: now(), Action: "output", Package: p.ImportPath, Output: summary + "\n", OutputType: "frame"})
	_ = enc.Encode(goEvent{Time: now(), Action: "fail", Package: p.ImportPath, Elapsed: &zero, FailedBuild: failed})
	return outcome{output: []byte(sb.String()), summary: summary, failed: true}
}

func (g *goVet) report(batch []*load.Package, names map[string]*load.Package, asJSON bool, stderr io.Writer, done func(*load.Package, outcome)) {
	for _, p := range batch {
		if fails, _ := g.failures(p); len(fails) > 0 {
			delete(names, execName(p.ImportPath)+".test")
			done(p, g.outcome(p, fails, asJSON, stderr))
		}
	}
}

var vetFailedMark = []string{"vet failed on these sources"}

func local(s resultcache.Results) cache.Store {
	if l, ok := s.Store.(cache.Layered); ok {
		return l.Fast
	}
	return s.Store
}

func (g *goVet) failedBefore(store resultcache.Results, links map[string]cache.Key, link []*load.Package, ask bool) (failed, others []*load.Package) {
	for _, p := range link {
		k, known := links[p.ImportPath]
		if ask && known && g.covers([]*load.Package{p}) {
			if _, ok, err := local(store).Get(resultcache.ArgsKey(k, vetFailedMark)); ok && err == nil {
				failed = append(failed, p)
				continue
			}
		}
		others = append(others, p)
	}
	return failed, others
}

func (g *goVet) remember(store resultcache.Results, links map[string]cache.Key, batch []*load.Package) {
	for _, p := range batch {
		k, ok := links[p.ImportPath]
		if fails, err := g.failures(p); !ok || err != nil || len(fails) == 0 {
			continue
		}
		_ = local(store).Put(resultcache.ArgsKey(k, vetFailedMark), []byte("1"))
	}
}

func (g *goVet) reportFailed(pkgs []*load.Package, asJSON bool, stderr io.Writer, done func(*load.Package, outcome)) (clean []*load.Package) {
	for _, p := range pkgs {
		if fails, err := g.failures(p); err == nil && len(fails) > 0 {
			done(p, g.outcome(p, fails, asJSON, stderr))
			continue
		}
		clean = append(clean, p)
	}
	return clean
}
