package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

type measured struct {
	bench, fuzz  string
	profiles     []string
	cover        bool
	covermode    string
	coverpkg     string
	coverSet     *coverSet
	coverprofile string
	outputdir    string
	outputdirSet bool
	workDir      string
	goCache      string
}

var profileOrder = []string{"blockprofile", "cpuprofile", "memprofile", "mutexprofile", "trace"}

func freshArg(name string) flagRule {
	return flagRule{value: true, apply: func(g *goFlags, v string) bool {
		g.fresh = true
		g.test = append(g.test, "-test."+name+"="+v)
		return true
	}}
}

func profileArg(name string) flagRule {
	return flagRule{value: true, apply: func(g *goFlags, v string) bool {
		g.fresh = true
		g.test = append(g.test, "-test."+name+"="+v)
		g.profiles = slices.DeleteFunc(g.profiles, func(p string) bool { return p == name })
		if v != "" {
			g.profiles = append(g.profiles, name)
		}
		return true
	}}
}

var measureFlags = map[string]flagRule{
	"bench": {value: true, apply: func(g *goFlags, v string) bool {
		g.bench, g.fresh = v, true
		g.test = append(g.test, "-test.bench="+v)
		return true
	}},
	"benchmem": {apply: func(g *goFlags, v string) bool {
		if v == "" {
			v = "true"
		}
		g.fresh = true
		g.test = append(g.test, "-test.benchmem="+v)
		return true
	}},
	"benchtime": testArg("benchtime"),
	"fuzz": {value: true, apply: func(g *goFlags, v string) bool {
		g.fuzz, g.fresh = v, true
		g.test = append(g.test, "-test.fuzz="+v)
		return true
	}},
	"fuzztime":             freshArg("fuzztime"),
	"fuzzminimizetime":     freshArg("fuzzminimizetime"),
	"memprofilerate":       freshArg("memprofilerate"),
	"blockprofilerate":     freshArg("blockprofilerate"),
	"mutexprofilefraction": freshArg("mutexprofilefraction"),
	"cpuprofile":           profileArg("cpuprofile"),
	"memprofile":           profileArg("memprofile"),
	"blockprofile":         profileArg("blockprofile"),
	"mutexprofile":         profileArg("mutexprofile"),
	"trace":                profileArg("trace"),
	"outputdir": {value: true, apply: func(g *goFlags, v string) bool {
		g.outputdir, g.outputdirSet = v, true
		return true
	}},
	"cover": {apply: func(g *goFlags, v string) bool {
		g.cover = v == "" || v == "true"
		return true
	}},
	"covermode": {value: true, apply: func(g *goFlags, v string) bool {
		g.cover, g.covermode = true, v
		return true
	}},
	"coverpkg": {value: true, apply: func(g *goFlags, v string) bool {
		g.cover, g.coverpkg = true, v
		return true
	}},
	"coverprofile": {value: true, apply: func(g *goFlags, v string) bool {
		g.coverprofile = v
		g.cover = g.cover || v != ""
		return true
	}},
}

func lookupFlag(name string) (flagRule, bool) {
	if r, ok := goTestFlags[name]; ok {
		return r, true
	}
	r, ok := measureFlags[name]
	return r, ok
}

func (m measured) streams() bool {
	return m.bench != "" || m.fuzz != ""
}

func (m measured) whole() bool {
	return m.streams() || m.profile() != "" || m.cover
}

func (m measured) profile() string {
	for _, p := range profileOrder {
		if slices.Contains(m.profiles, p) {
			return "-" + p
		}
	}
	return ""
}

func (m measured) runArgs(pkg string) []string {
	var out []string
	if m.outputdirSet || m.profile() != "" {
		out = append(out, "-test.outputdir="+m.outputAbs())
	}
	if m.fuzz != "" {
		out = append(out, "-test.fuzzcachedir="+filepath.Join(m.goCache, "fuzz", pkg))
	}
	return out
}

var fuzzOS = []string{"darwin", "freebsd", "linux", "openbsd", "windows"}

func (m measured) check(pkgs []*load.Package, env map[string]string) string {
	if m.fuzz != "" {
		switch {
		case !slices.Contains(fuzzOS, env["GOOS"]):
			return fmt.Sprintf("-fuzz flag is not supported on %s/%s", env["GOOS"], env["GOARCH"])
		case len(pkgs) != 1:
			return "cannot use -fuzz flag with multiple packages"
		case m.coverprofile != "":
			return "cannot use -coverprofile flag with -fuzz flag"
		case m.profile() != "":
			return fmt.Sprintf("cannot use %s flag with -fuzz flag", m.profile())
		case outsideMain(pkgs[0]):
			return "cannot use -fuzz flag on package outside the main module"
		}
	}
	if p := m.profile(); p != "" && len(pkgs) != 1 {
		return fmt.Sprintf("cannot use %s flag with multiple packages", p)
	}
	return ""
}

func outsideMain(p *load.Package) bool {
	if m := p.Module; m != nil && m.Path != "" {
		return !m.Main
	}
	return p.Standard
}

func keepBinary(bin, dst string) error {
	b, err := os.ReadFile(bin)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o755)
}

var (
	noFuzzTestsWarning = []byte("\ntesting: warning: no fuzz tests to fuzz\n")
	tooManyFuzzWarning = []byte("\ntesting: warning: -fuzz matches more than one fuzz test, won't fuzz\n")
	runMarkers         = [][]byte{noTestsWarning, noFuzzTestsWarning, tooManyFuzzWarning}
	runNotes           = []string{" [no tests to run]", " [no fuzz tests to fuzz]", "[-fuzz matches more than one fuzz test, won't fuzz]"}
)

type marks struct {
	w    io.Writer
	n    int64
	last byte
	win  []byte
	seen [3]bool
}

func (m *marks) Write(b []byte) (int, error) {
	if len(b) > 0 {
		m.n += int64(len(b))
		m.last = b[len(b)-1]
		m.win = append(m.win, b...)
		for i, mk := range runMarkers {
			m.seen[i] = m.seen[i] || bytes.Contains(m.win, mk)
		}
		if keep := len(tooManyFuzzWarning) - 1; len(m.win) > keep {
			m.win = append(m.win[:0], m.win[len(m.win)-keep:]...)
		}
	}
	return m.w.Write(b)
}

func (m *marks) note() string {
	note := ""
	for i, seen := range m.seen {
		if seen {
			note = runNotes[i]
		}
	}
	return note
}

func rawRun(ctx context.Context, p *load.Package, bin string, rf goFlags, w io.Writer) outcome {
	args := slices.DeleteFunc(slices.Clone(rf.test), func(a string) bool { return a == "-test.v=test2json" })
	coverArgs, coverEnv, profile := rf.coverRun(bin)
	args = slices.Concat(args, rf.runArgs(p.ImportPath), coverArgs)
	cov := &coverScan{}
	mk := &marks{w: io.MultiWriter(w, cov), win: []byte("\n")}
	var start time.Time
	var err error
	for {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = p.Dir, mk, mk
		cmd.Env = commandEnv(rf.env, coverEnv)
		start = time.Now()
		if err = plainRun(cmd); !errors.Is(err, syscall.ETXTBSY) {
			break
		}
	}
	elapsed := fmt.Sprintf("%.3fs", time.Since(start).Seconds())
	var b strings.Builder
	if err == nil {
		if mk.n > 0 && mk.last != '\n' {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "ok  \t%s\t%s%s%s", p.ImportPath, elapsed, coverSuffix(rf, cov), mk.note())
		return outcome{summary: b.String(), profile: readProfile(profile)}
	}
	var exit *exec.ExitError
	switch {
	case !errors.As(err, &exit) || !exit.Exited() || mk.n == 0:
		fmt.Fprintf(&b, "%s\n", err)
	case mk.last != '\n':
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "FAIL\t%s\t%s", p.ImportPath, elapsed)
	return outcome{summary: b.String(), failed: true, profile: readProfile(profile)}
}
