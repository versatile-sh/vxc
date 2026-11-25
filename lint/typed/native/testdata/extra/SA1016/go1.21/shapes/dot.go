package shapes

import (
	"os"
	. "os/signal"
	. "syscall"
)

func dotted(c chan os.Signal) {
	Notify(c, SIGKILL, os.Kill, SIGSTOP)
}
