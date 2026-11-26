package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	mrand "math/rand"
	"os"
)

func a() error {
	fmt.Println("this function returns an error") // EXCLUDED
	return nil
}

func b() (int, error) {
	fmt.Println("this function returns an int and an error") // EXCLUDED
	return 0, nil
}

func c() int {
	fmt.Println("this function returns an int") // EXCLUDED
	return 7
}

func rec() {
	defer func() {
		recover()     //@ diag("Error return value")
		_ = recover() // BLANK
	}()
	defer recover() //@ diag("Error return value")
}

type MyError string

func (e MyError) Error() string {
	return string(e)
}

func customError() error {
	return MyError("an error occurred")
}

func customConcreteError() MyError {
	return MyError("an error occurred")
}

func customConcreteErrorTuple() (int, MyError) {
	return 0, MyError("an error occurred")
}

type MyPointerError string

func (e *MyPointerError) Error() string {
	return string(*e)
}

func customPointerError() *MyPointerError {
	e := MyPointerError("an error occurred")
	return &e
}

func customPointerErrorTuple() (int, *MyPointerError) {
	e := MyPointerError("an error occurred")
	return 0, &e
}

// Test custom excludes
type ErrorMakerInterface interface {
	MakeNilError() error
}
type ErrorMakerInterfaceWrapper interface {
	ErrorMakerInterface
}

func main() {
	// Single error return
	_ = a() // BLANK
	a()     //@ diag("Error return value")

	// Return another value and an error
	_, _ = b() // BLANK
	b()        //@ diag("Error return value")

	// Return a custom error type
	_ = customError() // BLANK
	customError()     //@ diag("Error return value")

	// Return a custom concrete error type
	_ = customConcreteError()         // BLANK
	customConcreteError()             //@ diag("Error return value")
	_, _ = customConcreteErrorTuple() // BLANK
	customConcreteErrorTuple()        //@ diag("Error return value")

	// Return a custom pointer error type
	_ = customPointerError()         // BLANK
	customPointerError()             //@ diag("Error return value")
	_, _ = customPointerErrorTuple() // BLANK
	customPointerErrorTuple()        //@ diag("Error return value")

	// Method with a single error return
	x := t{}
	_ = x.a() // BLANK
	x.a()     //@ diag("Error return value")

	// Method call on a struct member
	y := u{x}
	_ = y.t.a() // BLANK
	y.t.a()     //@ diag("Error return value")

	m1 := map[string]func() error{"a": a}
	_ = m1["a"]() // BLANK
	m1["a"]()     //@ diag("Error return value")

	// Additional cases for assigning errors to blank identifier
	z, _ := b()    // BLANK
	_, w := a(), 5 // BLANK

	// Assign non error to blank identifier
	_ = c()

	_ = z + w // Avoid complaints about unused variables

	// Type assertions
	var i interface{}
	s1 := i.(string)    // ASSERT
	s1 = i.(string)     // ASSERT
	s2, _ := i.(string) // ASSERT
	s2, _ = i.(string)  // ASSERT
	s3, ok := i.(string)
	s3, ok = i.(string)
	switch s4 := i.(type) {
	case string:
		_ = s4
	}
	_, _, _, _ = s1, s2, s3, ok

	// Goroutine
	go a()    //@ diag("Error return value")
	defer a() //@ diag("Error return value")

	b1 := bytes.Buffer{}
	b2 := &bytes.Buffer{}
	b1.Write(nil)
	b2.Write(nil)
	rand.Read(nil)
	mrand.Read(nil)
	pr, pw := io.Pipe()
	pr.CloseWithError(nil)
	pw.CloseWithError(nil)

	os.ReadFile("main.go") //@ diag("Error return value")

	var emiw ErrorMakerInterfaceWrapper
	emiw.MakeNilError() //@ diag("MakeNilError")
}
