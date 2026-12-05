package a

import (
	"context"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func Missing() {
	log.Info().Str("a", "b") // want "must be dispatched by Msg or Send method"
}

func Sent() {
	log.Info().Str("a", "b").Send()
}

func Dispatched() {
	log.Error().Msg("x")
	log.Error().Msgf("%d", 1)
	log.Error().MsgFunc(func() string { return "x" })
	log.Fatal().Msg("x")
}

func LoggerMissing() {
	l := zerolog.New(nil)
	l.Info().Str("a", "b") // want "must be dispatched by Msg or Send method"
}

func LoggerSent() {
	l := zerolog.New(nil)
	l.Error().Err(nil).Send()
}

func Var() {
	e := log.Error() // want "must be dispatched by Msg or Send method"
	e.Str("k", "v")
}

func Branch(err error) {
	e := log.Info()
	if err != nil {
		e = log.Error()
	}
	e.Send()
}

func BranchChain(err error) {
	e := log.Info()
	if err != nil {
		e = e.Str("k", "v")
	}
	e.Msg("x")
}

func IfElse(err error) {
	var e *zerolog.Event
	if err != nil {
		e = log.Error()
	} else {
		e = log.Info()
	}
	e.Send()
}

func BranchLost(err error) {
	e := log.Info()
	if err != nil {
		log.Error() // want "must be dispatched by Msg or Send method"
	}
	e.Send()
}

func Deferred() {
	defer log.Info().Msg("x")
	defer log.Error() // want "must be dispatched by Msg or Send method"
}

func Goroutine() {
	go log.Info().Msg("x") // want "must be dispatched by Msg or Send method"
}

func send(e *zerolog.Event) { e.Msg("x") }

func keep(e *zerolog.Event) { e.Str("k", "v") }

func Helpers() {
	send(log.Info())
	keep(log.Error()) // want "must be dispatched by Msg or Send method"
}

func Global() {
	log.Logger.Info() // want "must be dispatched by Msg or Send method"
	log.Logger.Error().Send()
}

func FromContext(ctx context.Context) {
	zerolog.Ctx(ctx).Info() // want "must be dispatched by Msg or Send method"
	zerolog.Ctx(ctx).Error().Msg("x")
}

func With() {
	l := log.With().Str("k", "v").Logger()
	l.Info().Send()
	l.Error() // want "must be dispatched by Msg or Send method"
}

func Dict() {
	log.Info().Dict("k", zerolog.Dict().Str("a", "b")).Send()
}

func Exit() {
	os.Exit(1)
	log.Info()
}

func die() { panic("x") }

func DieFirst() {
	die()
	log.Error()
}

func Closure() {
	func() { log.Info() }() // want "must be dispatched by Msg or Send method"
	f := func() { log.Error().Send() }
	f()
}

func Loop(n int) {
	for i := range n {
		e := log.Info()
		if i > 0 {
			e.Send()
		}
	}
}

func Pair() {
	_, _ = log.Info(), log.Error() // want "must be dispatched by Msg or Send method" "must be dispatched by Msg or Send method"
}

func Enabled() bool {
	return log.Info().Enabled() // want "must be dispatched by Msg or Send method"
}

func Print() {
	log.Print("x")
}
