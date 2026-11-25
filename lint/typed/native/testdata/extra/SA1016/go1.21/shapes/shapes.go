package shapes

import (
	"os"
	"os/signal"
	"syscall"
	sc "syscall"
)

type sigs struct{ Kill os.Signal }

func shapes(c chan os.Signal, list []os.Signal, s sigs) {
	signal.Notify(c, os.Kill)
	signal.Notify(c, syscall.SIGKILL)
	signal.Notify(c, os.Signal(syscall.SIGKILL))
	signal.Notify(c, os.Interrupt, os.Kill, syscall.SIGTERM)
	signal.Notify(c, os.Signal(syscall.SIGTERM), os.Kill)
	signal.Notify(c, os.Kill, syscall.SIGKILL, syscall.SIGSTOP)
	signal.Notify(c, (os.Kill))
	signal.Notify(c, os.Signal((syscall.SIGKILL)))
	signal.Notify(c, (os.Signal)(syscall.SIGKILL))
	signal.Notify(c, sc.SIGKILL)
	signal.Notify(c, s.Kill)
	signal.Notify(c, list...)
	signal.Ignore(os.Kill, syscall.SIGSTOP)
	signal.Reset(syscall.SIGSTOP)
	signal.Reset()
	(signal.Notify)(c, os.Kill)
	kill := os.Kill
	signal.Notify(c, kill)
	notify := signal.Notify
	notify(c, os.Kill)
	signal.Notify(c,
		os.Interrupt,
		os.Kill,
	)
	signal.Stop(c)
}
