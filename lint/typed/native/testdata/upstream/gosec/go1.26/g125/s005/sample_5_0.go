package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	var u url.URL
	u.JoinPath(os.Args[1])
	fmt.Println(u)
}
