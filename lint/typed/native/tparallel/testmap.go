package tparallel

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"
)

func testMapOf(ssainput *buildssa.SSA, testTyp types.Type) map[*ssa.Function][]*ssa.Function {
	testMap := map[*ssa.Function][]*ssa.Function{}
	trun := methodOf(testTyp, "Run")
	for _, f := range ssainput.SrcFuncs {
		if !strings.HasPrefix(f.Name(), "Test") || f.Parent() != nil {
			continue
		}
		testMap[f] = []*ssa.Function{}
		for _, block := range f.Blocks {
			for _, instr := range block.Instrs {
				called := calls(instr, trun)
				if !called && hasArgs(instr, types.NewPointer(testTyp)) {
					if instrs, ok := lookupCalled(instr, trun); ok {
						for _, v := range instrs {
							testMap[f] = appendSubtests(testMap[f], v)
						}
					}
				} else if called {
					testMap[f] = appendSubtests(testMap[f], instr)
				}
			}
		}
	}
	return testMap
}

func appendSubtests(subtests []*ssa.Function, instr ssa.Instruction) []*ssa.Function {
	call, ok := instr.(ssa.CallInstruction)
	if !ok {
		return subtests
	}
	ssaCall := call.Value()
	if ssaCall == nil {
		return subtests
	}
	for _, arg := range ssaCall.Call.Args {
		switch arg := arg.(type) {
		case *ssa.Function:
			subtests = append(subtests, arg)
		case *ssa.MakeClosure:
			if fn, ok := arg.Fn.(*ssa.Function); ok {
				subtests = append(subtests, fn)
			}
		}
	}
	return subtests
}
