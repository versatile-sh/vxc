// variables from another package are still reported
package main

import (
	"os"
	"os/exec"
)

func main() {
	_ = exec.Command("go", "build", "-o", os.Args[1], ".").Run()
}
