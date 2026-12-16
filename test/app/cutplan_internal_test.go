package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

func cutCase(t *testing.T, long float64, others int, each float64) (*overlap, []*load.Package) {
	t.Helper()
	p := splitPackage(t, "p", eightTests)
	book, pkgs := cost.Open("", "/repo"), []*load.Package{p}
	book.Record(p.ImportPath, cost.Entry{Seconds: long, CPUSeconds: 0.1, RSSKiB: 10 << 10})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(p.ImportPath, "Test"+string(n), long/8, true)
	}
	for i := range others {
		q := &load.Package{ImportPath: fmt.Sprintf("example.com/o%03d", i)}
		book.Record(q.ImportPath, cost.Entry{Seconds: each, CPUSeconds: 0.1, RSSKiB: 10 << 10})
		pkgs = append(pkgs, q)
	}
	return newOverlap(options{res: resources{memory: "auto", cpus: 6}}, goFlags{workers: 6}, importPaths(pkgs), nil, book), pkgs
}

func TestAPackageIsSplitOnlyWhenTheWholeRunGains(t *testing.T) {
	auto := goFlags{workers: 6, split: splitAuto}
	for name, tc := range map[string]struct {
		long   float64
		others int
		each   float64
		rf     goFlags
		want   bool
	}{
		"one long package": {8, 5, 1, auto, true},
		"not allowed":      {8, 5, 1, goFlags{workers: 6}, false},
		"full workers":     {8, 60, 0.75, auto, false},
		"no long package":  {1, 11, 1, auto, false},
		"asked by number":  {8, 60, 0.75, goFlags{workers: 6, split: 3}, true},
	} {
		ov, pkgs := cutCase(t, tc.long, tc.others, tc.each)
		got := planCut(ov, pkgs, tc.rf, 6, false, always)
		if (len(got.report.Split) == 1) != tc.want || (len(got.splits[0]) > 0) != tc.want {
			t.Errorf("%s: %+v, want a split: %v", name, got.report, tc.want)
		}
		if r := got.report; tc.want && tc.rf.split < 0 && (r.Plain != tc.long || r.Expected > autoSplitPays*r.Plain || r.Split[0].Seconds != tc.long) {
			t.Errorf("%s: report %+v", name, r)
		}
	}
}

func TestASplitThatGaveLessThanHalfOfItsPromiseWaitsUntilTheTimesChange(t *testing.T) {
	ov, pkgs := cutCase(t, 8, 5, 1)
	rf, file := goFlags{workers: 6, split: splitAuto}, filepath.Join(t.TempDir(), "split.json")
	choose := func() cutPlan { return planCut(ov, pkgs, rf, 6, false, always) }
	slow := choose()
	slow.finish(7*time.Second, false, ov.book, file, os.Stderr)
	if len(choose().report.Split) != 1 {
		t.Fatal("a run that also built is no measure of the split")
	}
	slow.finish(7*time.Second, true, ov.book, file, os.Stderr)
	if got := choose(); len(got.report.Split) != 0 || got.splits[0] != nil {
		t.Fatalf("split again: %+v", got.report)
	}
	var r cutReport
	if raw, err := os.ReadFile(file); err != nil || json.Unmarshal(raw, &r) != nil || r.Schema != "vxtest.split/1" || r.Took != 7 || len(r.Split) != 1 || r.Split[0].Package != pkgs[0].ImportPath || r.Split[0].Processes < 2 {
		t.Fatalf("report %s (%v)", raw, err)
	}
	ov.jobs[0].Seconds = 12
	ov.book.Record(pkgs[0].ImportPath, cost.Entry{Seconds: 12, CPUSeconds: 0.1})
	if len(choose().report.Split) != 1 {
		t.Fatal("no other try after the recorded time changed")
	}
}

func TestThePartsOfAPackageThatWaitsTakeOnePlaceAndThoseOfOneThatComputesTakeTheirOwn(t *testing.T) {
	for name, tc := range map[string]struct {
		cpu   float64
		share bool
		one   bool
	}{
		"it waits":                {0.4, true, true},
		"it waits, with -p":       {0.4, false, false},
		"it computes":             {8, true, false},
		"its parts would compute": {3.9, true, false},
	} {
		ov, pkgs := cutCase(t, 8, 40, 0.1)
		ov.jobs[0].CPUSeconds = tc.cpu
		ov.book.Record(pkgs[0].ImportPath, ov.jobs[0].Entry)
		c := planCut(ov, pkgs, goFlags{workers: 6, split: 8}, 6, tc.share, always)
		_, jobs, of, groups := splitUnits(ov.jobs, c.splits, c.share)
		if n := len(c.splits[0]); n != 6 && n != 8 {
			t.Fatalf("%s: %d parts", name, n)
		}
		want := 40 + len(of[0])
		if len(jobs) != want || (len(of[0]) == 1) != tc.one || groups[0].together != tc.one {
			t.Errorf("%s: %d jobs, the package takes %d places", name, len(jobs), len(of[0]))
		}
		if tc.one && jobs[0].RSSKiB != int64(len(c.splits[0]))*ov.jobs[0].RSSKiB {
			t.Errorf("%s: the place counts %d KiB for %d parts", name, jobs[0].RSSKiB, len(c.splits[0]))
		}
	}
}

func TestAFullQueueDoesNotKeepAPackageThatWaitsWhole(t *testing.T) {
	ov, pkgs := cutCase(t, 7, 24, 1)
	rf := goFlags{workers: 6, split: splitAuto}
	own, one := planCut(ov, pkgs, rf, 6, false, always), planCut(ov, pkgs, rf, 6, true, always)
	if len(one.report.Split) != 1 || one.report.Expected > 5 || own.report.Expected <= one.report.Expected {
		t.Fatalf("in one place %+v, in places of their own %+v", one.report, own.report)
	}
}
