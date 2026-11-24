// Package bundle reads the bundles VXC_DEBUG writes, compares two of them and replays the run one records.
package bundle

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/versatile-sh/vxc/kit/debug"
)

// Bundle is one bundle directory: its report, its manifest when present, and the bundles of the vxc processes it started.
type Bundle struct {
	Dir      string
	Report   debug.Report
	Manifest *debug.Manifest
	Children []Bundle
}

// Load reads the bundle in dir and its children; a missing report.json is an error, a missing manifest.json is not.
func Load(dir string) (Bundle, error) {
	b := Bundle{Dir: dir}
	if err := readJSON(filepath.Join(dir, "report.json"), &b.Report); err != nil {
		return Bundle{}, err
	}
	var m debug.Manifest
	switch err := readJSON(filepath.Join(dir, "manifest.json"), &m); {
	case err == nil:
		b.Manifest = &m
	case !os.IsNotExist(err):
		return Bundle{}, err
	}
	kids, err := os.ReadDir(filepath.Join(dir, "children"))
	if err != nil && !os.IsNotExist(err) {
		return Bundle{}, err
	}
	for _, k := range kids {
		if !k.IsDir() {
			continue
		}
		child, err := Load(filepath.Join(dir, "children", k.Name()))
		if err != nil {
			return Bundle{}, err
		}
		b.Children = append(b.Children, child)
	}
	return b, nil
}

func (b Bundle) children() map[string]debug.Report {
	out := map[string]debug.Report{}
	var add func(b Bundle)
	add = func(b Bundle) {
		for _, c := range b.Children {
			name := filepath.Base(c.Dir)
			if i := strings.LastIndexByte(name, '-'); i > 0 {
				name = name[:i]
			}
			r := out[name]
			r.CPUSelfS += c.Report.CPUSelfS
			r.RSSSelfB = max(r.RSSSelfB, c.Report.RSSSelfB)
			r.AllocBytes += c.Report.AllocBytes
			r.AllocObjects += c.Report.AllocObjects
			r.GCCycles += c.Report.GCCycles
			out[name] = r
			add(c)
		}
	}
	add(b)
	return out
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Diff writes the before and after value of every cost of two bundles with the change in percent, then each manifest
// difference that makes them two different runs.
func Diff(w io.Writer, before, after Bundle) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "metric\tbefore\tafter\tchange")
	a, b := before.Report, after.Report
	row(tw, "wall s", a.WallS, b.WallS)
	row(tw, "cpu self s", a.CPUSelfS, b.CPUSelfS)
	row(tw, "cpu children s", a.CPUChildrenS, b.CPUChildrenS)
	row(tw, "peak rss self MiB", mib(a.RSSSelfB), mib(b.RSSSelfB))
	row(tw, "peak rss children MiB", mib(a.RSSChildrenB), mib(b.RSSChildrenB))
	row(tw, "alloc MiB", mib(int64(min(a.AllocBytes, math.MaxInt64))), mib(int64(min(b.AllocBytes, math.MaxInt64))))
	row(tw, "alloc objects", float64(a.AllocObjects), float64(b.AllocObjects))
	row(tw, "gc cycles", float64(a.GCCycles), float64(b.GCCycles))
	for _, name := range names(a.Counters, b.Counters, func(c debug.CounterRow) string { return c.Name }) {
		ca, cb := find(a.Counters, name, func(c debug.CounterRow) string { return c.Name }), find(b.Counters, name, func(c debug.CounterRow) string { return c.Name })
		row(tw, "counter "+name+" sum", float64(ca.Sum), float64(cb.Sum))
		if ca.Max != 0 || cb.Max != 0 {
			row(tw, "counter "+name+" max", float64(ca.Max), float64(cb.Max))
		}
	}
	for _, name := range names(a.Spans, b.Spans, func(s debug.SpanRow) string { return s.Name }) {
		sa, sb := find(a.Spans, name, func(s debug.SpanRow) string { return s.Name }), find(b.Spans, name, func(s debug.SpanRow) string { return s.Name })
		row(tw, "span "+name+" n", float64(sa.Count), float64(sb.Count))
		row(tw, "span "+name+" total s", sa.TotalS, sb.TotalS)
	}
	ka, kb := before.children(), after.children()
	for _, name := range names(keys(ka), keys(kb), func(s string) string { return s }) {
		x, y := ka[name], kb[name]
		row(tw, name+" cpu s", x.CPUSelfS, y.CPUSelfS)
		row(tw, name+" peak rss MiB", mib(x.RSSSelfB), mib(y.RSSSelfB))
		row(tw, name+" alloc MiB", mib(int64(min(x.AllocBytes, math.MaxInt64))), mib(int64(min(y.AllocBytes, math.MaxInt64))))
		row(tw, name+" alloc objects", float64(x.AllocObjects), float64(y.AllocObjects))
		row(tw, name+" gc cycles", float64(x.GCCycles), float64(y.GCCycles))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	for _, d := range manifestDiff(before.Manifest, after.Manifest) {
		fmt.Fprintln(w, "differs:", d)
	}
	return nil
}

func row(w io.Writer, name string, a, b float64) {
	change := "="
	switch a {
	case b:
	case 0:
		change = "new"
	default:
		change = fmt.Sprintf("%+.1f%%", (b-a)/a*100)
	}
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, num(a), num(b), change)
}

func num(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%.3f", v)
}

func mib(b int64) float64 { return math.Round(float64(b) / (1 << 20)) }

func names[T any](a, b []T, name func(T) string) []string {
	var out []string
	for _, x := range slices.Concat(a, b) {
		if n := name(x); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

func find[T any](rows []T, n string, name func(T) string) T {
	var zero T
	if i := slices.IndexFunc(rows, func(x T) bool { return name(x) == n }); i >= 0 {
		return rows[i]
	}
	return zero
}

func manifestDiff(a, b *debug.Manifest) []string {
	if a == nil || b == nil {
		if a != b {
			return []string{"one bundle has no manifest.json"}
		}
		return nil
	}
	var out []string
	check := func(what, x, y string) {
		if x != y {
			out = append(out, fmt.Sprintf("%s: %s -> %s", what, x, y))
		}
	}
	check("argv", strings.Join(a.Argv[min(1, len(a.Argv)):], " "), strings.Join(b.Argv[min(1, len(b.Argv)):], " "))
	check("cwd", a.Cwd, b.Cwd)
	check("input tree", a.TreeXXH3, b.TreeXXH3)
	check("revision", a.Build.Revision, b.Build.Revision)
	check("executable", a.Build.ExecutableXXH3, b.Build.ExecutableXXH3)
	check("go", a.Build.GoVersion, b.Build.GoVersion)
	check("cpu", a.CPUModel, b.CPUModel)
	check("cpus", fmt.Sprint(a.NumCPU), fmt.Sprint(b.NumCPU))
	check("cgroup memory.max", a.CgroupMemoryMax, b.CgroupMemoryMax)
	for _, k := range names(keys(a.Env), keys(b.Env), func(s string) string { return s }) {
		if !strings.HasPrefix(k, "VXC_DEBUG") {
			check("env "+k, a.Env[k], b.Env[k])
		}
	}
	return out
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
