package typed

import (
	"reflect"
	"testing"

	"golang.org/x/tools/go/analysis"
	xctrlflow "golang.org/x/tools/go/analysis/passes/ctrlflow"

	"github.com/versatile-sh/vxc/lint/typed/native/ctrlflow"
)

func TestTheNativeAndTheXToolsCtrlflowFactsStayApart(t *testing.T) {
	twins := []*analysis.Analyzer{ctrlflow.Analyzer, xctrlflow.Analyzer}
	if got := factTypesOf(twins); len(got) != 2 {
		t.Fatalf("the native and the x/tools ctrlflow facts share a key: %v", got)
	}
	s := newFactStore(nil, nil)
	for _, a := range twins {
		f := a.FactTypes[0]
		s.pkgs[pkgFact{a: a, typ: reflect.TypeOf(f)}] = f
	}
	set, err := s.encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Heads) != 2 || set.Heads[0] == set.Heads[1] {
		t.Fatalf("heads %v, want one per ctrlflow fact type", set.Heads)
	}
}
