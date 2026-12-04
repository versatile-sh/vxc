package p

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

func noComplexity() {}

func highComplexityWithOr() { //@ diag("calculated cyclomatic complexity for function highComplexityWithOr is 11, max is 10")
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
	}

	if i > 2 || 1 == 2 {
	}
}

func highComplexity() { //@ diag("calculated cyclomatic complexity for function highComplexity is 11, max is 10")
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
