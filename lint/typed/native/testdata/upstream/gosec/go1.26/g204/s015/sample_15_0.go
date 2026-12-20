// variables from another package are still reported
package main

import (
	"os"
	"os/exec"
)

func main() {
	_ = exec.Command("go", "build", "-o", os.Args[1], ".").Run() //@ diag("G702: Command injection via taint analysis: os/exec.Command"), diag("G204: Subprocess launched with a potential tainted input or cmd arguments")
}
