package app

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

const (
	splitMinSeconds  = 1.0
	splitPerProcess  = 0.5
	splitMaxMakespan = 0.75

	autoSplitMinSeconds = 2.0
	autoSplitMinGain    = 1.25
	autoSplitMax        = 8
	autoSplitSlack      = 1.05
	splitAuto           = -1
)

var splitBlockers = []string{"-test.run=", "-test.skip=", "-test.shuffle=", "-test.bench=", "-test.fuzz=", "-test.count=", "-test.cpu=", "-test.parallel="}

type part struct {
	names   []string
	rest    bool
	seconds float64
}

func (p part) args(all []part) []string {
	if !p.rest {
		return []string{"-test.run=" + runPattern(p.names)}
	}
	var others []string
	for _, o := range all {
		if !o.rest {
			others = append(others, o.names...)
		}
	}
	return []string{"-test.skip=" + runPattern(others)}
}

type splitCandidate struct {
	names   []string
	costs   map[string]float64
	total   float64
	seconds float64
	longest float64
}

func planSplits(book *cost.Book, pkgs []*load.Package, rf goFlags, procs, cores int, share bool, passedWhole func(*load.Package) bool) [][]part {
	out := make([][]part, len(pkgs))
	if rf.split == 0 || rf.split == 1 || procs < 2 || len(rf.runs) > 0 || rf.cover.on {
		return out
	}
	for _, a := range rf.test {
		if slices.ContainsFunc(splitBlockers, func(b string) bool { return strings.HasPrefix(a, b) }) {
			return out
		}
	}
	auto := rf.split < 0
	bound := splitFloor(book, pkgs, procs, cores, func(_ int, e cost.Entry) float64 {
		if n := waitingParts(e); share && n > 1 {
			return e.Seconds / float64(n)
		}
		return e.Seconds
	})
	found := make([]*splitCandidate, len(pkgs))
	for i, p := range pkgs {
		e, ok := book.Get(p.ImportPath)
		if !ok || e.NoCut || e.SplitFailed || e.FailedKey != "" || auto && (len(e.Rewrites) > 0 || e.Seconds < autoSplitMinSeconds || e.Seconds < autoSplitMinGain*bound) {
			continue
		}
		if c := splitCandidateOf(book, p, e); c != nil && !tooLongWhole(c.total, rf.timeout()) && (!auto || passedWhole(p)) {
			found[i] = c
		}
	}
	bound = splitFloor(book, pkgs, procs, cores, func(i int, e cost.Entry) float64 {
		if n := waitingParts(e); share && n > 1 && found[i] != nil {
			return max(found[i].longest, e.Seconds/float64(n))
		}
		return e.Seconds
	})
	for i, p := range pkgs {
		if found[i] != nil {
			bound = max(bound, found[i].longest)
		} else if e, ok := book.Get(p.ImportPath); ok {
			bound = max(bound, e.Seconds)
		}
	}
	for i, c := range found {
		switch {
		case c == nil:
		case !auto:
			out[i] = c.split(min(rf.split, procs))
		case c.seconds >= autoSplitMinGain*bound:
			out[i] = c.within(bound, min(autoSplitMax, procs))
		}
	}
	return out
}

func tooLongWhole(seconds float64, timeout time.Duration) bool {
	return timeout > 0 && seconds > timeout.Seconds()/2
}

func waitingParts(e cost.Entry) int {
	n := autoSplitMax
	for n > 1 && !sharesPlace(cost.Job{Entry: e}, n) {
		n--
	}
	return n
}

func splitFloor(book *cost.Book, pkgs []*load.Package, workers, cores int, holds func(int, cost.Entry) float64) float64 {
	var wall, cpu float64
	for i, p := range pkgs {
		e, _ := book.Get(p.ImportPath)
		wall, cpu = wall+holds(i, e), cpu+e.CPUSeconds
	}
	return max(wall/float64(workers), cpu/float64(max(1, cores)), splitPerProcess)
}

func splitCandidateOf(book *cost.Book, p *load.Package, prior cost.Entry) *splitCandidate {
	costs := book.TopLevelSeconds(p.ImportPath)
	total := 0.0
	for _, s := range costs {
		total += s
	}
	if total < splitMinSeconds || prior.Seconds < splitMinSeconds {
		return nil
	}
	names, ok := testNames(p)
	if !ok || len(names) < 2 {
		return nil
	}
	c := &splitCandidate{names: names, costs: costs, total: total, seconds: prior.Seconds}
	for _, n := range names {
		c.longest = max(c.longest, costs[n])
	}
	return c
}

func (c *splitCandidate) within(bound float64, most int) []part {
	var parts []part
	for k := min(most, int(math.Ceil(c.seconds/bound))); k <= most; k++ {
		if more := c.split(k); len(parts) == 0 || len(more) > 0 && longestPart(more) < longestPart(parts) {
			parts = more
		}
		if len(parts) > 0 && longestPart(parts) <= autoSplitSlack*bound {
			break
		}
	}
	return parts
}

func longestPart(parts []part) float64 {
	worst := 0.0
	for _, p := range parts {
		worst = max(worst, p.seconds)
	}
	return worst
}

func (c *splitCandidate) split(limit int) []part {
	k := min(limit, int(math.Ceil(c.total/splitPerProcess)), len(c.names))
	if k < 2 {
		return nil
	}
	order := slices.Clone(c.names)
	slices.SortStableFunc(order, func(a, b string) int { return cmp.Compare(c.costs[b], c.costs[a]) })
	parts := make([]part, k)
	longest := make([]float64, k)
	for _, n := range order {
		i := 0
		for j := range parts {
			if parts[j].seconds < parts[i].seconds {
				i = j
			}
		}
		parts[i].names, parts[i].seconds = append(parts[i].names, n), parts[i].seconds+c.costs[n]
		longest[i] = max(longest[i], c.costs[n])
	}
	overlap := min(1, c.seconds/c.total)
	worst := 0.0
	for i := range parts {
		parts[i].seconds = max(longest[i], parts[i].seconds*overlap)
		worst = max(worst, parts[i].seconds)
	}
	if worst > splitMaxMakespan*c.seconds {
		return nil
	}
	parts = slices.DeleteFunc(parts, func(p part) bool { return len(p.names) == 0 })
	parts[len(parts)-1].rest = true
	return parts
}

type splitFlag int

func (f *splitFlag) String() string {
	switch {
	case f == nil || *f == 0:
		return "0"
	case *f < 0:
		return "auto"
	}
	return strconv.Itoa(int(*f))
}

func (f *splitFlag) Set(s string) error {
	if s == "auto" {
		*f = splitAuto
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return fmt.Errorf("-split takes auto, 0 or a process count")
	}
	*f = splitFlag(n)
	return nil
}

var testFuncLine = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?m)^func ((?:Test|Fuzz|Example)\w*)\(`) })

func testNames(p *load.Package) ([]string, bool) {
	var kinds [3][]string
	for _, f := range slices.Concat(p.TestGoFiles, p.XTestGoFiles) {
		src, err := os.ReadFile(filepath.Clean(filepath.Join(p.Dir, f)))
		if err != nil || bytes.Contains(src, []byte("func TestMain(")) {
			return nil, false
		}
		for _, m := range testFuncLine().FindAllSubmatch(src, -1) {
			name := string(m[1])
			switch {
			case strings.HasPrefix(name, "Test"):
				kinds[0] = append(kinds[0], name)
			case strings.HasPrefix(name, "Fuzz"):
				kinds[1] = append(kinds[1], name)
			default:
				kinds[2] = append(kinds[2], name)
			}
		}
	}
	return slices.Concat(kinds[0], kinds[1], kinds[2]), true
}

func runPattern(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = regexp.QuoteMeta(n)
	}
	return "^(" + strings.Join(q, "|") + ")$"
}
