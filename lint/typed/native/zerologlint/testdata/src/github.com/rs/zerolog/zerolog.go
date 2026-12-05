package zerolog

import "context"

type Event struct{}

func (e *Event) Msg(string)                 {}
func (e *Event) Msgf(string, ...any)        {}
func (e *Event) MsgFunc(func() string)      {}
func (e *Event) Send()                      {}
func (e *Event) Str(k, v string) *Event     { return e }
func (e *Event) Err(error) *Event           { return e }
func (e *Event) Dict(string, *Event) *Event { return e }
func (e *Event) Enabled() bool              { return true }

type Context struct{ l Logger }

func (c Context) Str(k, v string) Context { return c }
func (c Context) Logger() Logger          { return c.l }

type Logger struct{}

func New(w any) Logger            { return Logger{} }
func Ctx(context.Context) *Logger { return &Logger{} }
func Dict() *Event                { return &Event{} }
func (l Logger) With() Context    { return Context{l} }
func (l *Logger) Info() *Event    { return &Event{} }
func (l *Logger) Error() *Event   { return &Event{} }
func (l *Logger) Fatal() *Event   { return &Event{} }
func (l *Logger) Log() *Event     { return &Event{} }
