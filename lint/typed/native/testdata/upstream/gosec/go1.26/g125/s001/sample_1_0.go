package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	u, err := url.Parse("https://example.com")
	if err != nil {
		panic(err)
	}
	joined := u.JoinPath(os.Args[1]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	fmt.Println(joined)
}
