package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	first, err := url.JoinPath("https://example.com", os.Args[1])
	if err != nil {
		panic(err)
	}
	second, err := url.JoinPath(first, os.Args[2])
	if err != nil {
		panic(err)
	}
	fmt.Println(second)
}
