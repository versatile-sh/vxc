package build

import (
	"errors"
	gobuild "go/build"
	"testing"
)

func TestTheArchivesOfGoAreNotHandedOutForAClosureWeCompile(t *testing.T) {
	for _, own := range []bool{false, true} {
		n := &schedNode{pkg: &Node{}, exported: true, done: make(chan struct{})}
		s := &schedBatch{ownCgo: own, nodes: map[string]*schedNode{"net": n}}
		s.exportOnce.Do(func() { s.exports = map[string]listed{"net": {ImportPath: "net", Export: "net.a"}} })
		s.settleExported(t.Context())
		if handed := n.out == "net.a"; handed == own {
			t.Errorf("we compile the closure: %v, go's archive handed out: %v", own, handed)
		}
	}
}

func TestOnlyKnownCFlagsOfTheEnvironmentAreCompiledWithForTheStandardLibrary(t *testing.T) {
	for name, tc := range map[string]struct {
		cflags  string
		env     []string
		refused bool
	}{
		"the default":  {cflags: "-O2 -g"},
		"another flag": {cflags: "-O2 -fno-inline", refused: true},
		"quoted":       {cflags: `"-DA=(1 + 2)"`, refused: true},
		"a policy":     {cflags: "-O2 -g", env: []string{"CGO_CFLAGS_ALLOW=-fno-.*"}, refused: true},
	} {
		scan := &gobuild.Package{Name: "cgo", CgoCFLAGS: []string{"-fno-stack-protector"}, SFiles: []string{"asm_amd64.s", "gcc_amd64.S"}}
		unit, err := planCgo(Package{ImportPath: runtimeCgo}, scan, map[string]string{"CGO_CFLAGS": tc.cflags}, tc.env, "obj", true)
		if errors.Is(err, ErrUnsupported) != tc.refused {
			t.Errorf("%s: %v, want a refusal %v", name, err, tc.refused)
		}
		if err == nil && (len(unit.gasFiles) != 1 || unit.gasFiles[0] != "gcc_amd64.S") {
			t.Errorf("%s: the C compiler gets the assembly files %v", name, unit.gasFiles)
		}
	}
}
