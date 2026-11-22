package a

import (
	"example.com/m/service/s"
)

// A uses the service layer from core.
func A() { _ = s.S }
