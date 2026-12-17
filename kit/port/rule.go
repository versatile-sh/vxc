// Package port is the contract between the engine and its rules: the finding, the per-file input and the rule interface.
package port

import (
	"go/ast"
	"go/token"
)

// Finding is one problem a rule reports, with a resolved position so it outlives the file set that produced it.
// A non-empty Package makes it package-scoped: one per directory, package name, rule and message. Severity defaults to Error. A related entry of a diagnostic carries the position of its main in Main and its 1-based emission index in Nth; both are zero otherwise. A typed main finding carries Seq, its 1-based emission index within the package's analyzer run; two findings of one rule at one position keep that order. Lines is the line range golangci-lint gives the issues of dupl, gosec and revive, zero for every other finding. Own is the severity the linter gives the finding, as golangci-lint reports it, empty when the linter gives none.
type Finding struct {
	Pos      token.Position
	Rule     string
	Message  string
	Package  string
	Severity Severity
	Main     token.Position
	Nth      int
	Seq      int
	Lines    LineRange `json:",omitzero"`
	Own      string    `json:",omitempty"`
}

// LineRange is the line range of a golangci-lint issue, From to To included; a zero From means the issue has none and
// shows its own line. To may be below From (revive's file-length-limit gives 0): the issue then shows no source line.
type LineRange struct {
	From, To int
}

// File is one parsed source file handed to a syntax rule; Path is as read, Src the bytes AST was parsed from, and Rel
// the package directory relative to the module root ("" at the root), meaningful only when PkgPath is set.
type File struct {
	AST       *ast.File
	Src       []byte
	Test      bool
	Generated bool
	Path      string
	PkgPath   string
	Rel       string
	Module    string
}

// Report records one finding at a position of the file being checked.
type Report func(pos token.Pos, format string, args ...any)

// SyntaxRule checks one parsed file at a time with no type information, so the engine may run it on any file in any order.
// A rule must be stateless and safe for concurrent use: the engine calls it from many goroutines.
type SyntaxRule interface {
	Name() string
	Check(f File, report Report)
}

// PackageRule is a SyntaxRule with findings that belong to the whole package. CheckPackage runs on every file, and the
// engine keeps each distinct finding once per directory and package name, on the lexically smallest file path, a non-test file first.
type PackageRule interface {
	SyntaxRule
	CheckPackage(f File, report Report)
}

// Use is a package-level name a rule looks for in function bodies: Qualifier.Name, or the bare name when Qualifier is empty.
// Match must accept every name that could make the rule report; accepting more only costs speed.
type Use struct {
	Qualifier string
	Match     func(name []byte) bool
}

// Need says what a rule must read inside function bodies: all of them, the listed uses, or the string literals that
// Literal accepts, given their source text with quotes; the zero value needs none.
type Need struct {
	All     bool
	Uses    []Use
	Literal func(text []byte) bool
}

// BodyRule is a SyntaxRule that declares, per file, what it reads in function bodies. Without a body the engine may
// hand the rule a tree whose function bodies are empty, so a rule that does not implement it always sees a full tree.
type BodyRule interface {
	SyntaxRule
	Bodies(f File) Need
}

// NoBodies is embedded by a rule that never reads function bodies.
type NoBodies struct{}

// Bodies returns the zero Need.
func (NoBodies) Bodies(File) Need { return Need{} }

// GeneratedSilent is implemented by a rule whose Check reports nothing on a generated file, the "strict" exclusion of
// golangci-lint; the engine may skip such a file for the Check of every rule that has it.
type GeneratedSilent interface {
	SilentOnGenerated() bool
}

// Refuser is implemented by a rule whose peer fails the whole run on some files; the engine fails such a file with the
// error, runs no rule on it and caches nothing for it, so the run cannot pass where the peer's stops.
type Refuser interface {
	Refuse(f File) error
}
