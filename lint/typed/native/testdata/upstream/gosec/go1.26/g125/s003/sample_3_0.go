package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	full, err := url.JoinPath("https://example.com", url.QueryEscape(os.Args[1])) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
