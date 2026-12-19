package main

import "fmt"

func main() {
	s := make([]int, 0, 4)
	s = append(s, 10)
	fmt.Println(s[6]) //@ diag("G602: slice index out of range")
}
