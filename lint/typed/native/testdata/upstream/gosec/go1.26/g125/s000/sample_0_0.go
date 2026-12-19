package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	base := "https://example.com/api"
	full, err := url.JoinPath(base, os.Args[1])
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
