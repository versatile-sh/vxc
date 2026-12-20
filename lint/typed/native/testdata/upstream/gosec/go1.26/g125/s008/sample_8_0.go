package main

import (
	"fmt"
	"net/url"
)

func main() {
	full, err := url.JoinPath("https://example.com", "users", "42")
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
