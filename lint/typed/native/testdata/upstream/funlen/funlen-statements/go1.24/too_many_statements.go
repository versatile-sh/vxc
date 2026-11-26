package main

func main() { //@ diag(re`Function\ 'main'\ has\ too\ many\ statements\ \\\(2\ >\ 1\\\)`)
	print("Hello, world!")
	print("Hello, world!")
}
