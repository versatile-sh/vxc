package decorderorder

var A = 1

type T int // want "type must not be placed after var"

func F() {}

const C = 1 // want "const must not be placed after var"
