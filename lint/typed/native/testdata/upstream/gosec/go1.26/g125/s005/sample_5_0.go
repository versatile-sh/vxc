package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	var u url.URL
	u.JoinPath(os.Args[1]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	fmt.Println(u)
}
