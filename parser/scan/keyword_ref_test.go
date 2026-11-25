package scan

import (
	"go/token"
	"strings"
	"testing"
)

func keywordSwitch(b []byte) Kind {
	switch len(b) {
	case 2:
		switch string(b) {
		case "go":
			return Go
		case "if":
			return If
		}
	case 3:
		switch string(b) {
		case "for":
			return For
		case "map":
			return Map
		case "var":
			return Var
		}
	case 4:
		switch string(b) {
		case "case":
			return Case
		case "chan":
			return Chan
		case "else":
			return Else
		case "func":
			return Func
		case "goto":
			return Goto
		case "type":
			return Type
		}
	case 5:
		switch string(b) {
		case "break":
			return Break
		case "const":
			return Const
		case "defer":
			return Defer
		case "range":
			return Range
		}
	case 6:
		switch string(b) {
		case "import":
			return Import
		case "return":
			return Return
		case "select":
			return Select
		case "struct":
			return Struct
		case "switch":
			return Switch
		}
	case 7:
		switch string(b) {
		case "default":
			return Default
		case "package":
			return Package
		}
	case 8:
		if string(b) == "continue" {
			return Continue
		}
	case 9:
		if string(b) == "interface" {
			return Interface
		}
	case 11:
		if string(b) == "fallthrough" {
			return Fallthrough
		}
	}
	return Ident
}

func TestKeywordMatchesSwitch(t *testing.T) {
	check := func(w string) {
		if got, want := keyword([]byte(w)), keywordSwitch([]byte(w)); got != want {
			t.Fatalf("keyword(%q) = %v, want %v", w, got, want)
		}
		if len(w) >= 2 {
			for _, pad := range []string{"", " x := 1", "\x00\x00\x00\x00\x00\x00\x00\x00"} {
				if got, want := keywordAt([]byte(w+pad), 0, len(w)), keywordSwitch([]byte(w)); got != want {
					t.Fatalf("keywordAt(%q) = %v, want %v", w+pad, got, want)
				}
			}
		}
	}
	for k := token.BREAK; k <= token.VAR; k++ {
		if k.IsKeyword() {
			check(k.String())
			check(k.String() + "x")
			check(k.String()[:len(k.String())-1])
		}
	}
	for n := 1; n <= 13; n++ {
		for c := byte('a'); c <= 'z'; c++ {
			check(strings.Repeat(string(c), n))
			check(string(c) + strings.Repeat("o", n-1))
		}
	}
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_0123456789"
	for i := 0; i < len(letters); i++ {
		for j := 0; j < len(letters); j++ {
			for n := 2; n <= 12; n++ {
				check(letters[i:i+1] + letters[j:j+1] + strings.Repeat("x", n-2))
			}
		}
	}
	check("_")
	check("Go")
	check("IF")
}
