package a

import "strconv"

func clear[S ~[]E, E any](s S) { /* ... */ } //@ diag(re`^clear: shadows predeclared identifier$`)

func baz(s string) {
	const max = 8192            //@ diag(re`^max: shadows predeclared identifier$`)
	int, err := strconv.Atoi(s) //@ diag(re`^int: shadows predeclared identifier$`)
	/* ... */
	_, _ = int, err
}

func copy(dst, src string) { /* ... */ } //@ diag(re`^copy: shadows predeclared identifier$`)
