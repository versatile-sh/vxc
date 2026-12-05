package log

import "github.com/rs/zerolog"

var Logger = zerolog.New(nil)

func With() zerolog.Context { return Logger.With() }
func Info() *zerolog.Event  { return Logger.Info() }
func Error() *zerolog.Event { return Logger.Error() }
func Fatal() *zerolog.Event { return Logger.Fatal() }
func Print(...any)          {}
