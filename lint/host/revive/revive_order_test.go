package revive

import (
	"fmt"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestReviveRulesRunInNameOrderEveryTime(t *testing.T) {
	names := []string{"var-naming", "unused-parameter", "errorf", "empty-block", "context-keys-type", "increment-decrement", "struct-tag", "unreachable-code", "error-strings", "bare-return"}
	settings := typedapi.ReviveSettings{}
	for _, n := range names {
		settings.Rules = append(settings.Rules, typedapi.ReviveRule{Name: n})
	}
	first := ""
	for range 50 {
		r, err := reviveSetup(settings)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(r.rules))
		for _, rule := range r.rules {
			got = append(got, rule.Name())
		}
		if !slices.IsSorted(got) {
			t.Fatalf("rules not in name order: %v", got)
		}
		if s := fmt.Sprint(got); first == "" {
			first = s
		} else if s != first {
			t.Fatalf("rule order changed between runs:\n%s\n%s", first, s)
		}
	}
}
