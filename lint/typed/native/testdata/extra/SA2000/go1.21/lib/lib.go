package lib

import "sync"

type T struct{ WG sync.WaitGroup }

func New() *T { return &T{} }
