package tests

import "testing"

func TestIfTestFunctionsArentSkipped(t *testing.T) { //@ diag("calculated cyclomatic complexity for function TestIfTestFunctionsArentSkipped is 11, max is 10")
	i := 1
	if i > 2 {
		if i > 2 {
		}
		if i > 2 {
		}
		if i > 2 {
		}
		if i > 2 {
		}
	} else {
		if i > 2 {
		}
		if i > 2 {
		}
		if i > 2 {
		}
		if i > 2 {
		}
	}

	if i > 2 {
	}
}
