package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	base := "https://example.com/api"
	full, err := url.JoinPath(base, os.Args[1]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
