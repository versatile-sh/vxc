package p

import . "time"

// Dot reads the clock through a dot import.
func Dot() Time {
	return Now()
}
