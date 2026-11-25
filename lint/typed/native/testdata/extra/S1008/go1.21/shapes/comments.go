package shapes

func leading(x bool) bool {
	// why
	if x {
		return true
	}
	return false
}

func leadingApart(x bool) bool {
	// why

	if x {
		return true
	}
	return false
}

func afterStatement(x bool) bool {
	x = !x // flipped
	if x {
		return true
	}
	return false
}

func afterStatementBelow(x bool) bool {
	x = !x
	// flipped

	if x {
		return true
	}
	return false
}

func onIf(x bool) bool {
	if x { // why
		return true
	}
	return false
}

func inCond(x bool) bool {
	if /* why */ x {
		return true
	}
	return false
}

func inBody(x bool) bool {
	if x {
		// why
		return true
	}
	return false
}

func onInnerReturn(x bool) bool {
	if x {
		return true // why
	}
	return false
}

func afterBrace(x bool) bool {
	if x {
		return true
	} // why
	return false
}

func between(x bool) bool {
	if x {
		return true
	}
	// why
	return false
}

func betweenApart(x bool) bool {
	if x {
		return true
	}

	// why

	return false
}

func onReturn(x bool) bool {
	if x {
		return true
	}
	return false // why
}

func afterReturn(x bool) bool {
	if x {
		return true
	}
	return false
	// why
}

func block(x bool) bool {
	if x {
		return true
	}
	return false /* why */
}

func expected(x bool) bool {
	if x { //@ diag(`should use 'return x'`)
		return true
	}
	return false
}

func expectedBelow(x bool) bool {
	if x {
		return true //@ diag(`nothing`)
	}
	return false //@ diag(`nothing`)
}

func mixed(x bool) bool {
	if x { //@ diag(`nothing`)
		return true // why
	}
	return false
}

func docOnly(x bool) bool {
	if x {
		return true
	}
	return false
}

// trailing declaration comment
func afterFunction(x bool) bool {
	if x {
		return true
	}
	return false
}

func emptyElseComment(x bool) bool {
	if x {
		return true
	} else {
		// nothing
	}
	return false
}
