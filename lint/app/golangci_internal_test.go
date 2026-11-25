package app

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestTypedFindingsUseGolangciNames(t *testing.T) {
	found := []port.Finding{{Rule: "QF1012", Message: "Use fmt.Fprintf(...)"}, {Rule: "printf", Message: "bad verb"}, {Rule: "errcheck", Message: "Error return value is not checked"}, {Rule: "errstring", Message: "x"}}
	as, err := typedapi.Select([]string{"QF1012", "printf", "errcheck", "errstring"})
	if err != nil {
		t.Fatal(err)
	}
	asGolangci(found, as)
	want := []port.Finding{{Rule: "staticcheck", Message: "QF1012: Use fmt.Fprintf(...)"}, {Rule: "govet", Message: "printf: bad verb"}, {Rule: "errcheck", Message: "Error return value is not checked"}, {Rule: "errstring", Message: "x"}}
	for i := range want {
		if found[i] != want[i] {
			t.Errorf("finding %d = %+v, want %+v", i, found[i], want[i])
		}
	}
}

func TestRelatedInformationKeepsItsOwnText(t *testing.T) {
	found := []port.Finding{{Rule: "S1034", Message: "S1034(related information): could eliminate this type assertion"}, {Rule: "printf", Message: "printf(related information): declared here"}}
	as, err := typedapi.Select([]string{"S1034", "printf"})
	if err != nil {
		t.Fatal(err)
	}
	asGolangci(found, as)
	want := []port.Finding{{Rule: "staticcheck", Message: "S1034(related information): could eliminate this type assertion"}, {Rule: "govet", Message: "printf(related information): declared here"}}
	for i := range want {
		if found[i] != want[i] {
			t.Errorf("finding %d = %+v, want %+v", i, found[i], want[i])
		}
	}
}
