package old

import (
	"fmt"
	"log"
)

type named []byte

type element byte

type elements []element

type alias = []byte

type octet = uint8

func old(n named, es elements, a alias, o []octet, b []byte) {
	fmt.Println(n, es, a, o, b)
	log.Print(n, es, a, o, b)
	fmt.Println((es), []element{1}, []byte{1})
}
