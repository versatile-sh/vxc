package a

import (
	"io"
	"sync"
)

type Base struct{}

type NoGap struct {
	Base // want `there must be an empty line separating embedded fields from regular fields`
	Name string
}

type Late struct {
	Name string

	Base // want `embedded fields should be listed before regular fields`
}

type Mu struct {
	sync.Mutex

	Name string
}

type RW struct {
	io.Reader
	*sync.RWMutex

	Name string
}

type Fine struct {
	Base

	Name string
}
