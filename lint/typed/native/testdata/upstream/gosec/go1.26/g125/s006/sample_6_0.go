package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	first, err := url.JoinPath("https://example.com", os.Args[1]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	if err != nil {
		panic(err)
	}
	second, err := url.JoinPath(first, os.Args[2]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	if err != nil {
		panic(err)
	}
	fmt.Println(second)
}
