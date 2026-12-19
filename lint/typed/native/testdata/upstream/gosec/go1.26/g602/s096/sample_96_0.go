package main

import "fmt"

func main() {
	var a []int
	var b []int
	if len(a) == 3 {
		fmt.Println(a[2])
	}
	fmt.Println(b[2]) //@ diag("G602: slice index out of range")
}
