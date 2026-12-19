package main

import "fmt"

func main() {
	s := make([]int, 0)
	if len(s)+1 == 4 {
		fmt.Println(s[3]) //@ diag("G602: slice index out of range")
	}
}
