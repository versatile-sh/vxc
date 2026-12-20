package main

import "fmt"

func main() {
	s := []int{}
	s = append(append(s, 1), 2)
	fmt.Println(s[5]) //@ diag("G602: slice index out of range")
}
