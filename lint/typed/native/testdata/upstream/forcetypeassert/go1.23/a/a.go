package a

import "fmt"

var _, _ = any(nil).(string)       // OK
var _ = any(nil).(any)             // OK for issue#17
var _ = any(nil).(string)          //@ diag(re`type assertion must be checked`)
var _, _ = any(nil).(string), true //@ diag(re`right hand must be only type assertion`)

func f() {
	var i any = "hello"

	_ = i.(string) //@ diag(re`type assertion must be checked`)

	_, _ = i.(string), "foo" //@ diag(re`right hand must be only type assertion`)

	s, ok := i.(string) // ok
	s, _ = i.(string)   // ok
	fmt.Println(s, ok)

	if s, ok := i.(string); ok { // ok
		println(s)
	}

	switch n := i.(type) { // ok
	case string:
		fmt.Println(n)
	}
	switch i.(type) { // ok
	case string:
	}

	var _ = i.(string) //@ diag(re`type assertion must be checked`)

	var _ = *i.(*string) //@ diag(re`type assertion must be checked`)

	println(i.(string))   //@ diag(re`type assertion must be checked`)
	println(*i.(*string)) //@ diag(re`type assertion must be checked`)

	_ = func() int {
		println(*i.(*string)) //@ diag(re`type assertion must be checked`)
		return 0
	}()

	func() {
		println(*i.(*string)) //@ diag(re`type assertion must be checked`)
	}()
}
