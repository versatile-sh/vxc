package host

import (
	wslv4 "github.com/bombsimon/wsl/v4"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func wslLinter(s typedapi.WslSettings) *analysis.Analyzer {
	c := &wslv4.Configuration{
		AllowAssignAndAnythingCuddle:     bool(s.AllowAssignAndAnything),
		AllowAssignAndCallCuddle:         s.AllowAssignAndCall.Or(true),
		AllowCuddleDeclaration:           bool(s.AllowCuddleDeclarations),
		AllowMultiLineAssignCuddle:       s.AllowMultilineAssign.Or(true),
		AllowSeparatedLeadingComment:     bool(s.AllowSeparatedLeadingComment),
		AllowTrailingComment:             bool(s.AllowTrailingComment),
		ForceCuddleErrCheckAndAssign:     bool(s.ForceErrCuddling),
		ForceExclusiveShortDeclarations:  bool(s.ForceShortDeclCuddling),
		StrictAppend:                     s.StrictAppend.Or(true),
		IncludeGenerated:                 true,
		AllowCuddleWithCalls:             overlay(s.AllowCuddleWithCalls, "Lock", "RLock"),
		AllowCuddleWithRHS:               overlay(s.AllowCuddleWithRHS, "Unlock", "RUnlock"),
		ErrorVariableNames:               overlay(s.ErrorVariableNames, "err"),
		ForceCaseTrailingWhitespaceLimit: int(s.ForceCaseTrailingWhitespace),
		AllowCuddleUsedInBlock:           bool(s.AllowCuddleUsedInBlock),
	}
	return wslv4.NewAnalyzer(c)
}

func overlay(user typedapi.LooseStrings, def ...string) []string {
	for i, u := range user {
		if i < len(def) {
			def[i] = u
		} else {
			def = append(def, u)
		}
	}
	return def
}
