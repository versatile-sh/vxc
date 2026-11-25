package shapes

import _ "unsafe"

// go:linkname bad1 runtime.bad1

//	go:noinline

//  go:embed x

// 	 go:mixed

// go:build linux

// go:Upper

// go:

// go:1abc

//go:noinline

/* go:noinline */

// A comment
// go:generate something

// go:z

// go:a

// go:{

// gox:noinline

//

func body() {
	x := 1 // go:noinline
	_ = x
	// go:noinline
}

var _ = `
// go:noinline
`

/*
// go:inblock
*/

func f() {} // go:trailing

//line other.go:10:5

// go:moved
