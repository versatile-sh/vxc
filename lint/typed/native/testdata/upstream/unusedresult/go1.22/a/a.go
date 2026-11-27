// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package a

import (
	"bytes"
	"errors"
	"fmt"
	. "fmt"
	"testing"
)

func _() {
	fmt.Errorf("") //@ diag(re"result of fmt.Errorf call not used")
	_ = fmt.Errorf("")

	errors.New("") //@ diag(re"result of errors.New call not used")

	err := errors.New("")
	err.Error() //@ diag(re`result of \(error\).Error call not used`)

	var buf bytes.Buffer
	buf.String() //@ diag(re`result of \(\*bytes.Buffer\).String call not used`)

	fmt.Sprint("")  //@ diag(re"result of fmt.Sprint call not used")
	fmt.Sprintf("") //@ diag(re"result of fmt.Sprintf call not used")

	Sprint("")  //@ diag(re"result of fmt.Sprint call not used")
	Sprintf("") //@ diag(re"result of fmt.Sprintf call not used")
}

func _(b *testing.B) {
	var buf bytes.Buffer
	buf.String() //@ diag(re`result of \(\*bytes.Buffer\).String call not used`)

	for b.Loop() {
		// b.Loop keeps the results of these calls alive; not a mistake.
		buf.String()
		fmt.Sprint("")
	}

	// Only b.Loop is special; an ordinary loop still reports.
	for i := 0; i < 2; i++ {
		buf.String() //@ diag(re`result of \(\*bytes.Buffer\).String call not used`)
	}
}
