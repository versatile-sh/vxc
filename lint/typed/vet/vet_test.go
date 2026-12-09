package vet_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/full"
	"github.com/versatile-sh/vxc/lint/typed/vet"
)

func TestEveryPassIsTheAnalyzerVxlintRunsUnderItsName(t *testing.T) {
	as, err := vet.Select(vet.Names())
	if err != nil {
		t.Fatal(err)
	}
	if len(as) != 35 {
		t.Fatalf("the vet set has %d passes, want 35", len(as))
	}
	for _, a := range as {
		r, ok := full.Registry[a.Name]
		switch {
		case !ok || r.Linter != "govet":
			t.Errorf("%s is not a govet pass of the full registry", a.Name)
		case r.Native != nil && a.Analyzer != r.Native:
			t.Errorf("%s runs %p, the full registry runs its port %p", a.Name, a.Analyzer, r.Native)
		case r.Native == nil && a.Analyzer != r.Analyzer:
			t.Errorf("%s runs %p, the full registry runs %p", a.Name, a.Analyzer, r.Analyzer)
		case a.Ext != nil:
			t.Errorf("%s carries a hosted extension", a.Name)
		}
	}
}

func TestSelectNamesThePassItDoesNotKnow(t *testing.T) {
	if _, err := vet.Select([]string{"printf", "SA4006"}); err == nil || !strings.Contains(err.Error(), `"SA4006"`) {
		t.Errorf("Select(SA4006) = %v, want an error naming it", err)
	}
}

func TestTheVetSetLinksNoHostedLinter(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for dep := range strings.FieldsSeq(string(out)) {
		for _, banned := range []string{"github.com/versatile-sh/vxc/lint/host", "github.com/versatile-sh/vxc/tools/", "github.com/versatile-sh/vxc/lint/typed/full", "github.com/versatile-sh/vxc/lint/typed/native/ir", "github.com/versatile-sh/vxc/lint/typed/native/wrapcheck"} {
			if dep == banned || strings.HasPrefix(dep, banned+"/") || strings.HasSuffix(banned, "/") && strings.HasPrefix(dep, banned) {
				t.Errorf("the vet set links %s", dep)
			}
		}
		if dep == "github.com/versatile-sh/vxc/lint/typed/native" {
			t.Errorf("the vet set links the whole native registry")
		}
	}
}
