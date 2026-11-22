// Package scan is the scanner's former import path; it aliases github.com/versatile-sh/vxc/parser/scan until its callers move.
package scan

import "github.com/versatile-sh/vxc/parser/scan"

type (
	// Scanner is scan.Scanner.
	Scanner = scan.Scanner
	// Kind is scan.Kind.
	Kind = scan.Kind
	// Error is scan.Error.
	Error = scan.Error
)

// The token kinds of scan.
const (
	Illegal      = scan.Illegal
	EOF          = scan.EOF
	Comment      = scan.Comment
	Ident        = scan.Ident
	Int          = scan.Int
	Float        = scan.Float
	Imag         = scan.Imag
	Char         = scan.Char
	String       = scan.String
	Add          = scan.Add
	Sub          = scan.Sub
	Mul          = scan.Mul
	Quo          = scan.Quo
	Rem          = scan.Rem
	And          = scan.And
	Or           = scan.Or
	Xor          = scan.Xor
	Shl          = scan.Shl
	Shr          = scan.Shr
	AndNot       = scan.AndNot
	AddAssign    = scan.AddAssign
	SubAssign    = scan.SubAssign
	MulAssign    = scan.MulAssign
	QuoAssign    = scan.QuoAssign
	RemAssign    = scan.RemAssign
	AndAssign    = scan.AndAssign
	OrAssign     = scan.OrAssign
	XorAssign    = scan.XorAssign
	ShlAssign    = scan.ShlAssign
	ShrAssign    = scan.ShrAssign
	AndNotAssign = scan.AndNotAssign
	Land         = scan.Land
	Lor          = scan.Lor
	Arrow        = scan.Arrow
	Inc          = scan.Inc
	Dec          = scan.Dec
	Eql          = scan.Eql
	Lss          = scan.Lss
	Gtr          = scan.Gtr
	Assign       = scan.Assign
	Not          = scan.Not
	Neq          = scan.Neq
	Leq          = scan.Leq
	Geq          = scan.Geq
	Define       = scan.Define
	Ellipsis     = scan.Ellipsis
	Lparen       = scan.Lparen
	Lbrack       = scan.Lbrack
	Lbrace       = scan.Lbrace
	Comma        = scan.Comma
	Period       = scan.Period
	Rparen       = scan.Rparen
	Rbrack       = scan.Rbrack
	Rbrace       = scan.Rbrace
	Semicolon    = scan.Semicolon
	Colon        = scan.Colon
	Break        = scan.Break
	Case         = scan.Case
	Chan         = scan.Chan
	Const        = scan.Const
	Continue     = scan.Continue
	Default      = scan.Default
	Defer        = scan.Defer
	Else         = scan.Else
	Fallthrough  = scan.Fallthrough
	For          = scan.For
	Func         = scan.Func
	Go           = scan.Go
	Goto         = scan.Goto
	If           = scan.If
	Import       = scan.Import
	Interface    = scan.Interface
	Map          = scan.Map
	Package      = scan.Package
	Range        = scan.Range
	Return       = scan.Return
	Select       = scan.Select
	Struct       = scan.Struct
	Switch       = scan.Switch
	Type         = scan.Type
	Var          = scan.Var
	Tilde        = scan.Tilde
	AutoSemi     = scan.AutoSemi
)
