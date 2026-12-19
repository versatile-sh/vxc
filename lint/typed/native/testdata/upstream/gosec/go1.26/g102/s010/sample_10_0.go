package main

import (
	"crypto/tls"
	"log"
	"os"
)

func main() {
	l, err := tls.Listen("tcp", "0.0.0.0:"+os.Getenv("PORT"), &tls.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}
