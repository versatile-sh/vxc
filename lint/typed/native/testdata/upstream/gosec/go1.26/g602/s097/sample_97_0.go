package main

import "fmt"

func main() {
	var a []int
	var b []int
	fmt.Println(b[2]) //@ diag("G602: slice index out of range")
	if len(a) == 3 {
		fmt.Println(a[2])
	}
}
