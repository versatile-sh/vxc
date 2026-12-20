package main

import (
	"fmt"
	"net/url"
)

const apiVersion = "v1"

func main() {
	full, err := url.JoinPath("https://example.com", apiVersion, "users")
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
