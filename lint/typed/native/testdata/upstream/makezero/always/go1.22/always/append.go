package always

import (
	"example.com/typespkg"
	"fmt"
)

func Foo() {
	x := make([]int, 5) //@ diag(re"slice `x` does not have non-zero initial length")
	fmt.Println(x)
}

func Bar() {
	x := make(typespkg.S, 10) //@ diag(re"slice `x` does not have non-zero initial length")
	x = append(x, "...")      //@ diag(re"append to slice `x` with non-zero initialized length")
	fmt.Println(x)
}

func Baz() {
	x := make(typespkg.M, 10)
	fmt.Println(x)
}
