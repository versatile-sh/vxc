package user

import "wrap"

var l wrap.L

func Embedded() {
	l.Info() // want "must be dispatched by Msg or Send method"
	l.Error().Send()
}

func Wrapped() {
	wrap.Info()
	wrap.Info().Msg("x")
}
