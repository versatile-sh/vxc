package main

import (
	"fmt"
	neturl "net/url"
	"os"
)

func main() {
	full, err := neturl.JoinPath("https://example.com", os.Args[1]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
