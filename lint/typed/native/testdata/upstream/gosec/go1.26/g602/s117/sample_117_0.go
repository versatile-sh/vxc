package main

import "fmt"

func main() {
	s := append([]int{1, 2}, 3)
	fmt.Println(s[6]) //@ diag("G602: slice index out of range")
}
