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
	c.base.JoinPath(os.Args[1])
	fmt.Println(c.base)
}
