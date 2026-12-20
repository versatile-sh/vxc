package main

import (
	"crypto/tls"
	"log"
	"os"
)

func main() {
	l, err := tls.Listen("tcp", "0.0.0.0:"+os.Getenv("PORT"), &tls.Config{}) //@ diag("G102: Binds to all network interfaces")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}
