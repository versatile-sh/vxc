package shapes

import "time"

type dur = time.Duration

type mine time.Duration

type T struct {
	TimeoutSec time.Duration
	DelayMs    *time.Duration
	a, bMS     time.Duration
	PlainSec   int
	OwnSec     mine
	AliasSec   dur
}

var globalSecs time.Duration

const constSec time.Duration = 1

func f(waitMillis time.Duration, countSec int) (resultUsec time.Duration) {
	intervalSeconds := time.Second
	var pollMsec time.Duration
	xMS, yMs := time.Second, time.Second
	var zSec = time.Second
	timeoutSec := 1
	intervalSeconds = 2
	t := T{}
	t.TimeoutSec = 3
	for loopSec := time.Duration(0); loopSec < 1; loopSec++ {
	}
	fn := func(innerMilliseconds time.Duration) {}
	_, _, _, _, _, _, _, _ = intervalSeconds, pollMsec, xMS, yMs, zSec, timeoutSec, t, fn
	return
}

type I interface {
	M(argSec time.Duration) (resMs time.Duration)
}
