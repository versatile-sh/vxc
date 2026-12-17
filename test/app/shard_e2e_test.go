package app_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/telemetry"
)

func shardFixture() map[string]string {
	files := map[string]string{"go.mod": "module example.com/sh\n\ngo 1.22\n"}
	for i := 1; i <= 7; i++ {
		imp, call := "", ""
		if i > 1 {
			imp = fmt.Sprintf("\nimport \"example.com/sh/p%d\"\n", i-1)
			call = fmt.Sprintf("p%d.V() + ", i-1)
		}
		files[fmt.Sprintf("p%d/p.go", i)] = fmt.Sprintf("package p%d\n%s\nfunc V() int { return %s1 }\n", i, imp, call)
		body := fmt.Sprintf("package p%d\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) {\n\tif V() != %d {\n\t\tt.Fatal(V())\n\t}\n}\n\nfunc TestSkip(t *testing.T) { t.Skip(\"later\") }\n", i, i)
		if i == 5 {
			body += "\nfunc TestBroken(t *testing.T) { t.Fatal(\"broken\") }\n"
		}
		files[fmt.Sprintf("p%d/p_test.go", i)] = body
	}
	files["bare/bare.go"] = "package bare\n"
	return files
}

type shardOutcome struct {
	Outcome string
	Tests   map[string]string
}

type shardResult struct {
	code   int
	shard  string
	report telemetry.Run
	pkgs   map[string]shardOutcome
}

func readReport(t *testing.T, path string) telemetry.Run {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var r telemetry.Run
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func outcomes(r telemetry.Run) map[string]shardOutcome {
	out := map[string]shardOutcome{}
	for _, p := range r.Packages {
		o := shardOutcome{Outcome: p.Outcome, Tests: map[string]string{}}
		for _, tc := range p.Tests {
			o.Tests[tc.Name] = tc.Outcome
		}
		out[p.Name] = o
	}
	return out
}

func shardSetup(t *testing.T, changed bool) (dir, seed string) {
	t.Helper()
	env(t)
	dir = t.TempDir()
	write(t, dir, shardFixture())
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	if changed {
		write(t, dir, map[string]string{"p2/p.go": "package p2\n\nimport \"example.com/sh/p1\"\n\nfunc V() int { return p1.V() + 1 }\n\nconst Changed = 1\n"})
	}
	seed = filepath.Join(t.TempDir(), "seed")
	if code, _, errOut := run(t, dir, "-all", "-cache", seed, "--", "-count=1"); code != 1 {
		t.Fatalf("seed run exit %d: %q", code, errOut)
	}
	return dir, seed
}

func cloneCache(t *testing.T, seed string, warmBook bool) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "machine")
	if err := os.CopyFS(dst, os.DirFS(seed)); err != nil {
		t.Fatal(err)
	}
	if !warmBook {
		if err := os.RemoveAll(filepath.Join(dst, "costs")); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func runShardE(t *testing.T, dir, cache, shard string, extra ...string) (shardResult, error) {
	t.Helper()
	report := filepath.Join(t.TempDir(), "report.json")
	args := append([]string{"-cache", cache, "-report", report}, extra...)
	if shard != "" {
		args = append(args, "-shard", shard)
	}
	args = append(args, "--", "-count=1")
	code, out, errOut := run(t, dir, args...)
	res := shardResult{code: code, shard: shard}
	raw, err := os.ReadFile(report)
	if err != nil {
		if shard != "" && strings.Contains(errOut, "shard "+shard+": 0 packages") {
			return res, nil
		}
		return res, fmt.Errorf("shard %q: no report; code %d out %q err %q", shard, code, out, errOut)
	}
	if err := json.Unmarshal(raw, &res.report); err != nil {
		return res, err
	}
	res.pkgs = outcomes(res.report)
	return res, nil
}

func runShardCached(t *testing.T, dir, cache, shard string) (shardResult, error) {
	t.Helper()
	report := filepath.Join(t.TempDir(), "report.json")
	code, out, errOut := run(t, dir, "-all", "-cache", cache, "-report", report, "-shard", shard)
	res := shardResult{code: code, shard: shard}
	raw, err := os.ReadFile(report)
	if err != nil {
		return res, fmt.Errorf("shard %s: no report; code %d out %q err %q", shard, code, out, errOut)
	}
	if err := json.Unmarshal(raw, &res.report); err != nil {
		return res, err
	}
	res.pkgs = outcomes(res.report)
	return res, nil
}

func runShard(t *testing.T, dir, cache, shard string, extra ...string) shardResult {
	t.Helper()
	res, err := runShardE(t, dir, cache, shard, extra...)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func mergeShards(t *testing.T, parts []shardResult) (int, map[string]shardOutcome) {
	t.Helper()
	merged := map[string]shardOutcome{}
	code := 0
	for _, p := range parts {
		code = max(code, p.code)
		for name, o := range p.pkgs {
			if _, dup := merged[name]; dup {
				t.Fatalf("package %s ran in two shards (second: %s)", name, p.shard)
			}
			merged[name] = o
		}
	}
	return code, merged
}

func TestShardsUnionEqualsTheFullRunAcrossSelectionAndCostBook(t *testing.T) {
	for _, selection := range []struct {
		name    string
		changed bool
		extra   []string
	}{
		{"all packages", false, []string{"-all"}},
		{"selection by -since", true, []string{"-since", "HEAD"}},
	} {
		for _, warm := range []bool{false, true} {
			book := map[bool]string{false: "cold book", true: "warm book"}[warm]
			t.Run(selection.name+"/"+book, func(t *testing.T) {
				dir, seed := shardSetup(t, selection.changed)
				full := runShard(t, dir, cloneCache(t, seed, warm), "", selection.extra...)
				if full.code != 1 || len(full.pkgs) == 0 {
					t.Fatalf("full run: code %d packages %v", full.code, full.pkgs)
				}
				if got := len(full.pkgs); selection.changed && got != 6 || !selection.changed && got < 8 {
					t.Fatalf("full run covers %d packages: %v", got, slices.Sorted(maps.Keys(full.pkgs)))
				}
				for _, n := range []int{2, 3, 4, 8} {
					var parts []shardResult
					for i := 1; i <= n; i++ {
						shard := fmt.Sprintf("%d/%d", i, n)
						part := runShard(t, dir, cloneCache(t, seed, warm), shard, selection.extra...)
						if part.pkgs != nil && part.report.Shard != shard {
							t.Fatalf("shard %s: report says %q", shard, part.report.Shard)
						}
						parts = append(parts, part)
					}
					code, merged := mergeShards(t, parts)
					if code != full.code {
						t.Errorf("n=%d: merged exit %d, full %d", n, code, full.code)
					}
					if !maps.EqualFunc(merged, full.pkgs, func(a, b shardOutcome) bool {
						return a.Outcome == b.Outcome && maps.Equal(a.Tests, b.Tests)
					}) {
						t.Errorf("n=%d: merged shards differ from the full run\nmerged %v\nfull   %v", n, merged, full.pkgs)
					}
					again := make([]shardResult, 0, n)
					for i := 1; i <= n; i++ {
						again = append(again, runShard(t, dir, cloneCache(t, seed, warm), fmt.Sprintf("%d/%d", i, n), selection.extra...))
					}
					for i := range parts {
						if !slices.Equal(slices.Sorted(maps.Keys(parts[i].pkgs)), slices.Sorted(maps.Keys(again[i].pkgs))) {
							t.Errorf("n=%d shard %d: packages changed between two identical runs", n, i+1)
						}
					}
				}
			})
		}
	}
}

func TestShardThatSelectsNothingStillReportsItsShard(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, shardFixture())
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	write(t, dir, map[string]string{"p7/p.go": "package p7\n\nimport \"example.com/sh/p6\"\n\nfunc V() int { return p6.V() + 1 }\n\nconst Changed = 1\n"})
	seen := 0
	for i := 1; i <= 3; i++ {
		shard := fmt.Sprintf("%d/3", i)
		report, junit := filepath.Join(t.TempDir(), "r.json"), filepath.Join(t.TempDir(), "j.xml")
		code, _, errOut := run(t, dir, "-since", "HEAD", "-cache", filepath.Join(t.TempDir(), "c"), "-shard", shard, "-report", report, "-junit", junit, "--", "-count=1")
		if code != 0 {
			t.Fatalf("shard %s: exit %d err %q", shard, code, errOut)
		}
		raw, err := os.ReadFile(report)
		if err != nil {
			t.Fatalf("shard %s wrote no report: %v; stderr %q", shard, err, errOut)
		}
		r := readReport(t, report)
		if r.Shard != shard {
			t.Fatalf("shard %s report carries %q", shard, r.Shard)
		}
		seen += len(r.Packages)
		if _, err := os.Stat(junit); err != nil {
			t.Fatalf("shard %s wrote no junit: %v\n%s", shard, err, raw)
		}
	}
	if seen != 1 {
		t.Fatalf("shards ran %d packages, want the 1 selected", seen)
	}
}

func TestShardsOnOneMachineKeepTheirPartitionWhileTheCostBookUpdates(t *testing.T) {
	dir, seed := shardSetup(t, false)
	shared := cloneCache(t, seed, true)
	full := runShard(t, dir, cloneCache(t, seed, true), "", "-all")
	for _, n := range []int{2, 3, 4} {
		var parts []shardResult
		for i := 1; i <= n; i++ {
			parts = append(parts, runShard(t, dir, shared, fmt.Sprintf("%d/%d", i, n), "-all"))
		}
		_, merged := mergeShards(t, parts)
		if !maps.EqualFunc(merged, full.pkgs, func(a, b shardOutcome) bool { return a.Outcome == b.Outcome }) {
			t.Fatalf("n=%d: shards that share a cost book differ from the full run\nmerged %v\nfull   %v", n, slices.Sorted(maps.Keys(merged)), slices.Sorted(maps.Keys(full.pkgs)))
		}
	}
}

var splitFixture = map[string]string{
	"go.mod":          "module example.com/sp\n\ngo 1.22\n",
	"slow/s.go":       "package slow\n",
	"slow/s_test.go":  "package slow\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestOne(t *testing.T) { time.Sleep(600 * time.Millisecond) }\n\nfunc TestTwo(t *testing.T) { time.Sleep(600 * time.Millisecond) }\n\nfunc TestThree(t *testing.T) { t.Skip(\"later\") }\n",
	"fast/f.go":       "package fast\n",
	"fast/f_test.go":  "package fast\n\nimport \"testing\"\n\nfunc TestFast(t *testing.T) {}\n",
	"quick/q.go":      "package quick\n",
	"quick/q_test.go": "package quick\n\nimport \"testing\"\n\nfunc TestQuick(t *testing.T) {}\n",
}

func TestShardsWithSplitRunEveryTestOnceAndMergeIntoTheFullReport(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, splitFixture)
	seed := filepath.Join(t.TempDir(), "seed")
	if code, _, errOut := run(t, dir, "-all", "-cache", seed, "--", "-count=1"); code != 0 {
		t.Fatalf("seed run exit %d: %q", code, errOut)
	}
	full := runShard(t, dir, cloneCache(t, seed, true), "", "-all", "-split", "2")
	if len(full.pkgs["example.com/sp/slow"].Tests) != 3 {
		t.Fatalf("full split run lost tests: %v", full.pkgs)
	}
	for _, n := range []int{2, 3} {
		var parts []shardResult
		for i := 1; i <= n; i++ {
			parts = append(parts, runShard(t, dir, cloneCache(t, seed, true), fmt.Sprintf("%d/%d", i, n), "-all", "-split", "2"))
		}
		code, merged := mergeShards(t, parts)
		if code != 0 || !maps.EqualFunc(merged, full.pkgs, func(a, b shardOutcome) bool {
			return a.Outcome == b.Outcome && maps.Equal(a.Tests, b.Tests)
		}) {
			t.Fatalf("n=%d: code %d merged %v full %v", n, code, merged, full.pkgs)
		}
	}
}

func TestEveryShardOfAJUnitReportCarriesItsShard(t *testing.T) {
	dir, seed := shardSetup(t, false)
	for i := 1; i <= 2; i++ {
		junit := filepath.Join(t.TempDir(), "j.xml")
		shard := fmt.Sprintf("%d/2", i)
		runShard(t, dir, cloneCache(t, seed, true), shard, "-all", "-junit", junit)
		raw, err := os.ReadFile(junit)
		if err != nil || !strings.Contains(string(raw), `<property name="shard" value="`+shard+`"`) {
			t.Fatalf("shard %s junit: %v\n%s", shard, err, raw)
		}
	}
}

func TestShardsRunningAtOnceOnOneCacheFolderKeepEveryEntryAndOutcome(t *testing.T) {
	dir, seed := shardSetup(t, false)
	full := runShard(t, dir, cloneCache(t, seed, true), "", "-all")
	shared := filepath.Join(t.TempDir(), "shared")
	const n = 4
	parts := make([]shardResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			parts[i], errs[i] = runShardCached(t, dir, shared, fmt.Sprintf("%d/%d", i+1, n))
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	mergedCode, merged := mergeShards(t, parts)
	if mergedCode != full.code || !maps.EqualFunc(merged, full.pkgs, func(a, b shardOutcome) bool {
		return a.Outcome == b.Outcome && maps.Equal(a.Tests, b.Tests)
	}) {
		t.Fatalf("parallel shards: code %d, merged %v, full %v", mergedCode, merged, full.pkgs)
	}
	report := filepath.Join(t.TempDir(), "again.json")
	code, _, errOut := run(t, dir, "-all", "-cache", shared, "-report", report)
	again := readReport(t, report)
	if code != full.code || !maps.EqualFunc(outcomes(again), full.pkgs, func(a, b shardOutcome) bool { return a.Outcome == b.Outcome }) {
		t.Fatalf("a run over the cache the shards wrote differs: code %d %v err %q", code, outcomes(again), errOut)
	}
	for _, p := range again.Packages {
		if p.Outcome == telemetry.Pass && !p.Cached {
			t.Fatalf("package %s did not replay from the entries the parallel shards wrote", p.Name)
		}
	}
	torn, err := filepath.Glob(filepath.Join(shared, "*", ".tmp-*"))
	if err != nil || len(torn) != 0 {
		t.Fatalf("temporary files left behind: %v %v", torn, err)
	}
}

func TestShardedRunsRecordTheCostBookSafely(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, shardFixture())
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	shared := filepath.Join(t.TempDir(), "shared")
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	const n = 3
	var first []shardResult
	for i := 1; i <= n; i++ {
		first = append(first, runShard(t, dir, shared, fmt.Sprintf("%d/%d", i, n), "-all"))
	}
	files, _ := filepath.Glob(filepath.Join(shared, "costs", "*.shard-*of3-*.json"))
	if len(files) != n {
		t.Fatalf("each shard must save its own cost file, got %v", files)
	}
	if base, _ := filepath.Glob(filepath.Join(shared, "costs", strings.Repeat("?", 64)+".json")); len(base) != 0 {
		t.Fatalf("a sharded run wrote the shared book: %v", base)
	}
	book := cost.Open(shared, root)
	for _, p := range first {
		for name, o := range p.pkgs {
			if _, ok := book.Get(name); !ok && o.Outcome != telemetry.NoTests {
				t.Errorf("no cost recorded for %s", name)
			}
		}
	}
}

func machineThatLearned(t *testing.T, root string, seconds func(i int) float64) string {
	t.Helper()
	cache := filepath.Join(t.TempDir(), "machine")
	book := cost.Open(cache, root).Clock(time.Now)
	for i := 1; i <= 7; i++ {
		book.Record(fmt.Sprintf("example.com/sh/p%d", i), cost.Entry{Seconds: seconds(i)})
	}
	if err := book.Save(); err != nil {
		t.Fatal(err)
	}
	return cache
}

func TestShardsOnMachinesThatLearnedOtherTimesRunEveryPackageOnce(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, shardFixture())
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com/sh/bare"}
	patterns := []string{"./bare"}
	for i := 1; i <= 7; i++ {
		want = append(want, fmt.Sprintf("example.com/sh/p%d", i))
		patterns = append(patterns, fmt.Sprintf("./p%d", i))
	}
	reversed := slices.Clone(patterns)
	slices.Reverse(reversed)
	split := regexp.MustCompile(`shard \d/\d: \d+ packages, split (\S+) of 8\n`)
	sums := map[string]bool{}
	for n := 1; n <= 5; n++ {
		var ran []string
		failed, shown := false, map[string]bool{}
		for i := 1; i <= n; i++ {
			seconds, order := func(i int) float64 { return float64(i * i) }, patterns
			if i%2 == 0 {
				seconds, order = func(i int) float64 { return float64((8 - i) * (8 - i)) }, reversed
			}
			report := filepath.Join(t.TempDir(), "report.json")
			args := append([]string{"-all", "-cache", machineThatLearned(t, root, seconds), "-report", report, "-shard", fmt.Sprintf("%d/%d", i, n), "-count=1"}, order...)
			code, _, errOut := run(t, dir, args...)
			if m := split.FindStringSubmatch(errOut); m != nil {
				shown[m[1]] = true
			}
			ran = append(ran, slices.Collect(maps.Keys(outcomes(readReport(t, report))))...)
			failed = failed || code != 0
		}
		if slices.Sort(ran); !slices.Equal(ran, want) || !failed {
			t.Errorf("n=%d: the shards ran %v, want every package once; the failing one was seen: %v", n, ran, failed)
		}
		if len(shown) != 1 {
			t.Errorf("n=%d: the shards print the splits %v, want one", n, slices.Collect(maps.Keys(shown)))
		}
		maps.Copy(sums, shown)
	}
	if len(sums) != 5 {
		t.Errorf("five numbers of shards print %d checksums", len(sums))
	}
}

func TestShardsOnMachinesThatSelectOtherPackagesLoseNone(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, shardFixture())
	write(t, dir, map[string]string{"notes.txt": "one\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	records := filepath.Join(t.TempDir(), "records")
	if code, _, errOut := run(t, dir, "-all", "-cache", records); code != 1 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	write(t, dir, map[string]string{"notes.txt": "two\n", "p2/p.go": "package p2\n\nimport \"example.com/sh/p1\"\n\nfunc V() int { return p1.V() + 1 }\n\nconst Changed = 1\n"})
	full := map[bool]shardResult{}
	for _, known := range []bool{false, true} {
		cache := filepath.Join(t.TempDir(), "empty")
		if known {
			cache = cloneCache(t, records, true)
		}
		full[known] = runShard(t, dir, cache, "", "-since", "HEAD")
	}
	if len(full[true].pkgs) >= len(full[false].pkgs) {
		t.Fatalf("both machines select the same, so the case proves nothing: %v and %v", slices.Sorted(maps.Keys(full[true].pkgs)), slices.Sorted(maps.Keys(full[false].pkgs)))
	}
	for _, first := range []bool{false, true} {
		ran := map[string]int{}
		for i, known := range []bool{first, !first} {
			cache := filepath.Join(t.TempDir(), "empty")
			if known {
				cache = cloneCache(t, records, true)
			}
			for p := range runShard(t, dir, cache, fmt.Sprintf("%d/2", i+1), "-since", "HEAD").pkgs {
				ran[p]++
			}
		}
		for p := range full[true].pkgs {
			if ran[p] != 1 {
				t.Errorf("shard 1 has records: %v: %s, which both machines select, ran %d times", first, p, ran[p])
			}
		}
	}
}

func TestAShardThatCannotReadThePackageListDoesNotPassUnseen(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, shardFixture())
	write(t, dir, map[string]string{"go.mod": "module example.com/sh\n\ngo 1.22\n\nrequire example.com/nowhere\n"})
	for _, shard := range []string{"1/2", "2/2"} {
		code, _, errOut := run(t, dir, "-all", "-cache", filepath.Join(t.TempDir(), "c"), "-shard", shard)
		if code == 0 || !strings.Contains(errOut, "no package list to shard") {
			t.Errorf("shard %s: exit %d, want a failure as from go test: %s", shard, code, errOut)
		}
	}
}
