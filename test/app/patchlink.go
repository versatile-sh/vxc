package app

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/kit/memory"
	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/linktool"
)

func (o options) patchLinks(stderr io.Writer) *build.PatchLinks {
	linker := o.env.get("VXTEST_PATCH_LINK")
	if linker == "" && (o.env.get("CI") != "" || o.env.get("GITHUB_ACTIONS") != "") {
		return nil
	}
	if linker = cmp.Or(linker, "auto"); linker == "off" || o.build != "scheduled" || o.dry || o.remote != "" || o.noCache {
		return nil
	}
	var log func(pkg, what string)
	if o.env.get("VXTEST_PATCH_LINK_LOG") != "" {
		log = func(pkg, what string) { fmt.Fprintf(stderr, "vxtest: link %s: %s\n", pkg, what) }
	}
	if !served.Load() {
		if log != nil {
			log("-", "no patched links: this program cannot start the helpers they need")
		}
		return nil
	}
	var linkers *linktool.Source
	if linker == "auto" {
		cache, err := o.env.userCacheDir()
		if err != nil {
			return nil
		}
		linker, linkers = "", &linktool.Source{Dir: linkersDir(cache)}
	}
	ahead, edited := linksAhead(o.env.get, isTerminal(stderr))
	return build.NewPatchLinks(build.PatchConfig{Linker: linker, Linkers: linkers, Ahead: ahead, Edited: edited, Check: cmp.Or(o.env.get("VXTEST_PATCH_LINK_CHECK"), build.CheckSome), Now: time.Now, Free: memory.NewMeter(os.ReadFile).Free, Log: log})
}

func linksAhead(get func(string) string, terminal bool) (ahead, edited bool) {
	switch get("VXTEST_PATCH_LINK_AHEAD") {
	case "on":
		return true, false
	case "off":
		return false, false
	}
	if get("CI") != "" || get("GITHUB_ACTIONS") != "" {
		return false, false
	}
	return terminal, true
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && fileIsTTY(f)
}

func lastEdits(pkgs []*load.Package) func(pkg string) time.Time {
	byPath, known := map[string]*load.Package{}, map[*load.Package]time.Time{}
	for _, p := range pkgs {
		if p.ForTest == "" {
			byPath[p.ImportPath] = p
		}
	}
	var of func(p *load.Package) time.Time
	of = func(p *load.Package) time.Time {
		if t, ok := known[p]; ok || p.Standard || p.Module == nil || !p.Module.Main {
			return t
		}
		known[p] = time.Time{}
		var last time.Time
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles, p.SFiles, p.TestGoFiles, p.XTestGoFiles) {
			if fi, err := os.Stat(filepath.Join(p.Dir, f)); err == nil && fi.ModTime().After(last) {
				last = fi.ModTime()
			}
		}
		for _, q := range p.Imported {
			if t := of(q); t.After(last) {
				last = t
			}
		}
		known[p] = last
		return last
	}
	return func(pkg string) time.Time {
		p := byPath[pkg]
		if p == nil {
			return time.Time{}
		}
		return of(p)
	}
}

func (o options) finishLinks(ctx context.Context, stderr io.Writer) {
	if o.patch == nil {
		return
	}
	o.patch.Finish(o.cache, func(links string) error { return startDetached(ctx, o.env.list(), linkWorkWord, links) })
	say := func(format string, args ...any) { o.patch.Otherwise("-", fmt.Sprintf(format, args...)) }
	for _, n := range o.patch.Linkers.Notes() {
		say("%s", n)
	}
	for _, w := range o.patch.Linkers.Wanted() {
		cores := runtime.GOMAXPROCS(0)
		free, known := memory.NewMeter(os.ReadFile).Free()
		if cores < linkToolCores || known && free < linkToolMemory {
			say("the linker that makes edits faster was not built for %s: that needs %d processors and %d MB of memory, here are %d and %d MB; `vxtest linktool` builds it anyway", w.Version, linkToolCores, linkToolMemory>>20, cores, free>>20)
			continue
		}
		if why, again := linktool.Retry(w.Path); again {
			say("the linker that makes edits faster could not be built (%s); trying again in the background", why)
		} else {
			o.sayLinkerIsBuilt(stderr, w)
		}
		_ = startDetached(ctx, o.env.list(), linkToolWord, w.Path, w.GOROOT, w.Version, w.Tools)
	}
}

func (o options) sayLinkerIsBuilt(stderr io.Writer, w linktool.Want) {
	what := "building a linker that makes edits faster, once for " + w.Version + ", in the background"
	o.patch.Otherwise("-", what)
	if isTerminal(stderr) && o.env.get("CI") == "" && o.env.get("GITHUB_ACTIONS") == "" && linktool.Once(w.Path, "told") {
		fmt.Fprintln(stderr, "vxtest: note:", what)
	}
}

const (
	linkToolCores  = 4
	linkToolMemory = 1536 << 20
	linkWorkLimit  = 5 * time.Minute
	linkWorkMemory = 64 << 20
)

func startDetached(ctx context.Context, env []string, args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(context.WithoutCancel(ctx), exe, args...)
	cmd.Env = env
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// LinkWork does what runs left for later in a folder of saved links: it completes them and compares patched binaries. It is alone
// for that folder, makes one link at a time, stops for every new run and ends after a few minutes.
func LinkWork(ctx context.Context, args []string, stderr io.Writer) int {
	if len(args) != 1 {
		return 2
	}
	lowPriority()
	debug.SetMemoryLimit(linkWorkMemory)
	ctx, cancel := context.WithTimeout(ctx, linkWorkLimit)
	defer cancel()
	if err := (build.BackgroundLinks{Dir: args[0], Env: os.Environ(), Now: time.Now, Free: memory.NewMeter(os.ReadFile).Free}).Run(ctx); err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 1
	}
	return 0
}

// LinkTool builds the state-saving linker that an earlier run missed, at the lowest priority. Without arguments it builds the one
// for the go command of dir, on any machine.
func LinkTool(ctx context.Context, dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return buildLinkTool(ctx, dir, stdout, stderr)
	}
	t := linktool.Toolchain{Sharing: len(args) == 5 && args[4] == sharingWord}
	if len(args) != 4 && !t.Sharing {
		return 2
	}
	if !t.Sharing {
		idlePriority()
	}
	t.GOROOT, t.Version, t.Tools = args[1], args[2], args[3]
	if err := linktool.Build(ctx, args[0], t, os.Environ()); err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 1
	}
	return 0
}

func buildLinkTool(ctx context.Context, dir string, stdout, stderr io.Writer) int {
	cmd := exec.CommandContext(ctx, "go", "env", "GOROOT", "GOVERSION", "GOTOOLDIR")
	cmd.Dir, cmd.Stderr = dir, stderr
	out, err := cmd.Output()
	vals := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(vals) != 3 {
		fmt.Fprintln(stderr, "vxtest: go env:", err)
		return 1
	}
	path, err := buildLinkToolFor(ctx, linktool.Toolchain{GOROOT: vals[0], Version: vals[1], Tools: vals[2]})
	if err != nil {
		fmt.Fprintln(stderr, "vxtest:", err)
		return 1
	}
	fmt.Fprintln(stdout, path)
	return 0
}

func buildLinkToolFor(ctx context.Context, t linktool.Toolchain) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	path, err := linktool.Path(linkersDir(cache), t)
	if err != nil {
		return "", err
	}
	linktool.Forget(path)
	return path, linktool.Build(ctx, path, t, os.Environ())
}

func linkersDir(cache string) string { return filepath.Join(cache, "vxc", "linkers") }

func (o options) linksDir(goCache string) string {
	if o.patch == nil {
		return ""
	}
	o.goCache = goCache
	return o.sharedCache("", "links")
}

func (b binaries) forLink(links *build.PatchLinks, pkg string, k cache.Key, bin string) binaries {
	if b == "" || links == nil {
		return b
	}
	fi, err := os.Stat(bin)
	if err != nil {
		return b
	}
	dir, keep := links.BinaryDir(pkg, filepath.Join(b.dir(pkg), k.String()), fi.Size())
	switch {
	case !keep:
		return ""
	case dir == "":
		return b
	}
	own := binaries(dir)
	for _, v := range versions(own.dir(pkg), "") {
		if v.name != k.String() {
			drop(own.dir(pkg), v.name)
		}
	}
	return own
}

func (o options) takeUnproved(pkg string, k cache.Key, dst string) bool {
	for _, dir := range o.patch.BinaryDirs() {
		if binaries(dir).take(pkg, k, dst) {
			o.patch.Took(pkg, dir)
			return true
		}
	}
	return false
}
