package shapes

import (
	"time"
	tm "time"

	fake "example.com/time"
)

const n = 5

type clock struct{}

func (clock) Sleep(int) {}

func shapes(c clock) {
	time.Sleep(1)
	time.Sleep((2))
	time.Sleep(-3)
	time.Sleep(+4)
	time.Sleep(-(5))
	time.Sleep(0)
	time.Sleep(-0)
	time.Sleep(120)
	time.Sleep(121)
	time.Sleep(0x10)
	time.Sleep(010)
	time.Sleep(0b11)
	time.Sleep(1_0)
	time.Sleep(n)
	time.Sleep(1 * time.Nanosecond)
	time.Sleep(2 + 3)
	time.Sleep('a')
	time.Sleep(1 << 62)
	time.Sleep(-121)
	time.Sleep(time.Duration(7))
	(time.Sleep)(8)
	tm.Sleep(9)
	fake.Sleep(10)
	c.Sleep(11)
	sleep := time.Sleep
	sleep(12)
	defer time.Sleep(13)
	go time.Sleep(14)
	time.Sleep(
		15,
	)
}
