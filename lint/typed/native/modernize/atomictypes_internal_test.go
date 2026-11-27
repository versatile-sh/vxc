package modernize

import (
	"strings"
	"testing"
	"unicode"
)

func TestCapitalizeGivesWhatStringsTitleGaveOnEveryTypeNameTheFixSees(t *testing.T) {
	verbs := []string{"CompareAndSwap", "Add", "Load", "Store", "Swap", "And", "Or"}
	seen := map[string]bool{}
	for _, fn := range syncAtomicFuncs {
		for _, verb := range verbs {
			if rest, ok := strings.CutPrefix(fn, verb); ok {
				seen[strings.ToLower(rest)] = true
				break
			}
		}
	}
	titled := map[string]string{
		"int32":   "Int32",
		"int64":   "Int64",
		"uint32":  "Uint32",
		"uint64":  "Uint64",
		"uintptr": "Uintptr",
	}
	if len(seen) != len(titled) {
		t.Fatalf("the sync/atomic functions take pointers to %v, want %v", seen, titled)
	}
	for name, want := range titled {
		if !seen[name] {
			t.Fatalf("%s is not a type the sync/atomic functions take a pointer to: %v", name, seen)
		}
		if strings.IndexFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) >= 0 {
			t.Errorf("%q holds a word separator, where strings.Title would capitalize more than its first letter", name)
		}
		if got := capitalize(name); got != want {
			t.Errorf("capitalize(%q) = %q, strings.Title gave %q", name, got, want)
		}
	}
}
