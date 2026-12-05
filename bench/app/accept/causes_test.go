package accept

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCheckConfigNoneRefusesARootConfig(t *testing.T) {
	dir := t.TempDir()
	if err := checkConfig(dir, NoConfig); err != nil {
		t.Fatalf("no config at the root: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yaml"), []byte("version: \"2\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkConfig(dir, NoConfig); err == nil {
		t.Fatal("config none accepted a tree whose .golangci.yaml discovery would read")
	}
}

func TestNoConfigMigrateIsNotMissingLinter(t *testing.T) {
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	change := newSide(SideMigrate, Repo{Repo: "o/n"})
	change.Overrides = []string{noConfigNote}
	base.Lint.Findings = []Finding{finding("a.go", 1, 1, "errcheck", "Error return value of `f` is not checked")}
	c, err := Compare(base, change, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Classes[classMissing] != 1 || c.Classes[classMissingLinter] != 0 {
		t.Fatalf("classes %v: with no config there is nothing vxc migrate could have ported", c.Classes)
	}
}

func cmpOf(repo, path string, ds ...Difference) Comparison {
	return Comparison{Repo: repo, Path: path, Differences: ds}
}

func TestCausesRankByRepositoriesAndFallBackToClassAndLinter(t *testing.T) {
	doc := Finding{Linter: "doc-comment", Message: "inline comment: delete it"}
	errc := Finding{Linter: "errcheck", Message: "Error return value of `x` is not checked"}
	sa := Finding{Linter: "staticcheck", Rule: "SA1019", Message: "SA1019: old"}
	cmps := []Comparison{
		cmpOf("a/a", SideReadthrough, Difference{Class: classExtra, Finding: &doc}, Difference{Class: classExtra, Finding: &doc}, Difference{Class: classMissing, Finding: &sa}),
		cmpOf("b/b", SideMigrate, Difference{Class: classExtra, Finding: &doc}, Difference{Class: classMissing, Finding: &errc}),
		cmpOf("c/c", SideMigrate, Difference{Class: classMissing, Finding: &errc}, Difference{Class: classKnown, Finding: &errc}),
	}
	rules := []CauseRule{{ID: "defaults", Title: "vxlint defaults", Issue: "https://github.com/o/r/issues/1", Path: "*", Config: "none", Class: classExtra, Linter: "doc-comment", Match: "."}}
	cs, breakdowns, err := Causes(rules, cmps, map[string]string{"a/a": NoConfig, "b/b": NoConfig, "c/c": "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 3 {
		t.Fatalf("causes %+v", cs)
	}
	if cs[0].ID != "defaults" || cs[0].Repos != 2 || cs[0].Differences != 3 || cs[0].PathRepos[SideReadthrough] != 1 || cs[0].PathRepos[SideMigrate] != 1 {
		t.Fatalf("first cause %+v", cs[0])
	}
	if cs[1].ID != "auto/missing-finding/errcheck" || cs[1].Repos != 2 || cs[1].Differences != 2 {
		t.Fatalf("second cause %+v: the known difference must not count", cs[1])
	}
	if cs[2].ID != "auto/missing-finding/staticcheck/SA1019" {
		t.Fatalf("third cause %+v", cs[2])
	}
	want := []BreakdownRow{{Cause: "auto/missing-finding/errcheck", Class: classMissing, Linter: "errcheck", Count: 1}, {Cause: "known", Class: classKnown, Linter: "errcheck", Count: 1}}
	if got := breakdowns[breakdownKey("c/c", SideMigrate)]; !reflect.DeepEqual(got, want) {
		t.Fatalf("breakdown of c/c = %+v, want every class counted, known included", got)
	}
	if again := RankCauses(nil, breakdowns); len(again) != len(cs) || again[0].ID != cs[0].ID || again[0].Repos != cs[0].Repos || again[0].Differences != cs[0].Differences || again[1].Differences != cs[1].Differences {
		t.Fatalf("ranking from the breakdowns alone = %+v, want %+v", again, cs)
	}
	if _, _, err := Causes([]CauseRule{{ID: "x", Title: "t", Match: "."}}, nil, nil); err == nil {
		t.Fatal("a cause with no issue link was accepted")
	}
}

func TestHeadlineCountsFailedApart(t *testing.T) {
	rs := []RepoResult{
		{Repo: "a/a", Path: SideReadthrough, Verdict: verdictIdentical},
		{Repo: "k/k", Path: SideReadthrough, Verdict: verdictKnown, Failed: []string{SideGolangci, SideReadthrough}},
		{Repo: "b/b", Path: SideReadthrough, Verdict: verdictDifferent},
		{Repo: "c/c", Path: SideReadthrough, Verdict: verdictDifferent, Failed: []string{SideGolangci}},
		{Repo: "a/a", Path: SideMigrate, Verdict: verdictDifferent, Failed: []string{SideMigrate}},
	}
	s := summarize("d", "c", nil, "go", rs)
	s.Excluded = []Excluded{{Repo: "x/x", Commit: "0123456789abcdef", Reason: "a book"}}
	want := []Headline{{Path: SideReadthrough, Identical: 1, Known: 1, Different: 1, Failed: 1}, {Path: SideMigrate, Failed: 1}}
	for i, h := range want {
		if s.Headline[i] != h {
			t.Fatalf("headline %d = %+v, want %+v", i, s.Headline[i], h)
		}
	}
	var b bytes.Buffer
	if err := WriteReport(&b, s); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"| vxc-readthrough | 1 | 1 | 1 |", "## Excluded", "| x/x |", "a book"} {
		if !strings.Contains(b.String(), w) {
			t.Errorf("report lacks %q", w)
		}
	}
}

func TestCommittedCauseRankingFollowsFromTheBreakdowns(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "accept", "results", "*", "summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var s Summary
		if err := json.Unmarshal(b, &s); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if len(s.Causes) == 0 {
			continue
		}
		breakdowns := map[string][]BreakdownRow{}
		for _, r := range s.Repos {
			breakdowns[breakdownKey(r.Repo, r.Path)] = r.Breakdown
		}
		again := RankCauses(nil, breakdowns)
		if len(again) != len(s.Causes) {
			t.Fatalf("%s: %d causes from the breakdowns, %d committed", f, len(again), len(s.Causes))
		}
		for i, c := range s.Causes {
			a := again[i]
			if a.ID != c.ID || a.Repos != c.Repos || a.Differences != c.Differences || !reflect.DeepEqual(a.PathRepos, c.PathRepos) {
				t.Fatalf("%s: cause %d is %+v from the breakdowns, %+v committed", f, i, a, c)
			}
		}
	}
}

func failedLint(name string, exit int) Side {
	s := newSide(name, Repo{Repo: "o/n", Commit: "c"})
	s.Steps = []Step{{Name: "lint", Exit: exit}}
	s.Lint.Exit = exit
	s.Lint.Errors = []string{"typechecking error: no non-test Go files in " + name + "/proto"}
	return s
}

func acceptedRules(t *testing.T) []CauseRule {
	t.Helper()
	rules, err := readJSONL[CauseRule](filepath.Join("..", "..", "..", "accept", "causes.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return rules
}

func accepted(t *testing.T, base, change Side) Comparison {
	t.Helper()
	c, err := Compare(base, change, nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err = Accept(c, acceptedRules(t), "1")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSameFailureOnBothSidesIsKnown(t *testing.T) {
	c := accepted(t, failedLint(SideGolangci, 7), failedLint(SideReadthrough, 7))
	if c.Verdict != verdictKnown || c.Classes[classKnown] != 2 || c.Classes[classExit] != 0 {
		t.Fatalf("verdict %s classes %v", c.Verdict, c.Classes)
	}
}

func TestOneSidedOrDifferentFailuresStayDifferent(t *testing.T) {
	for name, change := range map[string]Side{
		"other exit":       failedLint(SideReadthrough, 3),
		"change completes": newSide(SideReadthrough, Repo{Repo: "o/n", Commit: "c"}),
	} {
		if c := accepted(t, failedLint(SideGolangci, 7), change); c.Verdict != verdictDifferent {
			t.Fatalf("%s: verdict %s classes %v", name, c.Verdict, c.Classes)
		}
	}
	if c := accepted(t, newSide(SideGolangci, Repo{Repo: "o/n", Commit: "c"}), failedLint(SideReadthrough, 7)); c.Verdict != verdictDifferent {
		t.Fatalf("a change side that fails alone is known: %s", c.Verdict)
	}
}

func TestSameFailurePlusAFindingDifferenceStaysDifferent(t *testing.T) {
	base, change := failedLint(SideGolangci, 7), failedLint(SideReadthrough, 7)
	change.Lint.Findings = []Finding{finding("a.go", 1, 1, "govet", "only vxc")}
	if c := accepted(t, base, change); c.Verdict != verdictDifferent || c.Classes[classExtra] != 1 {
		t.Fatalf("verdict %s classes %v", c.Verdict, c.Classes)
	}
}

func TestAcceptedTypecheckNeedsTheRunnerEnvironmentSignature(t *testing.T) {
	env := finding("a.go", 1, 1, "typecheck", "could not import x (-: # x\nPackage gl was not found in the pkg-config search path.)")
	other := finding("a.go", 1, 1, "typecheck", "could not import y (undefined: z)")
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	change := newSide(SideReadthrough, Repo{Repo: "o/n"})
	base.Lint.Findings = []Finding{env}
	if c := accepted(t, base, change); c.Verdict != verdictKnown {
		t.Fatalf("an unloadable cgo package of the runner: verdict %s classes %v", c.Verdict, c.Classes)
	}
	base.Lint.Findings = []Finding{other}
	if c := accepted(t, base, change); c.Verdict != verdictDifferent {
		t.Fatalf("a typecheck finding without the signature: verdict %s", c.Verdict)
	}
}

func TestAcceptedV1ScopeLintersOnly(t *testing.T) {
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	change := newSide(SideReadthrough, Repo{Repo: "o/n"})
	base.Lint.Findings = []Finding{finding("a.go", 1, 1, "wsl_v5", "missing whitespace"), finding("a.go", 2, 1, "exhaustruct_v5", "missing fields")}
	if c := accepted(t, base, change); c.Verdict != verdictKnown {
		t.Fatalf("verdict %s classes %v", c.Verdict, c.Classes)
	}
	base.Lint.Findings = append(base.Lint.Findings, finding("a.go", 3, 1, "errcheck", "Error return value of `f` is not checked"))
	if c := accepted(t, base, change); c.Verdict != verdictDifferent || c.Classes[classMissing] != 1 {
		t.Fatalf("verdict %s classes %v", c.Verdict, c.Classes)
	}
}

func TestVxcCrashNeverCountsAsTheSameFailure(t *testing.T) {
	base := failedLint(SideGolangci, 3)
	for _, text := range []string{"panic: nil type in emitConv", "goroutine 1 [running]:", "typed-ir-panic", "internal error: x", "fatal error: runtime: out of memory", "SIGSEGV"} {
		change := failedLint(SideReadthrough, 3)
		change.Lint.Errors = []string{text}
		if c := accepted(t, base, change); c.Verdict != verdictDifferent {
			t.Fatalf("%q: verdict %s classes %v", text, c.Verdict, c.Classes)
		}
	}
}

func TestAcceptedTypecheckIsGolangciSideOnly(t *testing.T) {
	env := finding("a.go", 1, 1, "typecheck", "could not import x (-: # x\nPackage gl was not found in the pkg-config search path.)")
	base := newSide(SideGolangci, Repo{Repo: "o/n"})
	change := newSide(SideReadthrough, Repo{Repo: "o/n"})
	change.Lint.Findings = []Finding{env}
	if c := accepted(t, base, change); c.Verdict != verdictDifferent {
		t.Fatalf("a vxc-only typecheck finding: verdict %s classes %v", c.Verdict, c.Classes)
	}
	bare := finding("a.go", 1, 1, "typecheck", "build failed: fatal error: x.h: No such file or directory")
	base.Lint.Findings, change.Lint.Findings = []Finding{bare}, nil
	if c := accepted(t, base, change); c.Verdict != verdictDifferent {
		t.Fatalf("a message outside could not import: verdict %s", c.Verdict)
	}
}

func committedVerdict(t *testing.T, repo, path string, base, change []Finding) Comparison {
	t.Helper()
	known, err := readJSONL[Known](filepath.Join("..", "..", "..", "accept", "known-differences.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	b, ch := newSide(SideGolangci, Repo{Repo: repo}), newSide(path, Repo{Repo: repo})
	b.Lint.Findings, ch.Lint.Findings = base, change
	c, err := Compare(b, ch, known)
	if err != nil {
		t.Fatal(err)
	}
	if c, err = Accept(c, acceptedRules(t), "1"); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTypecheckRaceOfNpsAndPodmanIsKnown(t *testing.T) {
	const btrfs = " (/home/runner/go/pkg/mod/go.podman.io/storage@v1/drivers/btrfs/version.go:6:10: fatal error: btrfs/version.h: No such file or directory)"
	const vendored = " (vendor/go.podman.io/storage/drivers/btrfs/btrfs.go:11:10: fatal error: btrfs/ioctl.h: No such file or directory)"
	npcCmd := finding("cmd/npc/npc.go", 1, 0, "typecheck", ": # ehang.io/nps/cmd/npc\ncmd/npc/sdk.go:46:6: main redeclared in this block\n\tcmd/npc/npc.go:44:6: other declaration of main")
	npcGui := finding("gui/npc/npc.go", 10, 2, "typecheck", "could not import fyne.io/fyne/v2/app (-: # github.com/go-gl/gl/v3.2-core/gl\nPackage gl was not found in the pkg-config search path.)")
	driver := finding("libpod/driver/driver.go", 5, 2, "typecheck", "could not import go.podman.io/storage"+btrfs)
	layer := finding("libpod/layers/layer.go", 3, 17, "typecheck", "could not import go.podman.io/storage"+btrfs)
	for name, tc := range map[string]struct {
		repo, path   string
		base, change []Finding
		verdict      string
	}{
		"nps, golangci-lint reports gui/npc":      {"ehang-io/nps", SideReadthrough, []Finding{npcGui}, []Finding{npcCmd}, verdictKnown},
		"nps, golangci-lint reports both":         {"ehang-io/nps", SideReadthrough, []Finding{npcCmd, npcGui}, []Finding{npcCmd}, verdictKnown},
		"podman, golangci-lint reports driver":    {"podman-container-tools/podman", SideReadthrough, []Finding{driver}, []Finding{driver, layer}, verdictKnown},
		"podman, golangci-lint reports layers":    {"podman-container-tools/podman", SideReadthrough, []Finding{layer}, []Finding{driver, layer}, verdictKnown},
		"another repository":                      {"o/n", SideReadthrough, []Finding{npcGui}, []Finding{npcCmd}, verdictDifferent},
		"nps, another failing package":            {"ehang-io/nps", SideReadthrough, nil, []Finding{finding("cmd/nps/nps.go", 1, 0, "typecheck", ": # ehang.io/nps/cmd/nps\nx")}, verdictDifferent},
		"podman, vxc only, another import":        {"podman-container-tools/podman", SideReadthrough, nil, []Finding{finding("a.go", 1, 1, "typecheck", "could not import x (y)")}, verdictDifferent},
		"podman migrate, the vendored path stays": {"podman-container-tools/podman", SideMigrate, []Finding{driver}, []Finding{finding(driver.File, driver.Line, driver.Col, "typecheck", "could not import go.podman.io/storage"+vendored), layer}, verdictDifferent},
	} {
		if c := committedVerdict(t, tc.repo, tc.path, tc.base, tc.change); c.Verdict != tc.verdict {
			t.Errorf("%s: verdict %s, want %s; classes %v", name, c.Verdict, tc.verdict, c.Classes)
		}
	}
}

func TestReviveRuleOrderOfWeKnoraIsKnown(t *testing.T) {
	const repo = "Tencent/WeKnora"
	exported := Finding{File: "a/adapter.go", Line: 85, Col: 1, Linter: "revive", Rule: "exported", Message: "exported: exported method A.H should have comment or be unexported"}
	unused := Finding{File: "a/adapter.go", Line: 85, Col: 41, Linter: "revive", Rule: "unused-parameter", Message: "unused-parameter: parameter 'c' seems to be unused, consider removing or renaming it as _"}
	receiver := Finding{File: "a/adapter.go", Line: 85, Col: 1, Linter: "revive", Rule: "receiver-naming", Message: "receiver-naming: receiver name m should be consistent with previous receiver name s for A"}
	other := Finding{File: "a/adapter.go", Line: 90, Col: 1, Linter: "revive", Rule: "exported", Message: "exported: exported method A.G should have comment or be unexported"}
	vet := Finding{File: "a/adapter.go", Line: 85, Col: 41, Linter: "govet", Message: "unusedresult: x"}
	for name, tc := range map[string]struct {
		repo, path   string
		base, change []Finding
		verdict      string
	}{
		"golangci-lint keeps unused-parameter": {repo, SideReadthrough, []Finding{unused}, []Finding{exported}, verdictKnown},
		"migrate path":                         {repo, SideMigrate, []Finding{unused}, []Finding{exported}, verdictKnown},
		"golangci-lint keeps unused-parameter, vxc receiver-naming": {repo, SideReadthrough, []Finding{unused}, []Finding{receiver}, verdictKnown},
		"migrate path, receiver-naming":                             {repo, SideMigrate, []Finding{unused}, []Finding{receiver}, verdictKnown},
		"receiver-naming against another linter":                    {repo, SideReadthrough, []Finding{vet}, []Finding{receiver}, verdictDifferent},
		"receiver-naming at another column":                         {repo, SideReadthrough, []Finding{receiver}, []Finding{{File: receiver.File, Line: 85, Col: 5, Linter: "revive", Rule: "receiver-naming", Message: receiver.Message}}, verdictDifferent},
		"golangci-lint keeps exported":                              {repo, SideReadthrough, []Finding{exported}, []Finding{exported}, verdictIdentical},
		"a missing line":                                            {repo, SideReadthrough, []Finding{unused, other}, []Finding{exported}, verdictDifferent},
		"an extra line":                                             {repo, SideReadthrough, []Finding{unused}, []Finding{exported, other}, verdictDifferent},
		"two rules against one on the same line":                    {repo, SideReadthrough, []Finding{unused, exported}, []Finding{exported, unused, {File: unused.File, Line: 85, Col: 5, Linter: "revive", Rule: "var-naming", Message: "var-naming: x"}}, verdictDifferent},
		"another revive rule on the line":                           {repo, SideReadthrough, []Finding{unused}, []Finding{{File: unused.File, Line: 85, Col: 5, Linter: "revive", Rule: "var-naming", Message: "var-naming: x"}}, verdictDifferent},
		"the same rule at another column":                           {repo, SideReadthrough, []Finding{unused}, []Finding{{File: unused.File, Line: 85, Col: 2, Linter: "revive", Rule: "unused-parameter", Message: unused.Message}}, verdictDifferent},
		"another linter on the line":                                {repo, SideReadthrough, []Finding{vet}, []Finding{exported}, verdictDifferent},
		"another repository":                                        {"o/n", SideReadthrough, []Finding{unused}, []Finding{exported}, verdictDifferent},
	} {
		if c := committedVerdict(t, tc.repo, tc.path, tc.base, tc.change); c.Verdict != tc.verdict {
			t.Errorf("%s: verdict %s, want %s; classes %v", name, c.Verdict, tc.verdict, c.Classes)
		}
	}
}

func TestReviveVarNamingOrderOfWeKnoraIsKnown(t *testing.T) {
	const repo = "Tencent/WeKnora"
	const allCaps = "var-naming: don't use ALL_CAPS in Go names; use CamelCase"
	agentGolangci := Finding{File: "internal/application/service/agent_service.go", Line: 37, Col: 7, Linter: "revive", Rule: "var-naming", Message: allCaps}
	agentVxc := Finding{File: agentGolangci.File, Line: 37, Col: 7, Linter: "revive", Rule: "exported", Message: "exported: exported const MAX_ITERATIONS should have comment or be unexported"}
	chatGolangci := Finding{File: "internal/types/chat_manage.go", Line: 397, Col: 2, Linter: "revive", Rule: "var-naming", Message: allCaps}
	chatVxc := Finding{File: chatGolangci.File, Line: 397, Col: 2, Linter: "revive", Rule: "exported", Message: "exported: exported const LOAD_HISTORY should have comment (or a comment on this block) or be unexported"}
	otherNaming := Finding{File: agentGolangci.File, Line: 37, Col: 7, Linter: "revive", Rule: "var-naming", Message: "var-naming: var maxIds should be maxIDs"}
	for name, tc := range map[string]struct {
		repo, path   string
		base, change []Finding
		verdict      string
	}{
		"both pairs, readthrough":                  {repo, SideReadthrough, []Finding{agentGolangci, chatGolangci}, []Finding{agentVxc, chatVxc}, verdictKnown},
		"both pairs, migrate":                      {repo, SideMigrate, []Finding{agentGolangci, chatGolangci}, []Finding{agentVxc, chatVxc}, verdictKnown},
		"another var-naming message":               {repo, SideReadthrough, []Finding{otherNaming}, []Finding{agentVxc}, verdictDifferent},
		"another var-naming message on vxc":        {repo, SideReadthrough, []Finding{agentVxc}, []Finding{otherNaming}, verdictDifferent},
		"another repository":                       {"o/n", SideReadthrough, []Finding{agentGolangci}, []Finding{agentVxc}, verdictDifferent},
		"a pair plus a line only golangci reports": {repo, SideReadthrough, []Finding{agentGolangci, chatGolangci}, []Finding{agentVxc}, verdictDifferent},
	} {
		if c := committedVerdict(t, tc.repo, tc.path, tc.base, tc.change); c.Verdict != tc.verdict {
			t.Errorf("%s: verdict %s, want %s; classes %v", name, c.Verdict, tc.verdict, c.Classes)
		}
	}
}

func TestTypecheckRaceOfPhotoprismIsKnown(t *testing.T) {
	const repo = "photoprism/photoprism"
	const header = "fatal error: tensorflow/c/c_api.h: No such file or directory\n   20 | // #include \"tensorflow/c/c_api.h\"\n      |           ^~~~~~~~~~~~~~~~~~~~~~\ncompilation terminated."
	const cgo = "(-: # github.com/wamuir/graft/tensorflow\n/home/runner/go/pkg/mod/github.com/wamuir/graft@v0.10.0/tensorflow/context.go:20:11: " + header + ")"
	govips := finding("internal/thumb/filter.go", 4, 2, "typecheck", "could not import github.com/davidbyttow/govips/v2/vips (-: # github.com/davidbyttow/govips/v2/vips\n# [pkg-config --cflags  -- vips]\nPackage vips was not found in the pkg-config search path.)")
	tensorflow := []Finding{
		finding("internal/ai/tensorflow/image.go", 9, 5, "typecheck", "could not import github.com/wamuir/graft/tensorflow "+cgo),
		finding("internal/ai/tensorflow/image.go", 10, 2, "typecheck", "could not import github.com/wamuir/graft/tensorflow/op (/home/runner/go/pkg/mod/github.com/wamuir/graft@v0.10.0/tensorflow/op/gradients.go:22:5: could not import github.com/wamuir/graft/tensorflow "+cgo+")"),
		finding("internal/ai/tensorflow/image.go", 84, 2, "typecheck", "declared and not used: tensor"),
	}
	for name, tc := range map[string]struct {
		repo, path   string
		base, change []Finding
		verdict      string
	}{
		"golangci-lint reports govips":            {repo, SideReadthrough, []Finding{govips}, tensorflow, verdictKnown},
		"golangci-lint reports govips, migrate":   {repo, SideMigrate, []Finding{govips}, tensorflow, verdictKnown},
		"golangci-lint reports the graft set":     {repo, SideReadthrough, tensorflow, tensorflow, verdictIdentical},
		"another repository":                      {"o/n", SideReadthrough, []Finding{govips}, tensorflow, verdictDifferent},
		"another import of the same package":      {repo, SideReadthrough, []Finding{govips}, []Finding{finding("internal/ai/tensorflow/image.go", 11, 2, "typecheck", "could not import github.com/wamuir/graft/other (x)")}, verdictDifferent},
		"a graft line outside the typecheck race": {repo, SideReadthrough, nil, []Finding{finding("a.go", 1, 1, "govet", "could not import github.com/wamuir/graft/tensorflow (x)")}, verdictDifferent},
	} {
		if c := committedVerdict(t, tc.repo, tc.path, tc.base, tc.change); c.Verdict != tc.verdict {
			t.Errorf("%s: verdict %s, want %s; classes %v", name, c.Verdict, tc.verdict, c.Classes)
		}
	}
}
