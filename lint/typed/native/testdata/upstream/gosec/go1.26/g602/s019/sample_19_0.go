package main

import "fmt"

func main() {
	s := make([]byte, 0)
	if len(s) > 0 {
		if len(s) > 4 {
			fmt.Println(s[3])
		} else {
			// Should error
			fmt.Println(s[2]) //@ diag("G602: slice index out of range")
		}
		fmt.Println(s[0])
	}
}
