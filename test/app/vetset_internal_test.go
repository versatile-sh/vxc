package app

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/vet"
)

func TestEveryPassGoTestCanRunIsInTheVetSet(t *testing.T) {
	as, err := vet.Select(vetSuite)
	if err != nil {
		t.Fatal(err)
	}
	if len(as) != len(vetSuite) {
		t.Errorf("the vet set selects %d of the %d passes of -vet=all", len(as), len(vetSuite))
	}
	if missing := slices.DeleteFunc(slices.Clone(goTestVet), func(n string) bool { return slices.Contains(vetSuite, n) }); len(missing) > 0 {
		t.Errorf("go test's default passes %v are not in -vet=all", missing)
	}
}
