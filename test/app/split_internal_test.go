package app

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

func splitPackage(t *testing.T, name, src string) *load.Package {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name+"_test.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return &load.Package{ImportPath: "example.com/" + name, Dir: dir, TestGoFiles: []string{name + "_test.go"}}
}

func always(*load.Package) bool { return true }

func never(*load.Package) bool { return false }

const eightTests = "package p\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\nfunc TestB(t *testing.T) {}\nfunc TestC(t *testing.T) {}\nfunc TestD(t *testing.T) {}\nfunc TestE(t *testing.T) {}\nfunc TestF(t *testing.T) {}\nfunc TestG(t *testing.T) {}\nfunc TestH(t *testing.T) {}\n"

func TestAutoSplitsOnlyThePackagesThatDecideTheRunsLength(t *testing.T) {
	for name, tc := range map[string]struct {
		e      cost.Entry
		each   float64
		others cost.Entry
		want   int
	}{
		"alone and waiting":             {cost.Entry{Seconds: 16, CPUSeconds: 1}, 2, cost.Entry{}, 8},
		"alone and computing":           {cost.Entry{Seconds: 16, CPUSeconds: 16}, 2, cost.Entry{}, 8},
		"another package is as long":    {cost.Entry{Seconds: 16, CPUSeconds: 1}, 2, cost.Entry{Seconds: 15}, 0},
		"half as long as the other":     {cost.Entry{Seconds: 16, CPUSeconds: 1}, 2, cost.Entry{Seconds: 8}, 2},
		"the cores are busy anyway":     {cost.Entry{Seconds: 16, CPUSeconds: 16}, 2, cost.Entry{Seconds: 1, CPUSeconds: 240}, 0},
		"tests overlap inside already":  {cost.Entry{Seconds: 2.1, CPUSeconds: 1}, 2, cost.Entry{}, 0},
		"too short":                     {cost.Entry{Seconds: 1.6, CPUSeconds: 1}, 0.2, cost.Entry{}, 0},
		"no record":                     {cost.Entry{}, 0, cost.Entry{}, 0},
		"failed only when split before": {cost.Entry{Seconds: 16, NoCut: true}, 2, cost.Entry{}, 0},
		"failed split and whole":        {cost.Entry{Seconds: 16, SplitFailed: true}, 2, cost.Entry{}, 0},
		"writes what it reads":          {cost.Entry{Seconds: 16, Rewrites: []string{"p/out"}}, 2, cost.Entry{}, 0},
		"failed in its last run":        {cost.Entry{Seconds: 16, FailedKey: "k"}, 2, cost.Entry{}, 0},
	} {
		book := cost.Open("", "/repo")
		p, other := splitPackage(t, "p", eightTests), &load.Package{ImportPath: "example.com/other"}
		if tc.e.Seconds > 0 {
			book.Record(p.ImportPath, tc.e)
			for _, n := range "ABCDEFGH" {
				book.RecordTest(p.ImportPath, "Test"+string(n), tc.each, true)
			}
		}
		book.Record(other.ImportPath, tc.others)
		got := planSplits(book, []*load.Package{p, other}, goFlags{split: -1}, 16, 16, false, always)
		if len(got[0]) != tc.want || got[1] != nil {
			t.Errorf("%s: %d parts, want %d", name, len(got[0]), tc.want)
		}
	}
}

func TestASplitRunRecordsWhatTheWholePackageCosts(t *testing.T) {
	for name, tc := range map[string]struct {
		whole       float64
		parts, took []float64
		want        float64
	}{
		"one test after the other": {6, []float64{3, 3}, []float64{3, 3}, 6},
		"tests overlap inside":     {1.2, []float64{1.2, 0.9, 0.9}, []float64{1.2, 0.9, 0.9}, 1.2},
		"twice as slow as planned": {6, []float64{3, 3}, []float64{6, 6}, 12},
		"nothing planned":          {0, []float64{0, 0}, []float64{1, 2}, 3},
	} {
		s, parts := &splitResult{}, []part{}
		for i := range tc.parts {
			s.runs, parts = append(s.runs, partRun{seconds: tc.took[i]}), append(parts, part{seconds: tc.parts[i]})
		}
		if got := s.entry(tc.whole, parts).Seconds; math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: %.2f s, want %.2f", name, got, tc.want)
		}
	}
}

func TestAutoTakesTheFewestPartsThatFitTheRestOfTheRun(t *testing.T) {
	for name, tc := range map[string]struct {
		costs []float64
		other float64
		want  int
	}{
		"two parts would still be the longest": {[]float64{1.84, 2.12, 1.34}, 2.7, 3},
		"two parts are enough":                 {[]float64{2, 2, 2, 2}, 4, 2},
		"one test decides":                     {[]float64{4, 1, 1, 1, 1}, 0, 2},
	} {
		p := splitPackage(t, "p", eightTests)
		book, total := cost.Open("", "/repo"), 0.0
		for i, s := range tc.costs {
			book.RecordTest(p.ImportPath, "Test"+string(rune('A'+i)), s, true)
			total += s
		}
		book.Record(p.ImportPath, cost.Entry{Seconds: total})
		book.Record("example.com/other", cost.Entry{Seconds: tc.other})
		pkgs := []*load.Package{p, {ImportPath: "example.com/other"}}
		if got := len(planSplits(book, pkgs, goFlags{split: -1}, 16, 16, false, always)[0]); got != tc.want {
			t.Errorf("%s: %d parts, want %d", name, got, tc.want)
		}
	}
}

func TestASplitHidesNeitherATimeoutNorAParallelLimit(t *testing.T) {
	p := splitPackage(t, "p", eightTests)
	book := cost.Open("", "/repo")
	book.Record(p.ImportPath, cost.Entry{Seconds: 16})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(p.ImportPath, "Test"+string(n), 2, true)
	}
	for arg, want := range map[string]int{"-test.timeout=10m0s": 4, "-test.timeout=0s": 4, "-test.timeout=20s": 0, "-test.parallel=2": 0, "-test.short": 4} {
		if got := len(planSplits(book, []*load.Package{p}, goFlags{split: 4, test: []string{arg}}, 16, 16, false, never)[0]); got != want {
			t.Errorf("%s: %d parts, want %d", arg, got, want)
		}
	}
}

func TestPartsRunEveryTestOnceEvenOneThePlanDoesNotKnow(t *testing.T) {
	book := cost.Open("", "/repo")
	p := splitPackage(t, "p", eightTests)
	book.Record(p.ImportPath, cost.Entry{Seconds: 16})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(p.ImportPath, "Test"+string(n), 2, true)
	}
	parts := planSplits(book, []*load.Package{p}, goFlags{split: 3}, 16, 16, false, never)[0]
	if len(parts) != 3 {
		t.Fatalf("%d parts", len(parts))
	}
	var named []string
	for _, pt := range parts[:2] {
		if a := pt.args(parts); len(a) != 1 || !strings.HasPrefix(a[0], "-test.run=^(") {
			t.Fatalf("args %q", a)
		}
		named = append(named, pt.names...)
	}
	if got, want := parts[2].args(parts), "-test.skip="+runPattern(named); !slices.Equal(got, []string{want}) {
		t.Fatalf("the last part runs all the others do not: %q, want %q", got, want)
	}
}

func TestASplitNeedsASecondWorker(t *testing.T) {
	book := cost.Open("", "/repo")
	p := splitPackage(t, "p", eightTests)
	book.Record(p.ImportPath, cost.Entry{Seconds: 16})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(p.ImportPath, "Test"+string(n), 2, true)
	}
	if got := planSplits(book, []*load.Package{p}, goFlags{split: 4}, 1, 16, false, never)[0]; got != nil {
		t.Fatalf("%d parts with one worker", len(got))
	}
}

func TestAutoSplitsOnlyWhatPassedWholeAndAsksOnlyForWhatCouldGain(t *testing.T) {
	long, short := splitPackage(t, "p", eightTests), splitPackage(t, "q", eightTests)
	book := cost.Open("", "/repo")
	book.Record(long.ImportPath, cost.Entry{Seconds: 16})
	book.Record(short.ImportPath, cost.Entry{Seconds: 1.6})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(long.ImportPath, "Test"+string(n), 2, true)
		book.RecordTest(short.ImportPath, "Test"+string(n), 0.2, true)
	}
	for _, passed := range []bool{true, false} {
		var asked []string
		got := planSplits(book, []*load.Package{long, short}, goFlags{split: splitAuto}, 16, 16, false, func(p *load.Package) bool {
			asked = append(asked, p.ImportPath)
			return passed
		})
		if (got[0] != nil) != passed || got[1] != nil || !slices.Equal(asked, []string{long.ImportPath}) {
			t.Errorf("passed whole %v: parts %v, asked for %v", passed, got, asked)
		}
	}
}

func TestAPackageThatIsNotSplitBoundsTheOthersWithItsWholeTime(t *testing.T) {
	p, q := splitPackage(t, "p", eightTests), splitPackage(t, "q", eightTests)
	book := cost.Open("", "/repo")
	book.Record(p.ImportPath, cost.Entry{Seconds: 16})
	book.Record(q.ImportPath, cost.Entry{Seconds: 8, NoCut: true})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(p.ImportPath, "Test"+string(n), 2, true)
		book.RecordTest(q.ImportPath, "Test"+string(n), 1, true)
	}
	if got := planSplits(book, []*load.Package{p, q}, goFlags{split: splitAuto}, 16, 16, false, always); len(got[0]) != 2 || got[1] != nil {
		t.Fatalf("%d and %d parts, want 2 that end with the other package", len(got[0]), len(got[1]))
	}
}

func TestAPackageWithATestMainIsNotSplit(t *testing.T) {
	p := splitPackage(t, "p", eightTests+"\nfunc TestMain(m *testing.M) { m.Run() }\n")
	book := cost.Open("", "/repo")
	book.Record(p.ImportPath, cost.Entry{Seconds: 16})
	for _, n := range "ABCDEFGH" {
		book.RecordTest(p.ImportPath, "Test"+string(n), 2, true)
	}
	for _, split := range []int{splitAuto, 4} {
		if got := planSplits(book, []*load.Package{p}, goFlags{split: split}, 16, 16, false, always)[0]; got != nil {
			t.Errorf("split %d: %d parts", split, len(got))
		}
	}
}
