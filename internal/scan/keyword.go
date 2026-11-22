package scan

func keyword(b []byte) Kind {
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
