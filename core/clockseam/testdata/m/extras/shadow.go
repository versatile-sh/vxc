package extras

import "time"

type clockPort struct{}

func (clockPort) Now() time.Time { return time.Time{} }

func Use(p clockPort) time.Time { return p.Now() }

func Local(time clockPort) any { return time.Now() }
