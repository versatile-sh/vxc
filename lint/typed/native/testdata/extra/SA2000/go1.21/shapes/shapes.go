package shapes

import (
	"sync"
	gs "sync"

	fake "example.com/sync"
)

type embeds struct{ sync.WaitGroup }

type alias = sync.WaitGroup

func shapes(wg *sync.WaitGroup, e *embeds, f *fake.WaitGroup, a *alias, n int) {
	go func() {
		wg.Add(1)
	}()
	go func() {
		wg.Add(n)
		wg.Done()
	}()
	go func() {
		wg.Done()
		wg.Add(1)
	}()
	go func() {
		{
			wg.Add(2)
		}
	}()
	go func() {
		{
			wg.Add(3)
			wg.Done()
		}
	}()
	go func() {
	again:
		wg.Add(4)
		goto again
	}()
	go func() {
		(wg.Add(5))
	}()
	go (func() {
		wg.Add(6)
	})()
	go func(wg *gs.WaitGroup) {
		wg.Add(7)
	}(wg)
	go func() {
		(*sync.WaitGroup).Add(wg, 8)
	}()
	go func() {
		e.Add(9)
	}()
	go func() {
		a.Add(10)
	}()
	go func() {
		f.Add(11)
	}()
	add := wg.Add
	go func() {
		add(12)
	}()
	go func() {
		defer wg.Done()
	}()
	go func() {}()
	go wg.Add(13)
	func() {
		wg.Add(14)
	}()
	go func() {
		func() {
			wg.Add(15)
		}()
	}()
	go func() {
		go func() {
			wg.Add(16)
		}()
	}()
	go func() {
		(wg.Add)(17)
	}()
}
