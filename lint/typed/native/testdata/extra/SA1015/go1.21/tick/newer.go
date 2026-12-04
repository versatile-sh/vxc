//go:build go1.23

package tick

import "time"

func Newer() { _ = time.Tick(0) }
