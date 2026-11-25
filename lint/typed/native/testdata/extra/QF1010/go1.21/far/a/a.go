// Package a hands out a logger so that a package can log without importing log or fmt.
package a

import "log"

var L = log.Default()

type Box struct{ *log.Logger }

func Print(...interface{}) {}
