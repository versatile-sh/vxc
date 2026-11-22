// Package port is the contract between the engine and its rules: the finding, the per-file input and the rule interface.
package port

import (
	"go/ast"
	"go/token"
)

// Finding is one problem a rule reports, with a resolved position so it outlives the file set that produced it.
type Finding struct {
	Pos     token.Position
	Rule    string
	Message string
	Package string
}

// File is one parsed source file handed to a syntax rule, with the facts a rule cannot derive from the tree alone.
type File struct {
	AST     *ast.File
	Test    bool
	Path    string
	PkgPath string
	Module  string
}

// Report records one finding at a position of the file being checked.
type Report func(pos token.Pos, format string, args ...any)

// SyntaxRule checks one parsed file at a time with no type information, so the engine may run it on any file in any order.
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
