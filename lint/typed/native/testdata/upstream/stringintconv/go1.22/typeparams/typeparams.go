// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This code relies on pre-go1.28 string(integer) conversion rules;
// the build tag downgrades the file to go1.21 (the oldest version
// to which a build tag can downgrade).
//go:build go1.21

package typeparams

type (
	Int     int
	Uintptr = uintptr
	String  string
)

func _[AllString ~string, MaybeString ~string | ~int, NotString ~int | byte, NamedString String | Int]() {
	var (
		i int
		r rune
		b byte
		I Int
		U uintptr
		M MaybeString
		N NotString
	)
	const p = 0

	_ = MaybeString(i) //@ diag(re`conversion from int to string .in MaybeString. yields a string of one rune, not a string of digits`)
	_ = MaybeString(r)
	_ = MaybeString(b)
	_ = MaybeString(I) //@ diag(re`conversion from Int .int. to string .in MaybeString. yields a string of one rune, not a string of digits`)
	_ = MaybeString(U) //@ diag(re`conversion from uintptr to string .in MaybeString. yields a string of one rune, not a string of digits`)
	// Type parameters are never constant types, so arguments are always
	// converted to their default type (int versus untyped int, in this case)
	_ = MaybeString(p) //@ diag(re`conversion from int to string .in MaybeString. yields a string of one rune, not a string of digits`)
	// ...even if the type parameter is only strings.
	_ = AllString(p) //@ diag(re`conversion from int to string .in AllString. yields a string of one rune, not a string of digits`)

	_ = NotString(i)
	_ = NotString(r)
	_ = NotString(b)
	_ = NotString(I)
	_ = NotString(U)
	_ = NotString(p)

	_ = NamedString(i) //@ diag(re`conversion from int to String .string, in NamedString. yields a string of one rune, not a string of digits`)
	_ = string(M)      //@ diag(re`conversion from int .in MaybeString. to string yields a string of one rune, not a string of digits`)

	// Note that M is not convertible to rune.
	_ = MaybeString(M) //@ diag(re`conversion from int .in MaybeString. to string .in MaybeString. yields a string of one rune, not a string of digits`)
	_ = NotString(N)   // ok
}
