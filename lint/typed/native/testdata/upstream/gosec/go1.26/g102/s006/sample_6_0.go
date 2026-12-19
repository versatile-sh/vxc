package main

import (
	"crypto/tls"
	"log"
)

const addr = "[::]:2000"

func main() {
	l, err := tls.Listen("tcp", addr, &tls.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}
