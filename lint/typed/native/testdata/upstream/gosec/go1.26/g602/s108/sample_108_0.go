package main

import "fmt"

func main() {
	s := []int{}
	s = append(s, 1, 2, 3)
	fmt.Println(s[5]) //@ diag("G602: slice index out of range")
}
