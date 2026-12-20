package main

import (
	"fmt"
	"net/url"
	"os"
)

type client struct {
	base *url.URL
}

func main() {
	c := &client{base: &url.URL{Scheme: "https", Host: "example.com"}}
	c.base.JoinPath(os.Args[1]) //@ diag("G125: Potential path traversal via unescaped url.JoinPath element")
	fmt.Println(c.base)
}
