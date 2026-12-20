package main

import (
	"log"
	"net"
)

func listen(port string) {
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
}

func main() {
	listen("2000")
}
