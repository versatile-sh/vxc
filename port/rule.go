// Package port is the contract between the engine and its rules: the finding, the per-file input and the rule interface.
package port

import (
	"go/ast"
	"go/token"
)

// Finding is one problem a rule reports, with a resolved position so it outlives the file set that produced it.
// A non-empty Package makes it package-scoped: the engine keeps one per directory, package name, rule and message.
// Severity is Error unless a policy lowers it.
type Finding struct {
	Pos      token.Position
	Rule     string
	Message  string
	Package  string
	Severity Severity
}

// File is one parsed source file handed to a syntax rule; Path is as read, Src its bytes (nil when unknown), and Rel
// the package directory relative to the module root ("" at the root), meaningful only when PkgPath is set.
type File struct {
	AST     *ast.File
	Src     []byte
	Test    bool
	Path    string
	PkgPath string
	Rel     string
	Module  string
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
