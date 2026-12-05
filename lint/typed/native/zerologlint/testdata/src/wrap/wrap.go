package wrap

import (
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type L struct{ zerolog.Logger }

func Info() *zerolog.Event { return log.Info() } // want "must be dispatched by Msg or Send method"
