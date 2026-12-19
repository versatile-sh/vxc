package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	first, err := url.JoinPath("https://example.com", "user-"+url.PathEscape(os.Args[1]))
	if err != nil {
		panic(err)
	}
	second, err := url.JoinPath(first, url.PathEscape(os.Args[1])+"-suffix")
	if err != nil {
		panic(err)
	}
	fmt.Println(second)
}
