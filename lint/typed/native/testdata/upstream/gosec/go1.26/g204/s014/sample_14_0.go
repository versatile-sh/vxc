// constants from another package are known at compile time
package main

import (
	"os"
	"os/exec"
	"runtime"
)

func main() {
	_ = exec.Command("go", "build", "-o", os.DevNull, ".").Run()
	_ = exec.Command("go", "env", "GOOS="+runtime.GOOS).Run()
}
