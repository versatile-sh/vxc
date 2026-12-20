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
	joined := u.JoinPath(url.PathEscape(os.Args[1]))
	fmt.Println(joined)
}
