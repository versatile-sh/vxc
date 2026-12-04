// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package typeparams

import (
	"bytes"
	"errors"
	"example.com/typeparams/userdefs"
	"fmt"
)

func _[T any]() {
	fmt.Errorf("") //@ diag(re"result of fmt.Errorf call not used")
	_ = fmt.Errorf("")

	errors.New("") //@ diag(re"result of errors.New call not used")

	err := errors.New("")
	err.Error() //@ diag(re`result of \(error\).Error call not used`)

	var buf bytes.Buffer
	buf.String() //@ diag(re`result of \(\*bytes.Buffer\).String call not used`)

	fmt.Sprint("")  //@ diag(re"result of fmt.Sprint call not used")
	fmt.Sprintf("") //@ diag(re"result of fmt.Sprintf call not used")

	userdefs.MustUse[int](1)
	_ = userdefs.MustUse[int](2)

	s := userdefs.SingleTypeParam[int]{X: 1}
	s.String() //@ diag(re`result of \(\*example.com/typeparams/userdefs.SingleTypeParam\[T\]\).String call not used`)
	_ = s.String()

	m := userdefs.MultiTypeParam[int, string]{X: 1, Y: "one"}
	m.String() //@ diag(re`result of \(\*example.com/typeparams/userdefs.MultiTypeParam\[T, U\]\).String call not used`)
	_ = m.String()
}
