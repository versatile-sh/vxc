package main

import "fmt"

func main() {
	var s []int
	if len(s) == 3 {
		fmt.Println(s[3]) //@ diag("G602: slice index out of range")
	}
}
