package accept

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMatchedTypecheckStillExposesLoadFailure(t *testing.T) {
	r := Repo{Repo: "ehang-io/nps", Commit: "pinned"}
	base, change := newSide(SideGolangci, r), newSide(SideReadthrough, r)
	f := finding("cmd/npc/npc.go", 1, 0, "typecheck", "main redeclared in this block")
	base.Lint.Findings, change.Lint.Findings = []Finding{f}, []Finding{f}
	base.Lint.Exit, change.Lint.Exit = 1, 1

	cmp := accepted(t, base, change)
	if cmp.Verdict != verdictIdentical || cmp.Matched != 1 {
		t.Fatalf("diagnostic comparison changed: %s/%d", cmp.Verdict, cmp.Matched)
	}
	var report strings.Builder
	if err := WriteReport(&report, Summary{Repos: []RepoResult{repoResult(r, base, change, cmp)}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.String(), "identical (typecheck 1 / 1, no benchmark)") {
		t.Fatal("report did not distinguish parity from benchmark eligibility")
	}
	for _, result := range []any{cmp, repoResult(r, base, change, cmp)} {
		raw, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		for _, side := range []string{"golangci", "vxc"} {
			var totals map[string]json.RawMessage
			if err := json.Unmarshal(fields[side], &totals); err != nil {
				t.Fatal(err)
			}
			if got := string(totals["typecheckFindings"]); got != "1" {
				t.Fatalf("%T %s typecheckFindings=%q, want 1", result, side, got)
			}
		}
	}
}
