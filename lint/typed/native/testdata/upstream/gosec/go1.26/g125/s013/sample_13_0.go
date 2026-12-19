package main

import (
	"fmt"
	neturl "net/url"
	"os"
)

func main() {
	full, err := neturl.JoinPath("https://example.com", neturl.PathEscape(os.Args[1]))
	if err != nil {
		panic(err)
	}
	fmt.Println(full)
}
