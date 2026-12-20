package main

import "fmt"

func main() {
	var s []int
	s = append(s, 10, 20)
	fmt.Println(s[3]) //@ diag("G602: slice index out of range")
}
