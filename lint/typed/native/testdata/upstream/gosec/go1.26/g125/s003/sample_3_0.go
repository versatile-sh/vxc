package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	full, err := url.JoinPath("https://example.com", url.QueryEscape(os.Args[1]))
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
