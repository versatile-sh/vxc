package shapes

import (
	"os"
	"os/signal"
)

type sigs chan os.Signal

func shapes(n int, c chan os.Signal, named sigs) {
	signal.Notify(make(chan os.Signal), os.Interrupt)
	signal.Notify(make(chan os.Signal, 0), os.Interrupt)
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)
	signal.Notify(make(chan os.Signal, n), os.Interrupt)
	signal.Notify(c, os.Interrupt)
	signal.Notify(named, os.Interrupt)
	signal.Notify(make(sigs), os.Interrupt)
	signal.Notify(sigs(make(chan os.Signal)), os.Interrupt)
	defer signal.Notify(make(chan os.Signal))
	go signal.Notify(make(chan os.Signal))
	func() {
		signal.Notify(make(chan os.Signal))
	}()
	f := signal.Notify
	f(make(chan os.Signal))
	d := make(chan os.Signal)
	if n > 1 {
		d = make(chan os.Signal, 1)
	}
	signal.Notify(d)
	for i := range n {
		signal.Notify(make(chan os.Signal, i))
	}
}

func generic[C ~chan os.Signal](c C) {
	signal.Notify(c)
}
