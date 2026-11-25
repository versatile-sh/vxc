package gen

import "fmt"

const marker = `
// Code generated in the middle of a file. DO NOT EDIT.
`

func late() {
	fmt.Print(fmt.Sprintf("%d", 1))
}
