package lib

import "time"

type Defined time.Time

type Alias = time.Time

type Wrap struct{ T time.Time }

func Now() time.Time { return time.Now() }

func Ptr() *time.Time { t := time.Now(); return &t }
