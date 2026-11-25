// Package context has the name of the standard package under another path.
package context

type Context interface{ Done() <-chan struct{} }

func With(Context) {}
