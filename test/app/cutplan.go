package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

const autoSplitPays = 0.85

type cutPackage struct {
	Package   string  `json:"package"`
	Processes int     `json:"processes"`
	Seconds   float64 `json:"recorded_seconds"`
}

type cutReport struct {
	Schema   string       `json:"schema"`
	Plain    float64      `json:"plain_seconds"`
	Expected float64      `json:"expected_seconds"`
	Took     float64      `json:"took_seconds"`
	Split    []cutPackage `json:"split"`
}

type cutPlan struct {
	splits [][]part
	share  bool
	report cutReport
}

func planCut(ov *overlap, pkgs []*load.Package, rf goFlags, cores int, share bool, passedWhole func(*load.Package) bool) cutPlan {
	c := cutPlan{share: share, splits: planSplits(ov.book, pkgs, rf, ov.limits.Workers+ov.limits.Beside.Extra, cores, share, passedWhole)}
	if !slices.ContainsFunc(c.splits, func(s []part) bool { return len(s) > 0 }) {
		return c
	}
	_, jobs, _, _ := splitUnits(ov.jobs, c.splits, share)
	c.report = cutReport{Schema: "vxtest.split/1", Plain: cost.Expect(ov.jobs, ov.limits), Expected: cost.Expect(jobs, ov.limits)}
	if rf.split < 0 && (c.report.Expected > autoSplitPays*c.report.Plain || !ov.book.LastCut().Paid(c.report.Plain)) {
		return cutPlan{splits: make([][]part, len(pkgs))}
	}
	for i, s := range c.splits {
		if len(s) > 0 {
			c.report.Split = append(c.report.Split, cutPackage{Package: pkgs[i].ImportPath, Processes: len(s), Seconds: ov.jobs[i].Seconds})
		}
	}
	return c
}

func (c cutPlan) finish(took time.Duration, comparable bool, book *cost.Book, file string, stderr io.Writer) {
	if len(c.report.Split) == 0 {
		return
	}
	c.report.Took = took.Seconds()
	if comparable {
		book.RecordCut(cost.Cut{Plain: c.report.Plain, Expected: c.report.Expected, Took: c.report.Took})
	}
	if file == "" {
		return
	}
	raw, err := json.Marshal(c.report)
	if err == nil {
		err = os.WriteFile(filepath.Clean(file), append(raw, '\n'), 0o600)
	}
	if err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: split report:", err)
	}
}
