package wslv5

import (
	"fmt"
	"strings"
)

type checkSet map[checkKind]struct{}

type checkKind int

const (
	kindInvalid checkKind = iota
	kindAssign
	kindBranch
	kindDecl
	kindDefer
	kindExpr
	kindFor
	kindGo
	kindIf
	kindIncDec
	kindLabel
	kindRange
	kindReturn
	kindSelect
	kindSend
	kindSwitch
	kindTypeSwitch

	kindAfterBlock

	kindAfterDecl

	kindAfterDefer

	kindAfterExpr

	kindAfterGo

	kindAppend

	kindAssignExclusive

	kindAssignExpr

	kindCuddleGroup

	kindErr
	kindLeadingWhitespace
	kindTrailingWhitespace

	kindCaseTrailingNewline
)

func (c checkKind) String() string {
	return [...]string{
		"invalid",
		"assign",
		"branch",
		"decl",
		"defer",
		"expr",
		"for",
		"go",
		"if",
		"inc-dec",
		"label",
		"range",
		"return",
		"select",
		"send",
		"switch",
		"type-switch",

		"after-block",
		"after-decl",
		"after-defer",
		"after-expr",
		"after-go",
		"append",
		"assign-exclusive",
		"assign-expr",
		"cuddle-group",
		"err",
		"leading-whitespace",
		"trailing-whitespace",

		"case-trailing-newline",
	}[c]
}

type options struct {
	AllowFirstInBlock   bool
	AllowWholeBlock     bool
	BranchMaxLines      int
	CaseMaxLines        int
	CuddleMaxStatements int
	Checks              checkSet
}

func defaultOptions() *options {
	return &options{
		AllowFirstInBlock:   true,
		AllowWholeBlock:     false,
		CaseMaxLines:        0,
		BranchMaxLines:      2,
		CuddleMaxStatements: 1,
		Checks:              defaultCheckSet(),
	}
}

func newCheckSet(
	defaultChecks string,
	enable []string,
	disable []string,
) (checkSet, error) {
	var cs checkSet

	switch strings.ToLower(defaultChecks) {
	case "", "default":
		cs = defaultCheckSet()
	case "all":
		cs = allCheckSet()
	case "none":
		cs = noCheckSet()
	default:
		return nil, fmt.Errorf("invalid preset '%s', must be `all`, `none` or `` (empty)", defaultChecks)
	}

	for _, s := range enable {
		check, err := parseCheck(s)
		if err != nil {
			return nil, fmt.Errorf("invalid check '%s'", s)
		}

		cs.Add(check)
	}

	for _, s := range disable {
		check, err := parseCheck(s)
		if err != nil {
			return nil, fmt.Errorf("invalid check '%s'", s)
		}

		cs.Remove(check)
	}

	return cs, nil
}

func defaultCheckSet() checkSet {
	return checkSet{
		kindAppend:             {},
		kindAssign:             {},
		kindBranch:             {},
		kindDecl:               {},
		kindDefer:              {},
		kindErr:                {},
		kindExpr:               {},
		kindFor:                {},
		kindGo:                 {},
		kindIf:                 {},
		kindIncDec:             {},
		kindLabel:              {},
		kindLeadingWhitespace:  {},
		kindTrailingWhitespace: {},
		kindRange:              {},
		kindReturn:             {},
		kindSelect:             {},
		kindSend:               {},
		kindSwitch:             {},
		kindTypeSwitch:         {},
	}
}

func allCheckSet() checkSet {
	c := defaultCheckSet()
	c.Add(kindAssignExclusive)
	c.Add(kindAssignExpr)
	c.Add(kindAfterBlock)
	c.Add(kindAfterDecl)
	c.Add(kindAfterDefer)
	c.Add(kindAfterExpr)
	c.Add(kindAfterGo)
	c.Add(kindCuddleGroup)

	return c
}

func noCheckSet() checkSet {
	return checkSet{}
}

func (c checkSet) Add(check checkKind) {
	c[check] = struct{}{}
}

func (c checkSet) Remove(check checkKind) {
	delete(c, check)
}

func parseCheck(s string) (checkKind, error) {
	switch strings.ToLower(s) {
	case "assign":
		return kindAssign, nil
	case "branch":
		return kindBranch, nil
	case "decl":
		return kindDecl, nil
	case "defer":
		return kindDefer, nil
	case "expr":
		return kindExpr, nil
	case "for":
		return kindFor, nil
	case "go":
		return kindGo, nil
	case "if":
		return kindIf, nil
	case "inc-dec":
		return kindIncDec, nil
	case "label":
		return kindLabel, nil
	case "range":
		return kindRange, nil
	case "return":
		return kindReturn, nil
	case "select":
		return kindSelect, nil
	case "send":
		return kindSend, nil
	case "switch":
		return kindSwitch, nil
	case "type-switch":
		return kindTypeSwitch, nil

	case "after-block":
		return kindAfterBlock, nil
	case "after-decl":
		return kindAfterDecl, nil
	case "after-defer":
		return kindAfterDefer, nil
	case "after-expr":
		return kindAfterExpr, nil
	case "after-go":
		return kindAfterGo, nil
	case "append":
		return kindAppend, nil
	case "assign-exclusive":
		return kindAssignExclusive, nil
	case "assign-expr":
		return kindAssignExpr, nil
	case "err":
		return kindErr, nil
	case "cuddle-group":
		return kindCuddleGroup, nil
	case "leading-whitespace":
		return kindLeadingWhitespace, nil
	case "trailing-whitespace":
		return kindTrailingWhitespace, nil
	default:
		return kindInvalid, fmt.Errorf("invalid check '%s'", s)
	}
}
